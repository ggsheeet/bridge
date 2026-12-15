package web

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Stdlib-only scaffold for the chunk-timing contract. T1 owns the markup.
// It reads <article class="chunk" data-start data-len> and an optional
// data-track on #journey.
var (
	articleTagRE = regexp.MustCompile(`(?i)<article\b[^>]*>`)
	journeyTagRE = regexp.MustCompile(`(?i)<[a-z][^>]*\sid\s*=\s*"journey"[^>]*>`)
	attrRE       = regexp.MustCompile(`\s([A-Za-z_:][-A-Za-z0-9_:.]*)\s*=\s*"([^"]*)"`)
)

type chunkSpan struct {
	start, end float64
}

// CheckChunks validates the chunk timing in an HTML document. It returns nil when there are no chunks.
func CheckChunks(html string) error {
	var spans []chunkSpan
	for i, tag := range articleTagRE.FindAllString(html, -1) {
		attrs := parseAttrs(tag)
		if !hasClass(attrs["class"], "chunk") {
			continue
		}
		start, err := finiteAttr(attrs, "data-start")
		if err != nil {
			return fmt.Errorf("chunk %d: %w", i, err)
		}
		length, err := finiteAttr(attrs, "data-len")
		if err != nil {
			return fmt.Errorf("chunk %d: %w", i, err)
		}
		if length <= 0 {
			return fmt.Errorf("chunk %d: data-len must be > 0, got %v", i, length)
		}
		spans = append(spans, chunkSpan{start: start, end: start + length})
	}

	for i := 1; i < len(spans); i++ {
		prev, cur := spans[i-1], spans[i]
		if cur.start <= prev.start {
			return fmt.Errorf("chunk %d: start %v is not after previous start %v", i, cur.start, prev.start)
		}
		if cur.start < prev.end {
			return fmt.Errorf("chunk %d: start %v overlaps previous end %v", i, cur.start, prev.end)
		}
	}

	if len(spans) > 0 {
		if tag := journeyTagRE.FindString(html); tag != "" {
			if raw, ok := parseAttrs(tag)["data-track"]; ok {
				track, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
				if err != nil || math.IsNaN(track) || math.IsInf(track, 0) {
					return fmt.Errorf("#journey: invalid data-track %q", raw)
				}
				if last := spans[len(spans)-1].end; track < last {
					return fmt.Errorf("#journey: data-track %v is before last chunk end %v", track, last)
				}
			}
		}
	}
	return nil
}

func parseAttrs(tag string) map[string]string {
	attrs := make(map[string]string)
	for _, m := range attrRE.FindAllStringSubmatch(tag, -1) {
		attrs[strings.ToLower(m[1])] = m[2]
	}
	return attrs
}

func hasClass(classAttr, want string) bool {
	for _, c := range strings.Fields(classAttr) {
		if c == want {
			return true
		}
	}
	return false
}

func finiteAttr(attrs map[string]string, name string) (float64, error) {
	raw, ok := attrs[name]
	if !ok {
		return 0, fmt.Errorf("missing %s", name)
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0, fmt.Errorf("%s %q is not a number", name, raw)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%s %q is not finite", name, raw)
	}
	return v, nil
}
