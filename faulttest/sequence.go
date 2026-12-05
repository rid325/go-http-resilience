package faulttest

import (
	"net/http"
	"sync"
	"time"
)

// Step defines the response for one call in a scripted fault sequence.
type Step struct {
	Status int
	Delay  time.Duration
	Body   string
}

// SequenceHandler replays a deterministic list of HTTP responses.
type SequenceHandler struct {
	mu    sync.Mutex
	Steps []Step
	idx   int
}

func (s *SequenceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	var step Step
	if len(s.Steps) > 0 {
		if s.idx < len(s.Steps) {
			step = s.Steps[s.idx]
			s.idx++
		} else {
			step = s.Steps[len(s.Steps)-1]
		}
	} else {
		step = Step{Status: http.StatusOK}
	}
	s.mu.Unlock()

	if step.Delay > 0 {
		time.Sleep(step.Delay)
	}
	status := step.Status
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	if step.Body != "" {
		_, _ = w.Write([]byte(step.Body))
	}
}
