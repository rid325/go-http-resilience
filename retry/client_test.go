package retry

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestRoundTripperRetries503ThenSucceeds(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := &http.Client{
		Transport: &RoundTripper{
			MaxAttempts: 4,
			Backoff:     Backoff{Base: time.Millisecond, Max: 5 * time.Millisecond},
			Sleep:       func(time.Duration) {},
		},
	}

	resp, err := client.Get(srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK || hits.Load() != 3 {
		t.Fatalf("got status=%d hits=%d, want status=200 hits=3", resp.StatusCode, hits.Load())
	}
}

func TestRoundTripperDoesNotRetryPOST(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	client := &http.Client{
		Transport: &RoundTripper{
			MaxAttempts: 3,
			Sleep:       func(time.Duration) {},
		},
	}

	resp, err := client.Post(srv.URL, "application/json", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()

	if hits.Load() != 1 {
		t.Fatalf("POST retried %d times, want 1", hits.Load())
	}
}
