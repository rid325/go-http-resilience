package ratelimit

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRoundTripperDeniesWhenEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	bucket := NewBucket(1, 1, func() time.Time { return now })
	client := &http.Client{Transport: &RoundTripper{Bucket: bucket}}

	resp, err := client.Get(srv.URL)
	if err != nil {
		t.Fatalf("first call unexpected err: %v", err)
	}
	_ = resp.Body.Close()

	if _, err := client.Get(srv.URL); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
}
