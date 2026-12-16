//go:build release

package web

import (
	"strings"
	"testing"
)

// TestReleasePage gates a release. It must FAIL while [[ placeholders are rendered,
// and while the retired WhatsApp link (wa.me) is rendered.
// Do not delete placeholders to make it pass.
func TestReleasePage(t *testing.T) {
	h := newTestHandler(t, Config{})
	body := do(h, newReq("GET", "/celebraciones/navidad", nil)).Body.String()

	if strings.Contains(body, "[[") {
		t.Fatal("release: page still contains [[ placeholders")
	}
	if strings.Contains(body, "wa.me") {
		t.Fatal("release: page still contains the retired wa.me WhatsApp link")
	}

	required := []string{
		"INP Emanuel Dios Con Nosotros",
		"Av Insurgentes 450, San Jerónimo, 64630 Monterrey, N.L.",
		"Domingo, 11:30 a. m. – 1:00 p. m.",
		"https://maps.app.goo.gl/mueVegHfptY63vpL7",
		"https://www.facebook.com/inpemanuelmty",
	}
	for _, want := range required {
		if !strings.Contains(body, want) {
			t.Errorf("release: page is missing %q", want)
		}
	}
}
