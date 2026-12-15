package web

import (
	"sync"
	"time"
)

const (
	// visitRatePerWindow is how many accepted visit events one client IP may record per window.
	visitRatePerWindow = 120
	// visitRateWindow is the fixed window length. It starts at the IP's first event in the window.
	visitRateWindow = time.Minute
	// visitRateMaxKeys caps the number of tracked IPs so memory stays bounded.
	visitRateMaxKeys = 4096
)

// rateLimiter is an in-memory fixed-window counter keyed by client IP.
// Expired windows are dropped on insert. When the map is full, the entry
// with the soonest expiry is evicted to make room.
type rateLimiter struct {
	mu      sync.Mutex
	now     func() time.Time
	entries map[string]rateWindow
}

type rateWindow struct {
	count   int
	expires time.Time
}

func newRateLimiter(now func() time.Time) *rateLimiter {
	return &rateLimiter{now: now, entries: make(map[string]rateWindow)}
}

// allow counts one event for key and reports whether it fits in the window.
// A false return counts nothing. Callers must not log key.
func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()

	w, seen := l.entries[key]
	if seen && now.Before(w.expires) {
		if w.count >= visitRatePerWindow {
			return false
		}
		w.count++
		l.entries[key] = w
		return true
	}

	if !seen {
		l.pruneLocked(now)
		if len(l.entries) >= visitRateMaxKeys {
			l.evictSoonestLocked()
		}
		if len(l.entries) >= visitRateMaxKeys {
			return false
		}
	}
	// New key, or an expired window that restarts at this event.
	l.entries[key] = rateWindow{count: 1, expires: now.Add(visitRateWindow)}
	return true
}

// pruneLocked drops every window that has expired by now. Caller holds l.mu.
func (l *rateLimiter) pruneLocked(now time.Time) {
	for k, w := range l.entries {
		if !now.Before(w.expires) {
			delete(l.entries, k)
		}
	}
}

// evictSoonestLocked removes the entry with the earliest expiry. Caller holds l.mu.
func (l *rateLimiter) evictSoonestLocked() {
	var (
		victim  string
		soonest time.Time
		found   bool
	)
	for k, w := range l.entries {
		if !found || w.expires.Before(soonest) {
			victim, soonest, found = k, w.expires, true
		}
	}
	if found {
		delete(l.entries, victim)
	}
}
