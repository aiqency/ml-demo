package main

import (
	"context"
	"errors"
	"github.com/aiqency/ml-demo/internal/api"
	"github.com/aiqency/ml-demo/internal/config"
	"github.com/aiqency/ml-demo/internal/metrics"
	"github.com/aiqency/ml-demo/internal/model"
	"github.com/aiqency/ml-demo/internal/service"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--healthcheck" {
		r, e := http.Get("http://127.0.0.1:8080/health")
		if e != nil {
			os.Exit(1)
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			os.Exit(1)
		}
		return
	}
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	predictor, err := model.Load(cfg.ModelPath)
	if err != nil {
		logger.Error("load model", "error", err)
		os.Exit(1)
	}
	m := metrics.New(predictor.Version())
	srv := &http.Server{Addr: cfg.Addr, Handler: api.New(service.New(predictor), m, logger).Handler(), ReadTimeout: cfg.ReadTimeout, WriteTimeout: cfg.WriteTimeout, IdleTimeout: cfg.IdleTimeout, ReadHeaderTimeout: 2 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			logger.Error("shutdown", "error", err)
		}
	}()
	logger.Info("server starting", "address", cfg.Addr, "model_version", predictor.Version())
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
