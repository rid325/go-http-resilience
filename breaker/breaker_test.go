package breaker

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestBreakerTransitions(t *testing.T) {
	now := time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC)
	cb := New(2, 5*time.Second, func() time.Time { return now })

	if err := cb.Allow(); err != nil {
		t.Fatalf("closed breaker denied call: %v", err)
	}
	cb.Record(false)
	if cb.State() != StateClosed {
		t.Fatalf("expected closed after 1 failure, got %s", cb.State())
	}
	cb.Record(false)
	if cb.State() != StateOpen {
		t.Fatalf("expected open after 2 failures, got %s", cb.State())
	}
	if err := cb.Allow(); !errors.Is(err, ErrOpen) {
		t.Fatalf("expected ErrOpen, got %v", err)
	}

	now = now.Add(6 * time.Second)
	if cb.State() != StateHalfOpen {
		t.Fatalf("expected half-open after cooldown, got %s", cb.State())
	}
	cb.Record(true)
	if cb.State() != StateClosed {
		t.Fatalf("expected closed after probe success, got %s", cb.State())
	}
}

func TestBreakerConcurrentSafety(t *testing.T) {
	cb := New(5, time.Second, nil)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_ = cb.Allow()
			cb.Record(id%2 == 0)
			_ = cb.State()
		}(i)
	}
	wg.Wait()
}
