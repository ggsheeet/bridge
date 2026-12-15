package web

import (
	"testing"
)

func chunk(start, length string) string {
	return `<article class="chunk" data-start="` + start + `" data-len="` + length + `"></article>`
}

func TestCheckChunksFixtures(t *testing.T) {
	tests := []struct {
		name    string
		html    string
		wantErr bool
	}{
		{"valid pair", chunk("0", "4") + chunk("4", "3"), false},
		{"valid with gap", chunk("0", "4") + chunk("6", "3"), false},
		{"overlap", chunk("0", "5") + chunk("3", "2"), true},
		{"out of order", chunk("5", "1") + chunk("2", "1"), true},
		{"duplicate start", chunk("2", "1") + chunk("2", "1"), true},
		{"non-positive len zero", chunk("0", "0"), true},
		{"non-positive len negative", chunk("0", "-1"), true},
		{"non-numeric start", chunk("abc", "1"), true},
		{"missing data-len", `<article class="chunk" data-start="0"></article>`, true},
		{"article without chunk class is ignored", `<article data-start="9" data-len="0"></article>`, false},
		{"no chunks", `<main></main>`, false},
		{"journey track ok", `<main id="journey" data-track="7">` + chunk("0", "7") + `</main>`, false},
		{"journey track too short", `<main id="journey" data-track="6.5">` + chunk("0", "7") + `</main>`, true},
		{"journey track not a number", `<main id="journey" data-track="soon">` + chunk("0", "7") + `</main>`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckChunks(tt.html)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CheckChunks err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLivePageHasTenChunks(t *testing.T) {
	h := newTestHandler(t, Config{})
	rr := do(h, newReq("GET", "/celebraciones/navidad", nil))
	body := rr.Body.String()
	count := 0
	for _, tag := range articleTagRE.FindAllString(body, -1) {
		if hasClass(parseAttrs(tag)["class"], "chunk") {
			count++
		}
	}
	if count != 10 {
		t.Fatalf("live page has %d article.chunk elements, want 10", count)
	}
	if err := CheckChunks(body); err != nil {
		t.Fatalf("CheckChunks(live page) = %v, want nil", err)
	}
}
