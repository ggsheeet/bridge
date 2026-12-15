package web

import (
	"net"
	"net/http"
	"strings"
)

// ClientIP returns the caller's IP. It prefers Fly-Client-IP only when
// TrustFlyClientIP is set. Otherwise it returns the host part of RemoteAddr.
// Callers must not write the result to logs.
func (c Config) ClientIP(r *http.Request) string {
	if c.TrustFlyClientIP {
		if v := strings.TrimSpace(r.Header.Get("Fly-Client-IP")); v != "" {
			return v
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
