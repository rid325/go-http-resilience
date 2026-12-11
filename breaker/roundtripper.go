package breaker

import "net/http"

// RoundTripper guards HTTP calls with a circuit Breaker.
type RoundTripper struct {
	Base    http.RoundTripper
	Breaker *Breaker
}

func (rt *RoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := rt.Breaker.Allow(); err != nil {
		return nil, err
	}
	base := rt.Base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if err != nil || (resp != nil && resp.StatusCode >= http.StatusInternalServerError) {
		rt.Breaker.Record(false)
		return resp, err
	}
	rt.Breaker.Record(true)
	return resp, nil
}
