// Package chaos implements opt-in fault injection used to exercise SLOs,
// alerts and dashboards. It is disabled unless explicitly configured.
package chaos

import (
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
)

// Config controls injected faults.
type Config struct {
	// ErrorRate is the fraction (0..1) of requests that fail with HTTP 503.
	ErrorRate float64 `json:"error_rate"`
	// LatencyRate is the fraction (0..1) of requests that get extra latency.
	LatencyRate float64 `json:"latency_rate"`
	// LatencyMS is the extra delay, in milliseconds, added to affected requests.
	LatencyMS int `json:"latency_ms"`
}

// Valid reports whether the config is within bounds.
func (c Config) Valid() bool {
	return c.ErrorRate >= 0 && c.ErrorRate <= 1 &&
		c.LatencyRate >= 0 && c.LatencyRate <= 1 &&
		c.LatencyMS >= 0 && c.LatencyMS <= 30_000
}

// Injector holds the active fault config. The zero value injects nothing.
type Injector struct {
	mu   sync.RWMutex
	cfg  Config
	rand func() float64
}

// New returns an injector using the given config.
func New(cfg Config) *Injector {
	return &Injector{cfg: cfg, rand: rand.Float64}
}

// Get returns the current config.
func (i *Injector) Get() Config {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.cfg
}

// Set replaces the current config.
func (i *Injector) Set(c Config) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.cfg = c
}

func (i *Injector) roll() float64 {
	if i.rand == nil {
		return rand.Float64()
	}
	return i.rand()
}

// Middleware wraps a handler, injecting latency and errors per the config.
func (i *Injector) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg := i.Get()
		if cfg.LatencyRate > 0 && i.roll() < cfg.LatencyRate {
			select {
			case <-time.After(time.Duration(cfg.LatencyMS) * time.Millisecond):
			case <-r.Context().Done():
				return
			}
		}
		if cfg.ErrorRate > 0 && i.roll() < cfg.ErrorRate {
			http.Error(w, `{"error":"injected fault"}`, http.StatusServiceUnavailable)
			return
		}
		next.ServeHTTP(w, r)
	})
}
