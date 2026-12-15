package web

import (
	"compress/gzip"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	wwwHost        = "www.puentedevida.lat"
	apexOrigin     = "https://puentedevida.lat"
	healthzPath    = "/healthz"
	contentSecPol  = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
	permissionsPol = "accelerometer=(), autoplay=(), camera=(), display-capture=(), encrypted-media=(), fullscreen=(), geolocation=(), gyroscope=(), magnetometer=(), microphone=(), midi=(), payment=(), picture-in-picture=(), publickey-credentials-get=(), screen-wake-lock=(), sync-xhr=(), usb=(), web-share=(), xr-spatial-tracking=()"
)

// chain wraps mux, outer to inner: panic recovery, request log, www redirect,
// security headers, gzip.
func chain(cfg Config, mux http.Handler) http.Handler {
	h := gzipMiddleware(mux)
	h = securityHeaders(cfg, h)
	h = wwwRedirect(cfg, h)
	h = requestLog(cfg.Logger, h)
	h = recoverer(cfg.Logger, h)
	return h
}

// setSecurityHeaders applies the site-wide headers. It is shared by the
// security-header middleware and the www redirect, so redirects carry them too.
func setSecurityHeaders(h http.Header, cfg Config) {
	h.Set("Content-Security-Policy", contentSecPol)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Permissions-Policy", permissionsPol)
	if cfg.HSTS {
		h.Set("Strict-Transport-Security", "max-age=300")
	}
}

func securityHeaders(cfg Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w.Header(), cfg)
		next.ServeHTTP(w, r)
	})
}

// recoverer turns a handler panic into a 500 and keeps the server running.
func recoverer(logger *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				logger.Printf("panic method=%s path=%s: %v", r.Method, r.URL.Path, rec)
				http.Error(w, "500 internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// requestLog writes method, path, status, and milliseconds. It never logs the
// client IP, User-Agent, or Fly-Client-IP.
func requestLog(logger *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.Printf("method=%s path=%s status=%d ms=%d",
			r.Method, r.URL.Path, rec.status, time.Since(start).Milliseconds())
	})
}

// wwwRedirect sends www.puentedevida.lat to the apex, keeping path and query.
// /healthz is exempt so probes that hit the app host still get 200.
func wwwRedirect(cfg Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != healthzPath && hostOnly(r.Host) == wwwHost {
			setSecurityHeaders(w.Header(), cfg)
			http.Redirect(w, r, apexOrigin+r.URL.RequestURI(), http.StatusPermanentRedirect)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func hostOnly(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.ToLower(host)
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *statusRecorder) WriteHeader(code int) {
	if !s.wrote {
		s.status = code
		s.wrote = true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if !s.wrote {
		s.status = http.StatusOK
		s.wrote = true
	}
	return s.ResponseWriter.Write(b)
}

// gzipMiddleware compresses text responses when the client accepts gzip.
func gzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		gw := &gzipWriter{ResponseWriter: w}
		defer func() { _ = gw.close() }()
		next.ServeHTTP(gw, r)
	})
}

type gzipWriter struct {
	http.ResponseWriter
	gz    *gzip.Writer
	wrote bool
}

// WriteHeader decides on compression once, from the headers the handler set.
func (g *gzipWriter) WriteHeader(code int) {
	if g.wrote {
		g.ResponseWriter.WriteHeader(code)
		return
	}
	g.wrote = true
	h := g.Header()
	if code != http.StatusNoContent && code != http.StatusNotModified &&
		h.Get("Content-Encoding") == "" && compressible(h.Get("Content-Type")) {
		h.Set("Content-Encoding", "gzip")
		h.Add("Vary", "Accept-Encoding")
		h.Del("Content-Length")
		g.gz = gzip.NewWriter(g.ResponseWriter)
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipWriter) Write(b []byte) (int, error) {
	if !g.wrote {
		g.WriteHeader(http.StatusOK)
	}
	if g.gz != nil {
		return g.gz.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

func (g *gzipWriter) close() error {
	if g.gz != nil {
		return g.gz.Close()
	}
	return nil
}

func compressible(contentType string) bool {
	mt := strings.ToLower(strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0]))
	switch mt {
	case "text/html", "text/css", "application/javascript", "text/javascript", "image/svg+xml":
		return true
	}
	return false
}
