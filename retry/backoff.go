package retry

import (
	"math"
	"math/rand"
	"strconv"
	"time"
)

// Backoff computes wait delays between retry attempts.
type Backoff struct {
	Base       time.Duration
	Max        time.Duration
	Multiplier float64
	Jitter     float64
	Rand       *rand.Rand
}

// Delay returns the wait duration for the given zero-based retry attempt.
func (b Backoff) Delay(attempt int) time.Duration {
	base := b.Base
	if base <= 0 {
		base = 100 * time.Millisecond
	}
	mult := b.Multiplier
	if mult <= 1 {
		mult = 2
	}
	d := float64(base) * math.Pow(mult, float64(attempt))
	if b.Max > 0 && d > float64(b.Max) {
		d = float64(b.Max)
	}
	if b.Jitter > 0 {
		r := b.Rand
		var sample float64
		if r != nil {
			sample = r.Float64()
		} else {
			sample = rand.Float64()
		}
		spread := d * b.Jitter
		d = d - spread + (2 * spread * sample)
		if d < 0 {
			d = 0
		}
	}
	return time.Duration(d)
}

// ParseRetryAfter parses an HTTP Retry-After header as seconds or HTTP-date.
func ParseRetryAfter(value string, now time.Time) (time.Duration, bool) {
	if value == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(value); err == nil {
		if secs < 0 {
			secs = 0
		}
		return time.Duration(secs) * time.Second, true
	}
	if t, err := time.Parse(time.RFC1123, value); err == nil {
		d := t.Sub(now)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}
