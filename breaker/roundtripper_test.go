package breaker

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBreakerRoundTripperOpensOn500(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	cb := New(2, 10*time.Second, func() time.Time { return now })
	client := &http.Client{Transport: &RoundTripper{Breaker: cb}}

	for i := 0; i < 2; i++ {
		resp, err := client.Get(srv.URL)
		if err != nil {
			t.Fatalf("call %d unexpected error: %v", i+1, err)
		}
		_ = resp.Body.Close()
	}

	if _, err := client.Get(srv.URL); !errors.Is(err, ErrOpen) {
		t.Fatalf("expected ErrOpen on 3rd call, got %v", err)
	}
}
