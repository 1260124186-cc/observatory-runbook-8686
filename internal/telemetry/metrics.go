package telemetry

import "sync/atomic"

type Metrics struct {
	requests atomic.Int64
	failures atomic.Int64
}

func (m *Metrics) Request()               { m.requests.Add(1) }
func (m *Metrics) Failure()               { m.failures.Add(1) }
func (m *Metrics) Values() (int64, int64) { return m.requests.Load(), m.failures.Load() }
