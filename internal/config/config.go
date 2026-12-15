package config

import (
	"os"
	"time"
)

type Config struct {
	Addr, ModelPath                                         string
	ReadTimeout, WriteTimeout, IdleTimeout, ShutdownTimeout time.Duration
}

func Load() Config {
	return Config{Addr: get("HTTP_ADDR", ":8080"), ModelPath: get("MODEL_PATH", "model/artifacts/fraud_model.json"), ReadTimeout: duration("READ_TIMEOUT", "5s"), WriteTimeout: duration("WRITE_TIMEOUT", "10s"), IdleTimeout: duration("IDLE_TIMEOUT", "60s"), ShutdownTimeout: duration("SHUTDOWN_TIMEOUT", "10s")}
}
func get(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func duration(k, d string) time.Duration {
	v, e := time.ParseDuration(get(k, d))
	if e != nil || v <= 0 {
		return 5 * time.Second
	}
	return v
}
