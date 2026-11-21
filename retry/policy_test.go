package retry

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRetryBudget(t *testing.T) {
	b := &Budget{Remaining: 2}
	if !b.Consume() || !b.Consume() {
		t.Fatal("expected first two budget consumptions to succeed")
	}
	if b.Consume() {
		t.Fatal("expected exhausted budget to deny retry")
	}
}

func TestRetryOnStatuses(t *testing.T) {
	policy := RetryOnStatuses(http.StatusTooManyRequests, http.StatusServiceUnavailable)
	req := httptest.NewRequest(http.MethodGet, "http://example.local", nil)

	if !policy(0, req, &http.Response{StatusCode: http.StatusTooManyRequests}, nil) {
		t.Fatal("expected 429 to be retried")
	}
	if policy(0, req, &http.Response{StatusCode: http.StatusBadRequest}, nil) {
		t.Fatal("expected 400 not to be retried")
	}
}
