package web

import (
	"io"
	"net/http"
)

const beaconMaxBody = 256

// beacon accepts POST /v and always answers 204. Nothing is recorded in T0.
// T4 adds recording, filters, and the rate limit.
func beacon(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, beaconMaxBody)
	_, _ = io.Copy(io.Discard, r.Body)
	w.WriteHeader(http.StatusNoContent)
}
