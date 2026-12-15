package views

import "strings"

// hlPart is one run of chunk text. Hl marks the words that sat inside <hl>…</hl>.
type hlPart struct {
	Text string
	Hl   bool
}

// splitHL splits chunk source on the literal <hl> and </hl> tags so the template
// can render the highlighted words as spans. Every other character stays text,
// which templ escapes. The tags never reach the output.
func splitHL(s string) []hlPart {
	var parts []hlPart
	inHL := false
	for s != "" {
		tag := "<hl>"
		if inHL {
			tag = "</hl>"
		}
		i := strings.Index(s, tag)
		if i < 0 {
			parts = append(parts, hlPart{Text: s, Hl: inHL})
			break
		}
		if i > 0 {
			parts = append(parts, hlPart{Text: s[:i], Hl: inHL})
		}
		s = s[i+len(tag):]
		inHL = !inHL
	}
	return parts
}
