package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	mobileUA  = "Mozilla/5.0 (Linux; Android 10; Cubot Note 20) AppleWebKit/537.36 Chrome/120.0.0.0 Mobile Safari/537.36"
	desktopUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
	formCT    = "application/x-www-form-urlencoded;charset=UTF-8"
)

// visitReq builds a valid-looking beacon POST. Tests override fields as needed.
func visitReq(body string) *http.Request {
	r := newReq("POST", "/v", strings.NewReader(body))
	r.Header.Set("Content-Type", formCT)
	r.Header.Set("User-Agent", mobileUA)
	return r
}

func decodeLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("line is not JSON: %q: %v", line, err)
		}
		out = append(out, m)
	}
	return out
}

func lineCount(buf *bytes.Buffer) int {
	return bytes.Count(buf.Bytes(), []byte("\n"))
}

func TestBeaconRecordsValidEvents(t *testing.T) {
	var sink bytes.Buffer
	h := newTestHandler(t, Config{Visits: &sink})

	cases := []struct{ e, via, ua, dev string }{
		{"entry", "url", mobileUA, "mobile"},
		{"scroll", "direct", desktopUA, "desktop"},
		{"end", "url", mobileUA, "mobile"},
	}
	for _, c := range cases {
		r := visitReq(fmt.Sprintf("e=%s&via=%s", c.e, c.via))
		r.Header.Set("User-Agent", c.ua)
		if rr := do(h, r); rr.Code != http.StatusNoContent {
			t.Fatalf("%s: status = %d, want 204", c.e, rr.Code)
		}
	}

	events := decodeLines(t, &sink)
	if len(events) != len(cases) {
		t.Fatalf("recorded %d lines, want %d: %q", len(events), len(cases), sink.String())
	}
	for i, c := range cases {
		ev := events[i]
		if ev["e"] != c.e || ev["via"] != c.via || ev["dev"] != c.dev {
			t.Errorf("line %d = %v, want e=%s via=%s dev=%s", i, ev, c.e, c.via, c.dev)
		}
		if _, err := time.Parse(time.RFC3339, ev["t"].(string)); err != nil {
			t.Errorf("line %d timestamp %q: %v", i, ev["t"], err)
		}
		if len(ev) != 4 {
			t.Errorf("line %d has extra keys: %v", i, ev)
		}
	}
}

func TestBeaconTextPlainAccepted(t *testing.T) {
	var sink bytes.Buffer
	h := newTestHandler(t, Config{Visits: &sink})
	r := visitReq("e=entry&via=direct")
	r.Header.Set("Content-Type", "text/plain")
	do(h, r)
	if lineCount(&sink) != 1 {
		t.Fatalf("text/plain event not recorded: %q", sink.String())
	}
}

func TestBeaconRejectsInvalidEvents(t *testing.T) {
	big := "e=entry&via=url&pad=" + strings.Repeat("a", 300)
	tests := []struct {
		name   string
		body   string
		mutate func(*http.Request)
	}{
		{"empty user agent", "e=entry&via=url", func(r *http.Request) { r.Header.Set("User-Agent", "") }},
		{"curl user agent", "e=entry&via=url", func(r *http.Request) { r.Header.Set("User-Agent", "curl/8.0") }},
		{"whatsapp preview", "e=entry&via=url", func(r *http.Request) { r.Header.Set("User-Agent", "WhatsApp/2.0") }},
		{"body over 256 bytes", big, nil},
		{"json content type", "e=entry&via=url", func(r *http.Request) { r.Header.Set("Content-Type", "application/json") }},
		{"missing content type", "e=entry&via=url", func(r *http.Request) { r.Header.Del("Content-Type") }},
		{"cross-site", "e=entry&via=url", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }},
		{"same-site is not same-origin", "e=entry&via=url", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") }},
		{"unknown event", "e=click&via=url", nil},
		{"unknown via", "e=entry&via=qr", nil},
		{"extra field", "e=entry&via=url&utm=x", nil},
		{"missing via", "e=entry", nil},
		{"duplicate e", "e=entry&e=end&via=url", nil},
		{"empty body", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sink bytes.Buffer
			h := newTestHandler(t, Config{Visits: &sink})
			r := visitReq(tt.body)
			if tt.mutate != nil {
				tt.mutate(r)
			}
			rr := do(h, r)
			if rr.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204", rr.Code)
			}
			if sink.Len() != 0 {
				t.Fatalf("recorded a rejected event: %q", sink.String())
			}
		})
	}
}

func TestBeaconSecFetchSiteAbsentAndSameOriginRecorded(t *testing.T) {
	var sink bytes.Buffer
	h := newTestHandler(t, Config{Visits: &sink})

	absent := visitReq("e=entry&via=url")
	do(h, absent)

	sameOrigin := visitReq("e=scroll&via=url")
	sameOrigin.Header.Set("Sec-Fetch-Site", "same-origin")
	do(h, sameOrigin)

	if n := lineCount(&sink); n != 2 {
		t.Fatalf("recorded %d lines, want 2: %q", n, sink.String())
	}
}

func TestBeaconAcceptsCubotAndRejectsOtherBots(t *testing.T) {
	if botUA.MatchString(mobileUA) {
		t.Fatal("Cubot UA matched the bot list")
	}
	for _, ua := range []string{"curl/8.0", "WhatsApp/2.0", "facebookexternalhit/1.1", "Go-http-client/1.1", "Wget/1.21"} {
		if !botUA.MatchString(ua) {
			t.Errorf("%q should match the bot list", ua)
		}
	}
}

func TestVisitLineAndLogOmitIdentity(t *testing.T) {
	var sink, logs bytes.Buffer
	logger := log.New(&logs, "", 0)
	h := NewHandler(Config{Logger: logger, Visits: &sink, TrustFlyClientIP: true}, testAssets(t))

	r := visitReq("e=entry&via=url")
	r.RemoteAddr = "203.0.113.77:5555"
	r.Header.Set("Fly-Client-IP", "198.51.100.9")
	do(h, r)

	if sink.Len() == 0 {
		t.Fatal("valid event not recorded")
	}
	for _, secret := range []string{"203.0.113.77", "198.51.100.9", "Cubot", "Mozilla"} {
		if strings.Contains(sink.String(), secret) {
			t.Errorf("visit line leaked %q: %q", secret, sink.String())
		}
		if strings.Contains(logs.String(), secret) {
			t.Errorf("log leaked %q: %q", secret, logs.String())
		}
	}
}

func TestBeaconRateLimitPerIPWithFlyHeader(t *testing.T) {
	var sink bytes.Buffer
	now := time.Date(2026, 12, 15, 18, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	h := newBeaconWithClock(Config{Visits: &sink, TrustFlyClientIP: true}, clock)

	send := func(flyIP string) int {
		r := visitReq("e=entry&via=url")
		r.RemoteAddr = "10.0.0.1:1000" // the same proxy address for every caller
		r.Header.Set("Fly-Client-IP", flyIP)
		return do(h, r).Code
	}

	for i := 0; i < 121; i++ {
		if code := send("198.51.100.1"); code != http.StatusNoContent {
			t.Fatalf("event %d: status = %d, want 204", i+1, code)
		}
	}
	if n := lineCount(&sink); n != 120 {
		t.Fatalf("one IP recorded %d events, want 120", n)
	}

	// A different Fly-Client-IP is a different client, so it is not blocked.
	send("198.51.100.2")
	if n := lineCount(&sink); n != 121 {
		t.Fatalf("second IP recorded: total %d, want 121", n)
	}

	// After the window passes, the first IP can record again.
	now = now.Add(time.Minute + time.Second)
	send("198.51.100.1")
	if n := lineCount(&sink); n != 122 {
		t.Fatalf("after window: total %d, want 122", n)
	}
}

func TestBeaconRateLimitUsesRemoteAddrWhenTrustOff(t *testing.T) {
	var sink bytes.Buffer
	now := time.Date(2026, 12, 15, 18, 0, 0, 0, time.UTC)
	h := newBeaconWithClock(Config{Visits: &sink, TrustFlyClientIP: false}, func() time.Time { return now })

	for i := 0; i < 121; i++ {
		r := visitReq("e=entry&via=url")
		r.RemoteAddr = "192.0.2.10:4321"
		r.Header.Set("Fly-Client-IP", fmt.Sprintf("198.51.100.%d", i)) // ignored when trust is off
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
	if n := lineCount(&sink); n != 120 {
		t.Fatalf("trust off recorded %d, want 120 (header must be ignored)", n)
	}

	r := visitReq("e=entry&via=url")
	r.RemoteAddr = "192.0.2.11:4321"
	h.ServeHTTP(httptest.NewRecorder(), r)
	if n := lineCount(&sink); n != 121 {
		t.Fatalf("second RemoteAddr recorded: total %d, want 121", n)
	}
}

func TestRateLimiterMapIsBounded(t *testing.T) {
	now := time.Date(2026, 12, 15, 18, 0, 0, 0, time.UTC)
	cur := now
	l := newRateLimiter(func() time.Time { return cur })

	for i := 0; i < 5000; i++ {
		l.allow(fmt.Sprintf("10.%d.%d.%d", i>>16, (i>>8)&255, i&255))
	}
	if n := len(l.entries); n > visitRateMaxKeys {
		t.Fatalf("map grew to %d keys, cap is %d", n, visitRateMaxKeys)
	}

	// Two minutes later every window has expired, so one new key is all that remains.
	cur = now.Add(2 * time.Minute)
	l.allow("203.0.113.1")
	if n := len(l.entries); n != 1 {
		t.Fatalf("expired keys not dropped: %d entries, want 1", n)
	}
}

func TestBeaconSinkErrorStill204(t *testing.T) {
	// A sink that errors must still get 204 and not panic.
	h := NewHandler(Config{Visits: failingWriter{}, Logger: log.New(io.Discard, "", 0)}, testAssets(t))
	if rr := do(h, visitReq("e=entry&via=url")); rr.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rr.Code)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, fmt.Errorf("disk full") }

func TestWriteStatsBucketsMexicoCityDay(t *testing.T) {
	loc, err := time.LoadLocation(statsZone)
	if err != nil {
		t.Fatal(err)
	}
	fixture := strings.Join([]string{
		// 23:30 on Dec 15 in Mexico City is 05:30 UTC on Dec 16. It belongs to Dec 15.
		`{"t":"2026-12-16T05:30:00Z","e":"entry","via":"url","dev":"mobile"}`,
		`{"t":"2026-12-15T18:00:00Z","e":"entry","via":"direct","dev":"desktop"}`,
		`{"t":"2026-12-16T12:00:00Z","e":"end","via":"url","dev":"mobile"}`,
		`not json`,
		`{"t":"bogus","e":"entry","via":"url","dev":"mobile"}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	skipped, err := WriteStats(&out, strings.NewReader(fixture), loc)
	if err != nil {
		t.Fatal(err)
	}
	if skipped != 2 {
		t.Errorf("skipped = %d, want 2", skipped)
	}
	want := "day\tevent\tvia\tcount\n" +
		"2026-12-15\tentry\tdirect\t1\n" +
		"2026-12-15\tentry\turl\t1\n" +
		"2026-12-16\tend\turl\t1\n"
	if out.String() != want {
		t.Errorf("stats output:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestRunStatsReadsFileAndRejectsBadInput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, VisitsFile)
	if err := os.WriteFile(path, []byte(`{"t":"2026-12-15T18:00:00Z","e":"entry","via":"url","dev":"mobile"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := RunStats([]string{path}, &out, &errOut, ""); code != 0 {
		t.Fatalf("exit = %d, stderr = %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "2026-12-15\tentry\turl\t1") {
		t.Errorf("stats output = %q", out.String())
	}

	// DATA_DIR is used when no file argument is given.
	out.Reset()
	if code := RunStats(nil, &out, &errOut, dir); code != 0 {
		t.Fatalf("DATA_DIR exit = %d", code)
	}

	errOut.Reset()
	if code := RunStats([]string{filepath.Join(dir, "missing.ndjson")}, io.Discard, &errOut, ""); code == 0 {
		t.Fatal("missing file: exit 0, want non-zero")
	}
	if !strings.Contains(errOut.String(), "cannot read") {
		t.Errorf("missing file error = %q", errOut.String())
	}

	errOut.Reset()
	if code := RunStats(nil, io.Discard, &errOut, ""); code == 0 {
		t.Fatal("no file and no DATA_DIR: exit 0, want non-zero")
	}
}
