package retry

import (
	"io"
	"net/http"
	"time"
)

// RoundTripper retries idempotent HTTP requests on transient failures.
type RoundTripper struct {
	Base        http.RoundTripper
	MaxAttempts int
	Backoff     Backoff
	Now         func() time.Time
	Sleep       func(time.Duration)
}

func (rt *RoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	base := rt.Base
	if base == nil {
		base = http.DefaultTransport
	}
	maxAttempts := rt.MaxAttempts
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	nowFn := rt.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	sleepFn := rt.Sleep
	if sleepFn == nil {
		sleepFn = time.Sleep
	}

	var resp *http.Response
	var err error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		cloned := req.Clone(req.Context())
		if req.Body != nil && req.GetBody != nil {
			body, gerr := req.GetBody()
			if gerr != nil {
				return nil, gerr
			}
			cloned.Body = body
		}

		resp, err = base.RoundTrip(cloned)
		shouldRetry := isRetryable(req.Method, resp, err)
		if !shouldRetry || attempt == maxAttempts-1 {
			return resp, err
		}

		wait := rt.Backoff.Delay(attempt)
		if resp != nil {
			if ra, ok := ParseRetryAfter(resp.Header.Get("Retry-After"), nowFn()); ok {
				wait = ra
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}

		if req.Context().Err() != nil {
			return nil, req.Context().Err()
		}
		sleepFn(wait)
	}
	return resp, err
}

func isRetryable(method string, resp *http.Response, err error) bool {
	if method != http.MethodGet && method != http.MethodHead && method != http.MethodPut && method != http.MethodDelete && method != http.MethodOptions {
		return false
	}
	if err != nil {
		return true
	}
	if resp == nil {
		return false
	}
	return resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusBadGateway ||
		resp.StatusCode == http.StatusServiceUnavailable ||
		resp.StatusCode == http.StatusGatewayTimeout
}
