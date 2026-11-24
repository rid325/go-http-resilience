package breaker

import "sync/atomic"

// Snapshot holds point-in-time circuit breaker counters.
type Snapshot struct {
	Allowed   uint64 `json:"allowed"`
	Rejected  uint64 `json:"rejected"`
	Succeeded uint64 `json:"succeeded"`
	Failed    uint64 `json:"failed"`
}

// Metrics tracks breaker call outcomes lock-free.
type Metrics struct {
	allowed   atomic.Uint64
	rejected  atomic.Uint64
	succeeded atomic.Uint64
	failed    atomic.Uint64
}

func (m *Metrics) IncAllowed()   { m.allowed.Add(1) }
func (m *Metrics) IncRejected()  { m.rejected.Add(1) }
func (m *Metrics) IncSucceeded() { m.succeeded.Add(1) }
func (m *Metrics) IncFailed()    { m.failed.Add(1) }

// Snapshot returns a copy of current counter values.
func (m *Metrics) Snapshot() Snapshot {
	return Snapshot{
		Allowed:   m.allowed.Load(),
		Rejected:  m.rejected.Load(),
		Succeeded: m.succeeded.Load(),
		Failed:    m.failed.Load(),
	}
}
