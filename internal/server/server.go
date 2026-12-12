// Package server wires HTTP routes, middleware and health endpoints.
package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync/atomic"

	"github.com/onkar-devworks/sre-slo-platform/internal/chaos"
	"github.com/onkar-devworks/sre-slo-platform/internal/metrics"
	"github.com/onkar-devworks/sre-slo-platform/internal/store"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Options configures the server.
type Options struct {
	Store   *store.Store
	Metrics *metrics.Metrics
	Chaos   *chaos.Injector
	Logger  *slog.Logger
	// EnableAdmin exposes /admin/chaos for fault injection (never in prod).
	EnableAdmin bool
}

// Server is the catalog HTTP API.
type Server struct {
	opts  Options
	ready atomic.Bool
	mux   *http.ServeMux
}

// New builds a server with all routes registered. It starts not-ready;
// call SetReady(true) once dependencies are initialised.
func New(o Options) *Server {
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Chaos == nil {
		o.Chaos = chaos.New(chaos.Config{})
	}
	s := &Server{opts: o, mux: http.NewServeMux()}

	api := func(route string, h http.HandlerFunc) http.Handler {
		return o.Metrics.Instrument(route, o.Chaos.Middleware(h))
	}
	s.mux.Handle("GET /v1/products", api("/v1/products", s.listProducts))
	s.mux.Handle("GET /v1/products/{id}", api("/v1/products/{id}", s.getProduct))
	s.mux.Handle("PUT /v1/products/{id}", api("/v1/products/{id}", s.putProduct))

	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	s.mux.HandleFunc("GET /readyz", s.readyz)
	s.mux.Handle("GET /metrics", promhttp.HandlerFor(o.Metrics.Registry, promhttp.HandlerOpts{}))

	if o.EnableAdmin {
		s.mux.HandleFunc("GET /admin/chaos", func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, o.Chaos.Get())
		})
		s.mux.HandleFunc("PUT /admin/chaos", s.putChaos)
	}
	return s
}

// SetReady flips the readiness probe.
func (s *Server) SetReady(v bool) { s.ready.Store(v) }

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) readyz(w http.ResponseWriter, _ *http.Request) {
	if !s.ready.Load() {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not ready"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) listProducts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": s.opts.Store.List()})
}

func (s *Server) getProduct(w http.ResponseWriter, r *http.Request) {
	p, err := s.opts.Store.Get(r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) putProduct(w http.ResponseWriter, r *http.Request) {
	var p store.Product
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "malformed JSON"})
		return
	}
	p.ID = r.PathValue("id")
	if err := s.opts.Store.Put(p); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) putChaos(w http.ResponseWriter, r *http.Request) {
	var c chaos.Config
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&c); err != nil || !c.Valid() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid chaos config"})
		return
	}
	s.opts.Chaos.Set(c)
	s.opts.Logger.Warn("chaos config updated", "error_rate", c.ErrorRate,
		"latency_rate", c.LatencyRate, "latency_ms", c.LatencyMS)
	writeJSON(w, http.StatusOK, c)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
