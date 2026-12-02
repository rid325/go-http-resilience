package breaker

import (
	"errors"
	"sync"
	"time"
)

// State represents the circuit breaker state.
type State string

const (
	StateClosed   State = "closed"
	StateOpen     State = "open"
	StateHalfOpen State = "half-open"
)

// ErrOpen is returned when a call is rejected because the circuit is open.
var ErrOpen = errors.New("circuit breaker is open")

// Breaker prevents cascading failures by tripping after repeated errors.
type Breaker struct {
	mu               sync.Mutex
	failureThreshold int
	openDuration     time.Duration
	now              func() time.Time

	state       State
	failures    int
	openedUntil time.Time
}

// New creates a Breaker that opens after failureThreshold consecutive errors.
func New(failureThreshold int, openDuration time.Duration, now func() time.Time) *Breaker {
	if failureThreshold < 1 {
		failureThreshold = 3
	}
	if openDuration <= 0 {
		openDuration = 10 * time.Second
	}
	if now == nil {
		now = time.Now
	}
	return &Breaker{
		failureThreshold: failureThreshold,
		openDuration:     openDuration,
		now:              now,
		state:            StateClosed,
	}
}

// State returns the current breaker state, transitioning Open -> HalfOpen after cooldown.
func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == StateOpen && !b.now().Before(b.openedUntil) {
		b.state = StateHalfOpen
	}
	return b.state
}

// Allow reports whether a request is allowed to execute.
func (b *Breaker) Allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == StateOpen {
		if b.now().Before(b.openedUntil) {
			return ErrOpen
		}
		b.state = StateHalfOpen
	}
	return nil
}

// Record updates the breaker state based on the outcome of a request.
func (b *Breaker) Record(success bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if success {
		b.failures = 0
		b.state = StateClosed
		return
	}
	b.failures++
	if b.state == StateHalfOpen || b.failures >= b.failureThreshold {
		b.state = StateOpen
		b.openedUntil = b.now().Add(b.openDuration)
	}
}
