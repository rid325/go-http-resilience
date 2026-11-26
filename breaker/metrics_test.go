package breaker

import "testing"

func TestMetricsSnapshot(t *testing.T) {
	var m Metrics
	m.IncAllowed()
	m.IncAllowed()
	m.IncSucceeded()
	m.IncFailed()
	m.IncRejected()

	got := m.Snapshot()
	if got.Allowed != 2 || got.Succeeded != 1 || got.Failed != 1 || got.Rejected != 1 {
		t.Fatalf("unexpected snapshot: %+v", got)
	}
}
