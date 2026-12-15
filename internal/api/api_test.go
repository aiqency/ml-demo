package api

import (
	"github.com/aiqency/ml-demo/internal/metrics"
	"github.com/aiqency/ml-demo/internal/model"
	"github.com/aiqency/ml-demo/internal/service"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fake struct{}

func (fake) Predict(i model.Input) (model.Result, error) {
	if i.Amount < 0 {
		return model.Result{}, model.ErrInvalidInput
	}
	return model.Result{Fraud: true, FraudProbability: .97, ModelVersion: "test"}, nil
}
func TestPredictionEndpoint(t *testing.T) {
	m := metrics.New("test")
	h := New(service.New(fake{}), m, slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	r := httptest.NewRequest("POST", "/predict", strings.NewReader(`{"amount":5000,"country_risk":0.9,"transactions_last_hour":8,"account_age_days":12}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"fraud_probability":0.97`) {
		t.Fatalf("status %d body %s", w.Code, w.Body.String())
	}
}
func TestInvalidAndHealthHandlers(t *testing.T) {
	h := New(service.New(fake{}), metrics.New("test"), slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	for _, tc := range []struct {
		method, path, body string
		want               int
	}{{"POST", "/predict", `{"amount":-2}`, 400}, {"POST", "/predict", `{"wat":3}`, 400}, {"GET", "/health", "", 200}, {"GET", "/ready", "", 200}} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s %s status %d want %d", tc.method, tc.path, w.Code, tc.want)
		}
	}
}

func TestPredictionBodyLimit(t *testing.T) {
	h := New(service.New(fake{}), metrics.New("test"), slog.New(slog.NewTextHandler(io.Discard, nil))).Handler()
	r := httptest.NewRequest("POST", "/predict", strings.NewReader(strings.Repeat(" ", (1<<20)+1)))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status %d want %d", w.Code, http.StatusRequestEntityTooLarge)
	}
}
