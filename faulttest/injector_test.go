package faulttest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInjectorFailFirstN(t *testing.T) {
	in := &Injector{
		FailFirstN: 2,
		FailStatus: http.StatusBadGateway,
	}
	srv := httptest.NewServer(in)
	defer srv.Close()

	wantStatuses := []int{http.StatusBadGateway, http.StatusBadGateway, http.StatusOK}
	for i, want := range wantStatuses {
		resp, err := http.Get(srv.URL)
		if err != nil {
			t.Fatalf("call %d err: %v", i+1, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("call %d status=%d, want %d", i+1, resp.StatusCode, want)
		}
	}
	if in.Calls() != 3 {
		t.Fatalf("Calls()=%d, want 3", in.Calls())
	}
}
