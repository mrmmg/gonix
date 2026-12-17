package webpanel

import (
	"sync"
	"time"
)

// limiter counts failed logins per key (an IP or a user name) in memory.
// After maxFree failures the key is locked for a growing delay.
type limiter struct {
	mu      sync.Mutex
	entries map[string]*attempt
	maxFree int
	base    time.Duration
	max     time.Duration
	cap     int // most keys remembered, so the table cannot grow without bound
}

type attempt struct {
	fails int
	until time.Time
	last  time.Time
}

func newLimiter() *limiter {
	return &limiter{entries: map[string]*attempt{}, maxFree: 5, base: 30 * time.Second, max: 15 * time.Minute, cap: 10_000}
}

// blocked returns how long key must still wait; 0 means go ahead.
func (l *limiter) blocked(key string, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := l.entries[key]
	if a == nil || !now.Before(a.until) {
		return 0
	}
	return a.until.Sub(now)
}

// fail records a failure and reports whether it just started a lockout.
func (l *limiter) fail(key string, now time.Time) (lockedNow bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a := l.entries[key]
	if a == nil {
		l.evictLocked(now)
		a = &attempt{}
		l.entries[key] = a
	}
	// A quiet hour forgives old failures.
	if now.Sub(a.last) > time.Hour {
		a.fails = 0
	}
	a.fails++
	a.last = now
	if a.fails > l.maxFree {
		d := l.base << (a.fails - l.maxFree - 1)
		if d > l.max || d <= 0 {
			d = l.max
		}
		a.until = now.Add(d)
		return true
	}
	return false
}

// success forgets a key's failures.
func (l *limiter) success(key string) {
	l.mu.Lock()
	delete(l.entries, key)
	l.mu.Unlock()
}

// evictLocked makes room: drop forgiven entries first, then the oldest.
func (l *limiter) evictLocked(now time.Time) {
	if len(l.entries) < l.cap {
		return
	}
	var oldestKey string
	var oldest time.Time
	for k, a := range l.entries {
		if now.Sub(a.last) > time.Hour && !now.Before(a.until) {
			delete(l.entries, k)
			continue
		}
		if oldestKey == "" || a.last.Before(oldest) {
			oldestKey, oldest = k, a.last
		}
	}
	if len(l.entries) >= l.cap && oldestKey != "" {
		delete(l.entries, oldestKey)
	}
}
