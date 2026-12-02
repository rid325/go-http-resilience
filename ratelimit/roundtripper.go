package ratelimit

import (
	"errors"
	"net/http"
)

// ErrRateLimited is returned when the token bucket denies an outbound request.
var ErrRateLimited = errors.New("rate limit exceeded")

// RoundTripper guards outbound HTTP calls using a token Bucket.
type RoundTripper struct {
	Base   http.RoundTripper
	Bucket *Bucket
}

func (rt *RoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if !rt.Bucket.Allow() {
		return nil, ErrRateLimited
	}
	base := rt.Base
	if base == nil {
		base = http.DefaultTransport
	}
	return base.RoundTrip(req)
}
