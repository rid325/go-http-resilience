package retry

import (
	"math/rand"
	"testing"
	"time"
)

func TestBackoffDelayAndCap(t *testing.T) {
	b := Backoff{
		Base:       50 * time.Millisecond,
		Max:        150 * time.Millisecond,
		Multiplier: 2,
	}
	if got := b.Delay(0); got != 50*time.Millisecond {
		t.Fatalf("attempt 0 = %v, want 50ms", got)
	}
	if got := b.Delay(1); got != 100*time.Millisecond {
		t.Fatalf("attempt 1 = %v, want 100ms", got)
	}
	if got := b.Delay(3); got != 150*time.Millisecond {
		t.Fatalf("attempt 3 = %v, want capped 150ms", got)
	}
}

func TestBackoffJitterBounds(t *testing.T) {
	b := Backoff{
		Base:   100 * time.Millisecond,
		Max:    time.Second,
		Jitter: 0.25,
		Rand:   rand.New(rand.NewSource(42)),
	}
	for i := 0; i < 25; i++ {
		d := b.Delay(0)
		if d < 75*time.Millisecond || d > 125*time.Millisecond {
			t.Fatalf("jittered delay %v outside [75ms, 125ms]", d)
		}
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	if d, ok := ParseRetryAfter("5", now); !ok || d != 5*time.Second {
		t.Fatalf("seconds parse got (%v, %v)", d, ok)
	}
	hdr := now.Add(10 * time.Second).Format(time.RFC1123)
	if d, ok := ParseRetryAfter(hdr, now); !ok || d != 10*time.Second {
		t.Fatalf("date parse got (%v, %v)", d, ok)
	}
	if _, ok := ParseRetryAfter("invalid", now); ok {
		t.Fatal("expected invalid Retry-After to return false")
	}
}
