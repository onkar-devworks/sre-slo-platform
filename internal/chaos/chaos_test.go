package chaos

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var ok = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

func TestZeroConfigPassesThrough(t *testing.T) {
	rec := httptest.NewRecorder()
	New(Config{}).Middleware(ok).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d", rec.Code)
	}
}

func TestErrorInjection(t *testing.T) {
	i := New(Config{ErrorRate: 0.5})
	i.rand = func() float64 { return 0.1 } // below threshold -> inject
	rec := httptest.NewRecorder()
	i.Middleware(ok).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("code = %d, want 503", rec.Code)
	}
	i.rand = func() float64 { return 0.9 } // above threshold -> pass
	rec = httptest.NewRecorder()
	i.Middleware(ok).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200", rec.Code)
	}
}

func TestLatencyInjection(t *testing.T) {
	i := New(Config{LatencyRate: 1, LatencyMS: 50})
	i.rand = func() float64 { return 0 }
	start := time.Now()
	i.Middleware(ok).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if d := time.Since(start); d < 50*time.Millisecond {
		t.Fatalf("latency = %v, want >= 50ms", d)
	}
}

func TestValid(t *testing.T) {
	cases := map[Config]bool{
		{}:                               true,
		{ErrorRate: 1}:                   true,
		{ErrorRate: 1.1}:                 false,
		{LatencyRate: -0.1}:              false,
		{LatencyMS: 31_000}:              false,
		{LatencyRate: 1, LatencyMS: 500}: true,
	}
	for c, want := range cases {
		if got := c.Valid(); got != want {
			t.Errorf("%+v.Valid() = %v, want %v", c, got, want)
		}
	}
}
