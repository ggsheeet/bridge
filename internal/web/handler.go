// Package web serves /celebraciones/navidad and its supporting routes.
package web

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"bridge/internal/content"
	"bridge/internal/views"
)

const (
	defaultPublicURL = "https://puentedevida.lat"
	navidadPath      = "/celebraciones/navidad"
	robotsTxt        = "User-agent: *\nAllow: /\n"
)

// Config holds server settings. Zero values take the defaults noted on each field.
type Config struct {
	// PublicURL is the canonical origin, without a trailing slash. Default https://puentedevida.lat.
	PublicURL string
	// TrustFlyClientIP makes ClientIP prefer the Fly-Client-IP header. main sets it when FLY_APP_NAME is non-empty.
	TrustFlyClientIP bool
	// HSTS sends Strict-Transport-Security with max-age=300. main sets it when HSTS=1.
	HSTS bool
	// Logger receives request log lines. Default writes to stderr.
	Logger *log.Logger
	// Visits receives one NDJSON line per accepted POST /v event. Nil discards them.
	// main sets it to stdout, plus DATA_DIR/visits.ndjson when DATA_DIR is set.
	Visits io.Writer
}

// NewHandler builds the full HTTP handler. assets is rooted at the public directory.
func NewHandler(cfg Config, assets fs.FS) http.Handler {
	if cfg.PublicURL == "" {
		cfg.PublicURL = defaultPublicURL
	}
	cfg.PublicURL = strings.TrimRight(cfg.PublicURL, "/")
	if cfg.Logger == nil {
		cfg.Logger = log.New(os.Stderr, "", log.LstdFlags)
	}

	static, err := newStaticFiles(assets)
	if err != nil {
		panic(fmt.Sprintf("web: hashing static assets: %v", err))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", redirectRoot)
	mux.HandleFunc("GET /celebraciones/navidad", navidadPage(cfg.PublicURL))
	mux.HandleFunc("GET /celebraciones/navidad/{$}", func(w http.ResponseWriter, r *http.Request) {
		redirect(w, r, http.StatusPermanentRedirect, navidadPath, r.URL.RawQuery)
	})
	mux.HandleFunc("GET /celebraciones", redirectCelebraciones)
	mux.HandleFunc("GET /celebraciones/{$}", redirectCelebraciones)
	mux.Handle("POST /v", newBeacon(cfg))
	mux.HandleFunc("GET /healthz", healthz)
	mux.Handle("GET /static/", static)
	mux.HandleFunc("GET /robots.txt", robots)
	mux.HandleFunc("/", http.NotFound)

	return chain(cfg, mux)
}

// redirectRoot sends / to the page and adds via=url when the caller did not set via.
func redirectRoot(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.RawQuery
	if !r.URL.Query().Has("via") {
		raw = joinQuery(raw, "via=url")
	}
	redirect(w, r, http.StatusFound, navidadPath, raw)
}

// redirectCelebraciones sends the section index to the page. It does not add via.
func redirectCelebraciones(w http.ResponseWriter, r *http.Request) {
	redirect(w, r, http.StatusFound, navidadPath, r.URL.RawQuery)
}

func navidadPage(publicURL string) http.HandlerFunc {
	canonical := publicURL + navidadPath
	return func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		if err := views.Navidad(content.Navidad, canonical, publicURL+"/static/img/og.jpg").Render(r.Context(), &buf); err != nil {
			http.Error(w, "500 internal server error", http.StatusInternalServerError)
			return
		}
		h := w.Header()
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("X-Robots-Tag", "noindex")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	}
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "ok")
}

func robots(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, robotsTxt)
}

func redirect(w http.ResponseWriter, r *http.Request, code int, path, rawQuery string) {
	target := path
	if rawQuery != "" {
		target += "?" + rawQuery
	}
	http.Redirect(w, r, target, code)
}

func joinQuery(raw, extra string) string {
	if raw == "" {
		return extra
	}
	return raw + "&" + extra
}
