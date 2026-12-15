package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type Metrics struct {
	requests      atomic.Uint64
	predictions   atomic.Uint64
	predErrors    atomic.Uint64
	httpErrors    atomic.Uint64
	durationNanos atomic.Uint64
	model         string
}

func New(version string) *Metrics { return &Metrics{model: version} }
func (m *Metrics) RecordRequest(d time.Duration, status int) {
	m.requests.Add(1)
	m.durationNanos.Add(uint64(d))
	if status >= 400 {
		m.httpErrors.Add(1)
	}
}
func (m *Metrics) Prediction()      { m.predictions.Add(1) }
func (m *Metrics) PredictionError() { m.predErrors.Add(1) }
func (m *Metrics) Handler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	n := m.requests.Load()
	total := float64(m.durationNanos.Load()) / 1e9
	avg := 0.0
	if n > 0 {
		avg = total / float64(n)
	}
	fmt.Fprintf(w, "# TYPE http_requests_total counter\nhttp_requests_total %d\n# TYPE http_request_duration_seconds_sum counter\nhttp_request_duration_seconds_sum %f\n# TYPE http_request_duration_seconds_count counter\nhttp_request_duration_seconds_count %d\n# TYPE http_request_duration_seconds gauge\nhttp_request_duration_seconds %f\n# TYPE predictions_total counter\npredictions_total %d\n# TYPE prediction_errors_total counter\nprediction_errors_total %d\n# TYPE http_errors_total counter\nhttp_errors_total %d\n# TYPE model_info gauge\nmodel_info{version=%q} 1\n", n, total, n, avg, m.predictions.Load(), m.predErrors.Load(), m.httpErrors.Load(), m.model)
}
func Middleware(m *Metrics, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		m.RecordRequest(time.Since(start), sw.status)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(s int) { w.status = s; w.ResponseWriter.WriteHeader(s) }
