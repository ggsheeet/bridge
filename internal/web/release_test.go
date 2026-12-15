//go:build release

package web

import (
	"regexp"
	"strings"
	"testing"
)

// TestReleasePage gates a release. It must FAIL while [[ placeholders are rendered.
// Do not delete placeholders to make it pass.
func TestReleasePage(t *testing.T) {
	h := newTestHandler(t, Config{})
	body := do(h, newReq("GET", "/celebraciones/navidad", nil)).Body.String()

	if strings.Contains(body, "[[") {
		t.Fatal("release: page still contains [[ placeholders")
	}
	if !strings.Contains(body, "wa.me/") {
		t.Fatal("release: page is missing the wa.me/ WhatsApp link")
	}

	m := regexp.MustCompile(`wa\.me/([^"\s<]*)`).FindStringSubmatch(body)
	if m == nil {
		t.Fatal("release: could not read the WhatsApp path")
	}
	number := m[1]
	if len(number) < 8 {
		t.Errorf("release: WhatsApp path %q shorter than 8 characters", number)
	}
	if strings.Contains(number, "+") {
		t.Errorf("release: WhatsApp path %q contains +", number)
	}
	if !regexp.MustCompile(`^[0-9]+$`).MatchString(number) {
		t.Errorf("release: WhatsApp path %q is not digits only", number)
	}
}
