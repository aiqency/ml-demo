package api

import (
	"encoding/json"
	"errors"
	"github.com/aiqency/ml-demo/internal/metrics"
	"github.com/aiqency/ml-demo/internal/model"
	"github.com/aiqency/ml-demo/internal/service"
	"io"
	"log/slog"
	"net/http"
)

type API struct {
	svc     *service.Service
	metrics *metrics.Metrics
	logger  *slog.Logger
	ready   bool
}

func New(s *service.Service, m *metrics.Metrics, l *slog.Logger) *API {
	return &API{svc: s, metrics: m, logger: l, ready: true}
}
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {
		if !a.ready {
			http.Error(w, "model unavailable", 503)
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ready\n"))
	})
	mux.HandleFunc("GET /metrics", a.metrics.Handler)
	mux.HandleFunc("POST /predict", a.predict)
	return metrics.Middleware(a.metrics, mux)
}
func (a *API) predict(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	var in model.Input
	if err := d.Decode(&in); err != nil {
		a.metrics.PredictionError()
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "invalid JSON request", 400)
		return
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		a.metrics.PredictionError()
		http.Error(w, "request must contain one JSON object", 400)
		return
	}
	result, err := a.svc.Predict(in)
	if err != nil {
		a.metrics.PredictionError()
		http.Error(w, "invalid transaction input", 400)
		return
	}
	a.metrics.Prediction()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	if err := json.NewEncoder(w).Encode(result); err != nil {
		a.logger.Error("encode response", "error", err)
	}
}
