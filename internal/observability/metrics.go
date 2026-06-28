package observability

import (
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type Metrics struct {
	requestsTotal   int64
	requestsActive  int64
	searchesTotal   int64
	indexedDocs     int64
	startTime       time.Time
	responseTimes   []float64
	mu              sync.RWMutex
}

func NewMetrics() *Metrics {
	return &Metrics{
		startTime: time.Now(),
	}
}

func (m *Metrics) IncrRequests() {
	atomic.AddInt64(&m.requestsTotal, 1)
	atomic.AddInt64(&m.requestsActive, 1)
}

func (m *Metrics) DecrRequests() {
	atomic.AddInt64(&m.requestsActive, -1)
}

func (m *Metrics) IncrSearches() {
	atomic.AddInt64(&m.searchesTotal, 1)
}

func (m *Metrics) IncrIndexedDocs(n int64) {
	atomic.AddInt64(&m.indexedDocs, n)
}

func (m *Metrics) RecordResponseTime(duration float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responseTimes = append(m.responseTimes, duration)
	if len(m.responseTimes) > 1000 {
		m.responseTimes = m.responseTimes[1:]
	}
}

func (m *Metrics) Snapshot() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var p50, p99, avg float64
	if len(m.responseTimes) > 0 {
		sorted := make([]float64, len(m.responseTimes))
		copy(sorted, m.responseTimes)
		for i := range sorted {
			for j := i + 1; j < len(sorted); j++ {
				if sorted[i] > sorted[j] {
					sorted[i], sorted[j] = sorted[j], sorted[i]
				}
			}
		}
		p50 = sorted[len(sorted)*50/100]
		p99 = sorted[len(sorted)*99/100]
		total := 0.0
		for _, v := range sorted {
			total += v
		}
		avg = total / float64(len(sorted))
	}

	return map[string]interface{}{
		"uptime_seconds":   time.Since(m.startTime).Seconds(),
		"requests_total":   atomic.LoadInt64(&m.requestsTotal),
		"requests_active":  atomic.LoadInt64(&m.requestsActive),
		"searches_total":   atomic.LoadInt64(&m.searchesTotal),
		"indexed_docs":     atomic.LoadInt64(&m.indexedDocs),
		"response_p50_ms":  p50 * 1000,
		"response_p99_ms":  p99 * 1000,
		"response_avg_ms":  avg * 1000,
	}
}

func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		snapshot := m.Snapshot()
		data, _ := json.Marshal(snapshot)
		w.Write(data)
	})
}
