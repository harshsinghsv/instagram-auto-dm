package ratelimit

import (
	"sync"
	"testing"
	"time"
)

func TestSlidingWindowExpiry(t *testing.T) {
	sw := NewSlidingWindow(2, time.Minute)
	base := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	if !sw.AllowAt("acct1", base) {
		t.Fatal("1st request should pass")
	}
	if !sw.AllowAt("acct1", base.Add(10*time.Second)) {
		t.Fatal("2nd request should pass")
	}
	if sw.AllowAt("acct1", base.Add(20*time.Second)) {
		t.Fatal("3rd request within window should be rejected")
	}
	if !sw.AllowAt("acct2", base.Add(20*time.Second)) {
		t.Fatal("different key should have independent quota")
	}
	if !sw.AllowAt("acct1", base.Add(61*time.Second)) {
		t.Fatal("request after window expiry should pass")
	}
}

func TestSlidingWindowConcurrent(t *testing.T) {
	sw := NewSlidingWindow(50, time.Minute)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				sw.Allow("shared")
			}
		}()
	}
	wg.Wait()
}

func TestSlidingWindowPruneEvictsStaleKeys(t *testing.T) {
	sw := NewSlidingWindow(2, time.Minute)
	base := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	sw.AllowAt("old_account", base)
	sw.AllowAt("fresh_account", base.Add(45*time.Second))
	if sw.Len() != 2 {
		t.Fatalf("expected 2 tracked keys, got %d", sw.Len())
	}

	sw.Prune(base.Add(65 * time.Second))
	if sw.Len() != 1 {
		t.Fatalf("expected stale key evicted leaving 1 key, got %d", sw.Len())
	}
}
