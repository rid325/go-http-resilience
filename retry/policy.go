package retry

import "net/http"

// Policy decides whether a request outcome should be retried.
type Policy func(attempt int, req *http.Request, resp *http.Response, err error) bool

// Budget caps total retries allowed across a shared client instance.
type Budget struct {
	Remaining int
}

// Consume decrements the retry budget and reports whether a retry is allowed.
func (b *Budget) Consume() bool {
	if b.Remaining <= 0 {
		return false
	}
	b.Remaining--
	return true
}

// RetryOnStatuses returns a Policy matching the provided HTTP status codes.
func RetryOnStatuses(codes ...int) Policy {
	set := make(map[int]bool, len(codes))
	for _, c := range codes {
		set[c] = true
	}
	return func(_ int, req *http.Request, resp *http.Response, err error) bool {
		if err != nil {
			return req != nil && (req.Method == http.MethodGet || req.Method == http.MethodHead)
		}
		return resp != nil && set[resp.StatusCode]
	}
}
