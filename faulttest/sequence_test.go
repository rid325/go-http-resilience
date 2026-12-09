package faulttest

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSequenceHandler(t *testing.T) {
	h := &SequenceHandler{
		Steps: []Step{
			{Status: http.StatusTooManyRequests, Body: "slow down"},
			{Status: http.StatusOK, Body: "recovered"},
		},
	}
	srv := httptest.NewServer(h)
	defer srv.Close()

	want := []struct {
		code int
		body string
	}{
		{http.StatusTooManyRequests, "slow down"},
		{http.StatusOK, "recovered"},
		{http.StatusOK, "recovered"},
	}
	for i, w := range want {
		resp, err := http.Get(srv.URL)
		if err != nil {
			t.Fatalf("call %d err: %v", i+1, err)
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != w.code || string(b) != w.body {
			t.Fatalf("call %d got (%d, %q), want (%d, %q)", i+1, resp.StatusCode, b, w.code, w.body)
		}
	}
}
