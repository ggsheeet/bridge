package web

import (
	"bytes"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// publicDir is the absolute path to the asset tree. Absolute so tests can t.Chdir.
func publicDir(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs("../../public")
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func testAssets(t *testing.T) fs.FS {
	t.Helper()
	return os.DirFS(publicDir(t))
}

func newTestHandler(t *testing.T, cfg Config) http.Handler {
	t.Helper()
	if cfg.Logger == nil {
		cfg.Logger = log.New(io.Discard, "", 0)
	}
	return NewHandler(cfg, testAssets(t))
}

// newReq builds a request with the apex host and a fixed RemoteAddr.
func newReq(method, target string, body io.Reader) *http.Request {
	r := httptest.NewRequest(method, target, body)
	r.Host = "puentedevida.lat"
	r.RemoteAddr = "192.0.2.10:4321"
	return r
}

func do(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, r)
	return rr
}

func TestRoutes(t *testing.T) {
	h := newTestHandler(t, Config{})

	tests := []struct {
		name         string
		method       string
		target       string
		body         string
		wantCode     int
		wantLocation string
		wantBody     string
	}{
		{name: "root without via adds via=url", method: "GET", target: "/", wantCode: 302, wantLocation: "/celebraciones/navidad?via=url"},
		{name: "root keeps existing via", method: "GET", target: "/?via=qr", wantCode: 302, wantLocation: "/celebraciones/navidad?via=qr"},
		{name: "root keeps query and adds via", method: "GET", target: "/?utm=x", wantCode: 302, wantLocation: "/celebraciones/navidad?utm=x&via=url"},
		{name: "root keeps empty via", method: "GET", target: "/?via=", wantCode: 302, wantLocation: "/celebraciones/navidad?via="},
		{name: "page", method: "GET", target: "/celebraciones/navidad", wantCode: 200},
		{name: "page trailing slash", method: "GET", target: "/celebraciones/navidad/", wantCode: 308, wantLocation: "/celebraciones/navidad"},
		{name: "page trailing slash keeps query", method: "GET", target: "/celebraciones/navidad/?a=1", wantCode: 308, wantLocation: "/celebraciones/navidad?a=1"},
		{name: "deeper path is 404", method: "GET", target: "/celebraciones/navidad/foo", wantCode: 404},
		{name: "celebraciones redirects", method: "GET", target: "/celebraciones", wantCode: 302, wantLocation: "/celebraciones/navidad"},
		{name: "celebraciones slash keeps query, no via", method: "GET", target: "/celebraciones/?x=1", wantCode: 302, wantLocation: "/celebraciones/navidad?x=1"},
		{name: "beacon empty body", method: "POST", target: "/v", wantCode: 204},
		{name: "beacon body over 256 bytes", method: "POST", target: "/v", body: strings.Repeat("x", 1000), wantCode: 204},
		{name: "healthz", method: "GET", target: "/healthz", wantCode: 200, wantBody: "ok"},
		{name: "static svg", method: "GET", target: "/static/bridge_text.svg", wantCode: 200},
		{name: "robots", method: "GET", target: "/robots.txt", wantCode: 200, wantBody: "User-agent: *\nAllow: /\n"},
		{name: "unknown path", method: "GET", target: "/nope", wantCode: 404},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body io.Reader
			if tt.body != "" {
				body = strings.NewReader(tt.body)
			}
			rr := do(h, newReq(tt.method, tt.target, body))
			if rr.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d", rr.Code, tt.wantCode)
			}
			if tt.wantLocation != "" {
				if got := rr.Header().Get("Location"); got != tt.wantLocation {
					t.Errorf("Location = %q, want %q", got, tt.wantLocation)
				}
			}
			if tt.wantBody != "" && rr.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rr.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestPageContentTypeAndHeaders(t *testing.T) {
	h := newTestHandler(t, Config{})
	rr := do(h, newReq("GET", "/celebraciones/navidad", nil))
	if ct := rr.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if rr.Header().Get("X-Robots-Tag") != "noindex" {
		t.Errorf("X-Robots-Tag = %q, want noindex", rr.Header().Get("X-Robots-Tag"))
	}
	body := rr.Body.String()
	if !strings.Contains(body, `<html lang="es">`) {
		t.Error(`page missing <html lang="es">`)
	}
	if !strings.Contains(body, "<title>Más allá de las luces · BRIDGE</title>") {
		t.Error("page missing title")
	}
}

func TestCanonicalUsesPublicURLNotHost(t *testing.T) {
	h := newTestHandler(t, Config{})
	r := newReq("GET", "/celebraciones/navidad", nil)
	r.Host = "evil.example"
	body := do(h, r).Body.String()
	want := `href="https://puentedevida.lat/celebraciones/navidad"`
	if !strings.Contains(body, want) {
		t.Errorf("canonical link missing %s", want)
	}
	if !strings.Contains(body, `property="og:image" content="https://puentedevida.lat/static/img/og.jpg"`) {
		t.Error("og:image missing the PublicURL share image")
	}

	h2 := newTestHandler(t, Config{PublicURL: "https://example.test/"})
	body2 := do(h2, newReq("GET", "/celebraciones/navidad", nil)).Body.String()
	if !strings.Contains(body2, `href="https://example.test/celebraciones/navidad"`) {
		t.Error("PublicURL override not used for canonical")
	}
}

func TestBeaconRecordsNothing(t *testing.T) {
	// Build the handler first (it resolves the asset path), then run in an empty temp dir.
	h := newTestHandler(t, Config{})
	t.Chdir(t.TempDir())

	cases := []struct {
		name, contentType, body string
	}{
		{"empty", "", ""},
		{"over limit", "application/json", strings.Repeat("y", 4096)},
		{"weird content type", "%%weird/;;;; ;", "a=b"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newReq("POST", "/v", strings.NewReader(c.body))
			if c.contentType != "" {
				r.Header.Set("Content-Type", c.contentType)
			}
			rr := do(h, r)
			if rr.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204", rr.Code)
			}
		})
	}

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("beacon wrote files: %v", entries)
	}
}

func TestWWWRedirect(t *testing.T) {
	h := newTestHandler(t, Config{})

	tests := []struct {
		name     string
		host     string
		target   string
		wantCode int
		wantLoc  string
	}{
		{"www with port keeps path and query", "www.puentedevida.lat:443", "/celebraciones/navidad?x=1", 308, "https://puentedevida.lat/celebraciones/navidad?x=1"},
		{"www root", "www.puentedevida.lat", "/", 308, "https://puentedevida.lat/"},
		{"www healthz is exempt", "www.puentedevida.lat", "/healthz", 200, ""},
		{"apex is not redirected", "puentedevida.lat", "/healthz", 200, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newReq("GET", tt.target, nil)
			r.Host = tt.host
			rr := do(h, r)
			if rr.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d", rr.Code, tt.wantCode)
			}
			if got := rr.Header().Get("Location"); got != tt.wantLoc {
				t.Errorf("Location = %q, want %q", got, tt.wantLoc)
			}
		})
	}
}

func TestHSTS(t *testing.T) {
	off := do(newTestHandler(t, Config{HSTS: false}), newReq("GET", "/celebraciones/navidad", nil))
	if v, ok := off.Header()["Strict-Transport-Security"]; ok {
		t.Errorf("HSTS present by default: %v", v)
	}

	on := do(newTestHandler(t, Config{HSTS: true}), newReq("GET", "/celebraciones/navidad", nil))
	if got := on.Header().Get("Strict-Transport-Security"); got != "max-age=300" {
		t.Errorf("HSTS = %q, want exactly max-age=300", got)
	}
}

func TestSecurityHeadersExact(t *testing.T) {
	h := newTestHandler(t, Config{})
	wantCSP := "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
	wantPP := "accelerometer=(), autoplay=(), camera=(), display-capture=(), encrypted-media=(), fullscreen=(), geolocation=(), gyroscope=(), magnetometer=(), microphone=(), midi=(), payment=(), picture-in-picture=(), publickey-credentials-get=(), screen-wake-lock=(), sync-xhr=(), usb=(), web-share=(), xr-spatial-tracking=()"

	for _, target := range []string{"/celebraciones/navidad", "/healthz", "/nope"} {
		rr := do(h, newReq("GET", target, nil))
		if got := rr.Header().Get("Content-Security-Policy"); got != wantCSP {
			t.Errorf("%s CSP = %q", target, got)
		}
		if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s X-Content-Type-Options = %q", target, got)
		}
		if got := rr.Header().Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
			t.Errorf("%s Referrer-Policy = %q", target, got)
		}
		if got := rr.Header().Get("Permissions-Policy"); got != wantPP {
			t.Errorf("%s Permissions-Policy = %q", target, got)
		}
	}
}

func TestRequestLogOmitsClientIdentity(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)
	h := NewHandler(Config{Logger: logger, TrustFlyClientIP: true}, testAssets(t))

	r := newReq("GET", "/celebraciones/navidad?x=1", nil)
	r.RemoteAddr = "203.0.113.77:5555"
	r.Header.Set("Fly-Client-IP", "198.51.100.9")
	r.Header.Set("User-Agent", "bridge-test-agent/1.0")
	do(h, r)

	out := buf.String()
	if !strings.Contains(out, "method=GET path=/celebraciones/navidad status=200 ms=") {
		t.Fatalf("log line missing expected fields: %q", out)
	}
	for _, secret := range []string{"203.0.113.77", "198.51.100.9", "bridge-test-agent"} {
		if strings.Contains(out, secret) {
			t.Errorf("log leaked %q: %q", secret, out)
		}
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name  string
		trust bool
		addr  string
		fly   string
		want  string
	}{
		{"trust off ignores fly header", false, "203.0.113.5:1000", "198.51.100.9", "203.0.113.5"},
		{"trust on uses fly header", true, "203.0.113.5:1000", "198.51.100.9", "198.51.100.9"},
		{"trust on, empty fly header falls back", true, "203.0.113.5:1000", "", "203.0.113.5"},
		{"trust on, blank fly header falls back", true, "203.0.113.5:1000", "   ", "203.0.113.5"},
		{"remote addr without port", false, "203.0.113.5", "", "203.0.113.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Config{TrustFlyClientIP: tt.trust}
			r := newReq("GET", "/", nil)
			r.RemoteAddr = tt.addr
			if tt.fly != "" {
				r.Header.Set("Fly-Client-IP", tt.fly)
			}
			if got := c.ClientIP(r); got != tt.want {
				t.Errorf("ClientIP = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestNoHSTSDirectivesInSource guards the HSTS rule: never includeSubDomains or preload.
func TestNoHSTSDirectivesInSource(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, banned := range []string{"includeSubDomains", "preload"} {
			if strings.Contains(string(b), banned) {
				t.Errorf("%s contains %q", f, banned)
			}
		}
	}
}
