package web

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const beaconMaxBody = 256

// botUA matches User-Agents that are almost certainly not people. Other
// devices with "bot" as a whole word in their name can still match; that is
// a known false positive of this list.
var botUA = regexp.MustCompile(`(?i)\b(bot|crawl|spider|slurp|preview|facebookexternalhit|whatsapp|headless|curl|python|go-http|wget)\b`)

// visitEvent is one NDJSON line in the visits file. It holds no IP, User-Agent,
// cookie, or fingerprint.
type visitEvent struct {
	T   string `json:"t"`
	E   string `json:"e"`
	Via string `json:"via"`
	Dev string `json:"dev"`
}

// beacon handles POST /v. It answers 204 for every request. A line is recorded
// only for a valid event. A determined client can fake events, and "entry" is
// one tab session, not one person.
type beacon struct {
	cfg     Config
	now     func() time.Time
	limiter *rateLimiter
	mu      sync.Mutex // serializes writes to cfg.Visits
}

func newBeacon(cfg Config) *beacon {
	return newBeaconWithClock(cfg, time.Now)
}

// newBeaconWithClock lets tests supply a fake clock for timestamps and the rate window.
func newBeaconWithClock(cfg Config, now func() time.Time) *beacon {
	return &beacon{cfg: cfg, now: now, limiter: newRateLimiter(now)}
}

func (b *beacon) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.record(w, r)
	w.WriteHeader(http.StatusNoContent)
}

// record writes one line for a valid event. Every rejection returns silently.
func (b *beacon) record(w http.ResponseWriter, r *http.Request) {
	if !acceptedContentType(r.Header.Get("Content-Type")) {
		return
	}
	if !sameOriginOrAbsent(r.Header.Values("Sec-Fetch-Site")) {
		return
	}
	ua := r.Header.Get("User-Agent")
	if strings.TrimSpace(ua) == "" || botUA.MatchString(ua) {
		return
	}

	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, beaconMaxBody))
	if err != nil {
		return // over the limit or unreadable
	}
	e, via, ok := parseVisitForm(string(raw))
	if !ok {
		return
	}

	if !b.limiter.allow(b.cfg.ClientIP(r)) {
		return
	}

	b.write(visitEvent{
		T:   b.now().UTC().Format(time.RFC3339),
		E:   e,
		Via: via,
		Dev: deviceOf(ua),
	})
}

// acceptedContentType allows form-encoded and plain-text bodies. Parameters are allowed.
func acceptedContentType(v string) bool {
	mt, _, err := mime.ParseMediaType(v)
	if err != nil {
		return false
	}
	return mt == "application/x-www-form-urlencoded" || mt == "text/plain"
}

// sameOriginOrAbsent accepts a request with no Sec-Fetch-Site header. If the
// header is present, every value must be same-origin.
func sameOriginOrAbsent(values []string) bool {
	for _, v := range values {
		if v != "same-origin" {
			return false
		}
	}
	return true
}

// parseVisitForm accepts exactly the fields e and via, each once. e is entry,
// scroll, or end. via is url or direct.
func parseVisitForm(body string) (e, via string, ok bool) {
	vals, err := url.ParseQuery(body)
	if err != nil {
		return "", "", false
	}
	for k, v := range vals {
		if (k != "e" && k != "via") || len(v) != 1 {
			return "", "", false
		}
	}
	if len(vals["e"]) != 1 || len(vals["via"]) != 1 {
		return "", "", false
	}
	e, via = vals.Get("e"), vals.Get("via")
	switch e {
	case "entry", "scroll", "end":
	default:
		return "", "", false
	}
	switch via {
	case "url", "direct":
	default:
		return "", "", false
	}
	return e, via, true
}

// deviceOf derives mobile or desktop from the User-Agent. The UA itself is not stored.
func deviceOf(ua string) string {
	if strings.Contains(strings.ToLower(ua), "mobi") {
		return "mobile"
	}
	return "desktop"
}

// write appends one NDJSON line to cfg.Visits. Write errors are logged without any client identity.
func (b *beacon) write(ev visitEvent) {
	if b.cfg.Visits == nil {
		return
	}
	line, err := json.Marshal(ev)
	if err != nil {
		return // cannot happen: every field is a plain string
	}
	line = append(line, '\n')

	b.mu.Lock()
	defer b.mu.Unlock()
	if _, err := b.cfg.Visits.Write(line); err != nil && b.cfg.Logger != nil {
		b.cfg.Logger.Printf("visits: write failed: %v", err)
	}
}
