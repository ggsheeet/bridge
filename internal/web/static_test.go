package web

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func svgDigest(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(publicDir(t), "bridge_text.svg"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestStaticETagAndCachePolicies(t *testing.T) {
	h := newTestHandler(t, Config{})
	digest := svgDigest(t)
	etag := `"` + digest + `"`

	t.Run("plain request gets short cache and ETag", func(t *testing.T) {
		rr := do(h, newReq("GET", "/static/bridge_text.svg", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("status = %d", rr.Code)
		}
		if got := rr.Header().Get("ETag"); got != etag {
			t.Errorf("ETag = %q, want %q", got, etag)
		}
		if got := rr.Header().Get("Cache-Control"); got != "public, max-age=300" {
			t.Errorf("Cache-Control = %q", got)
		}
		if got := rr.Header().Get("Content-Type"); got != "image/svg+xml" {
			t.Errorf("Content-Type = %q", got)
		}
	})

	t.Run("matching v gets immutable cache", func(t *testing.T) {
		rr := do(h, newReq("GET", "/static/bridge_text.svg?v="+digest, nil))
		if got := rr.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
			t.Errorf("Cache-Control = %q", got)
		}
	})

	t.Run("wrong v gets short cache", func(t *testing.T) {
		rr := do(h, newReq("GET", "/static/bridge_text.svg?v=deadbeef", nil))
		if got := rr.Header().Get("Cache-Control"); got != "public, max-age=300" {
			t.Errorf("Cache-Control = %q", got)
		}
	})

	t.Run("If-None-Match returns 304 with no body", func(t *testing.T) {
		r := newReq("GET", "/static/bridge_text.svg", nil)
		r.Header.Set("If-None-Match", etag)
		rr := do(h, r)
		if rr.Code != http.StatusNotModified {
			t.Fatalf("status = %d, want 304", rr.Code)
		}
		if rr.Body.Len() != 0 {
			t.Errorf("304 had a body of %d bytes", rr.Body.Len())
		}
	})

	t.Run("non-matching If-None-Match returns 200", func(t *testing.T) {
		r := newReq("GET", "/static/bridge_text.svg", nil)
		r.Header.Set("If-None-Match", `"0000"`)
		if rr := do(h, r); rr.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rr.Code)
		}
	})

	t.Run("missing file is 404", func(t *testing.T) {
		if rr := do(h, newReq("GET", "/static/nope.svg", nil)); rr.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rr.Code)
		}
	})
}

func TestGzipRoundTripPage(t *testing.T) {
	h := newTestHandler(t, Config{})

	plain := do(h, newReq("GET", "/celebraciones/navidad", nil))
	if plain.Header().Get("Content-Encoding") != "" {
		t.Fatal("uncompressed request got Content-Encoding")
	}

	r := newReq("GET", "/celebraciones/navidad", nil)
	r.Header.Set("Accept-Encoding", "gzip")
	rr := do(h, r)
	if got := rr.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", got)
	}
	if got := rr.Header().Get("Vary"); got != "Accept-Encoding" {
		t.Errorf("Vary = %q", got)
	}
	zr, err := gzip.NewReader(bytes.NewReader(rr.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, plain.Body.Bytes()) {
		t.Error("gzip round trip changed the body")
	}
}

func TestGzipStaticSVG(t *testing.T) {
	h := newTestHandler(t, Config{})
	want, err := os.ReadFile(filepath.Join(publicDir(t), "bridge_text.svg"))
	if err != nil {
		t.Fatal(err)
	}
	r := newReq("GET", "/static/bridge_text.svg", nil)
	r.Header.Set("Accept-Encoding", "gzip, deflate")
	rr := do(h, r)
	if rr.Header().Get("Content-Encoding") != "gzip" {
		t.Fatal("svg not gzipped")
	}
	zr, err := gzip.NewReader(bytes.NewReader(rr.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("svg gzip round trip differs from file")
	}
}

func TestGzipSkipsAlreadyEncoded(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Encoding", "br")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("already-encoded-bytes"))
	})
	r := newReq("GET", "/", nil)
	r.Header.Set("Accept-Encoding", "gzip")
	rr := do(gzipMiddleware(inner), r)
	if got := rr.Header().Get("Content-Encoding"); got != "br" {
		t.Errorf("Content-Encoding = %q, want br untouched", got)
	}
	if rr.Body.String() != "already-encoded-bytes" {
		t.Errorf("body was rewritten: %q", rr.Body.String())
	}
}
