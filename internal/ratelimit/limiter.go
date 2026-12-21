package ratelimit

import (
	"sync"
	"time"
)

// SlidingWindow enforces per-key request limits safely across concurrent workers
// and periodically evicts stale keys so memory stays bounded.
type SlidingWindow struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	hits    map[string][]time.Time
	ops     int
	pruneAt int
}

func NewSlidingWindow(limit int, window time.Duration) *SlidingWindow {
	if limit <= 0 {
		limit = 30
	}
	if window <= 0 {
		window = time.Minute
	}
	return &SlidingWindow{
		limit:   limit,
		window:  window,
		hits:    make(map[string][]time.Time),
		pruneAt: 256,
	}
}

// Allow reports whether a new event for key fits inside the window.
func (sw *SlidingWindow) Allow(key string) bool {
	return sw.AllowAt(key, time.Now())
}

// AllowAt is deterministic for unit testing.
func (sw *SlidingWindow) AllowAt(key string, now time.Time) bool {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	sw.ops++
	if sw.ops >= sw.pruneAt {
		sw.ops = 0
		sw.pruneLocked(now)
	}

	cutoff := now.Add(-sw.window)
	prev := sw.hits[key]
	valid := prev[:0]
	for _, ts := range prev {
		if ts.After(cutoff) {
			valid = append(valid, ts)
		}
	}

	if len(valid) >= sw.limit {
		sw.hits[key] = valid
		return false
	}

	valid = append(valid, now)
	sw.hits[key] = valid
	return true
}

// Prune removes inactive keys whose timestamps have all expired before now-window.
func (sw *SlidingWindow) Prune(now time.Time) {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	sw.pruneLocked(now)
}

func (sw *SlidingWindow) pruneLocked(now time.Time) {
	cutoff := now.Add(-sw.window)
	for k, timestamps := range sw.hits {
		hasFresh := false
		for _, ts := range timestamps {
			if ts.After(cutoff) {
				hasFresh = true
				break
			}
		}
		if !hasFresh {
			delete(sw.hits, k)
		}
	}
}

// Len returns the number of currently tracked keys.
func (sw *SlidingWindow) Len() int {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	return len(sw.hits)
}

// Remaining returns how many events remain in the current window for key.
func (sw *SlidingWindow) Remaining(key string, now time.Time) int {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	cutoff := now.Add(-sw.window)
	count := 0
	for _, ts := range sw.hits[key] {
		if ts.After(cutoff) {
			count++
		}
	}
	rem := sw.limit - count
	if rem < 0 {
		return 0
	}
	return rem
}
