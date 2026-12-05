package ratelimit

import (
	"testing"
	"time"
)

func TestBucketRefill(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	b := NewBucket(2, 2, func() time.Time { return now })

	if !b.Allow() || !b.Allow() {
		t.Fatal("expected initial burst tokens to be allowed")
	}
	if b.Allow() {
		t.Fatal("expected third immediate request to be denied")
	}

	now = now.Add(600 * time.Millisecond)
	if !b.Allow() {
		t.Fatal("expected refilled token after 600ms")
	}
}
