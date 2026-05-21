package limiter

import (
	"sync/atomic"
)

// Metrics holds the thread-safe overall statistics.
type Metrics struct {
	totalRequests   atomic.Uint64
	allowedRequests atomic.Uint64
	blockedRequests atomic.Uint64
	activeLimit     atomic.Uint64 // Current allowed requests per second per client
}

// MetricsSnapshot is a JSON-serializable snapshot of the metrics.
type MetricsSnapshot struct {
	TotalRequests   uint64  `json:"total_requests"`
	AllowedRequests uint64  `json:"allowed_requests"`
	BlockedRequests uint64  `json:"blocked_requests"`
	ActiveLimit     uint64  `json:"active_limit_per_second"`
	MemoryMB        float64 `json:"memory_mb"`
}

// NewMetrics initializes a new Metrics instance.
func NewMetrics() *Metrics {
	return &Metrics{}
}

// IncTotal increments the total request count.
func (m *Metrics) IncTotal() {
	m.totalRequests.Add(1)
}

// IncAllowed increments the allowed request count.
func (m *Metrics) IncAllowed() {
	m.allowedRequests.Add(1)
}

// IncBlocked increments the blocked request count.
func (m *Metrics) IncBlocked() {
	m.blockedRequests.Add(1)
}

// SetActiveLimit updates the current active rate limit.
func (m *Metrics) SetActiveLimit(limit uint64) {
	m.activeLimit.Store(limit)
}

// Snapshot returns a point-in-time copy of the metrics for serialization.
func (m *Metrics) Snapshot() MetricsSnapshot {
	return MetricsSnapshot{
		TotalRequests:   m.totalRequests.Load(),
		AllowedRequests: m.allowedRequests.Load(),
		BlockedRequests: m.blockedRequests.Load(),
		ActiveLimit:     m.activeLimit.Load(),
	}
}

// Reset resets all cumulative counters to zero.
func (m *Metrics) Reset() {
	m.totalRequests.Store(0)
	m.allowedRequests.Store(0)
	m.blockedRequests.Store(0)
}
