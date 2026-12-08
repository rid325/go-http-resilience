package faulttest

import (
	"net/http"
	"sync/atomic"
	"time"
)

// Injector wraps an http.Handler with deterministic faults and latency.
type Injector struct {
	Next       http.Handler
	Delay      time.Duration
	FailFirstN int32
	FailStatus int
	calls      atomic.Int32
}

// Calls returns the number of requests handled.
func (in *Injector) Calls() int32 {
	return in.calls.Load()
}

func (in *Injector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	n := in.calls.Add(1)
	if in.Delay > 0 {
		time.Sleep(in.Delay)
	}
	if n <= in.FailFirstN {
		status := in.FailStatus
		if status == 0 {
			status = http.StatusServiceUnavailable
		}
		w.WriteHeader(status)
		return
	}
	if in.Next != nil {
		in.Next.ServeHTTP(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
}
