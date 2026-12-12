package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/onkar-devworks/sre-slo-platform/internal/chaos"
	"github.com/onkar-devworks/sre-slo-platform/internal/metrics"
	"github.com/onkar-devworks/sre-slo-platform/internal/store"
)

func newTestServer(t *testing.T, admin bool) (*Server, *httptest.Server) {
	t.Helper()
	s := New(Options{
		Store:       store.New(store.DefaultSeed()...),
		Metrics:     metrics.New(),
		Chaos:       chaos.New(chaos.Config{}),
		EnableAdmin: admin,
	})
	ts := httptest.NewServer(s)
	t.Cleanup(ts.Close)
	return s, ts
}

func do(t *testing.T, method, url, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res, string(b)
}

func TestProductsAPI(t *testing.T) {
	_, ts := newTestServer(t, false)

	res, body := do(t, "GET", ts.URL+"/v1/products", "")
	if res.StatusCode != 200 {
		t.Fatalf("list: %d", res.StatusCode)
	}
	var list struct{ Items []store.Product }
	if err := json.Unmarshal([]byte(body), &list); err != nil || len(list.Items) != 4 {
		t.Fatalf("list body: %s (%v)", body, err)
	}

	if res, _ := do(t, "GET", ts.URL+"/v1/products/sku-001", ""); res.StatusCode != 200 {
		t.Fatalf("get: %d", res.StatusCode)
	}
	if res, _ := do(t, "GET", ts.URL+"/v1/products/nope", ""); res.StatusCode != 404 {
		t.Fatalf("get missing: %d", res.StatusCode)
	}
	if res, _ := do(t, "PUT", ts.URL+"/v1/products/sku-100", `{"name":"Mouse","price_cents":2999,"stock":5}`); res.StatusCode != 200 {
		t.Fatalf("put: %d", res.StatusCode)
	}
	if res, _ := do(t, "PUT", ts.URL+"/v1/products/sku-101", `{"name":"","price_cents":1}`); res.StatusCode != 422 {
		t.Fatalf("put invalid: %d", res.StatusCode)
	}
	if res, _ := do(t, "PUT", ts.URL+"/v1/products/sku-102", `{"bogus":true}`); res.StatusCode != 400 {
		t.Fatalf("put unknown field: %d", res.StatusCode)
	}
}

func TestProbes(t *testing.T) {
	s, ts := newTestServer(t, false)
	if res, _ := do(t, "GET", ts.URL+"/healthz", ""); res.StatusCode != 200 {
		t.Fatalf("healthz: %d", res.StatusCode)
	}
	if res, _ := do(t, "GET", ts.URL+"/readyz", ""); res.StatusCode != 503 {
		t.Fatalf("readyz before ready: %d", res.StatusCode)
	}
	s.SetReady(true)
	if res, _ := do(t, "GET", ts.URL+"/readyz", ""); res.StatusCode != 200 {
		t.Fatalf("readyz after ready: %d", res.StatusCode)
	}
}

func TestMetricsExposed(t *testing.T) {
	_, ts := newTestServer(t, false)
	do(t, "GET", ts.URL+"/v1/products/sku-001", "")
	do(t, "GET", ts.URL+"/v1/products/missing", "")
	_, body := do(t, "GET", ts.URL+"/metrics", "")
	for _, want := range []string{
		`http_requests_total{code="200",method="GET",route="/v1/products/{id}"} 1`,
		`http_requests_total{code="404",method="GET",route="/v1/products/{id}"} 1`,
		`http_request_duration_seconds_bucket{method="GET",route="/v1/products/{id}",le="0.3"} 2`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics missing %q", want)
		}
	}
}

func TestAdminChaos(t *testing.T) {
	_, ts := newTestServer(t, false)
	if res, _ := do(t, "PUT", ts.URL+"/admin/chaos", `{"error_rate":1}`); res.StatusCode != 404 && res.StatusCode != 405 {
		t.Fatalf("admin should be disabled, got %d", res.StatusCode)
	}

	_, ts = newTestServer(t, true)
	if res, _ := do(t, "PUT", ts.URL+"/admin/chaos", `{"error_rate":2}`); res.StatusCode != 400 {
		t.Fatalf("invalid chaos: %d", res.StatusCode)
	}
	if res, _ := do(t, "PUT", ts.URL+"/admin/chaos", `{"error_rate":1}`); res.StatusCode != 200 {
		t.Fatalf("set chaos: %d", res.StatusCode)
	}
	if res, _ := do(t, "GET", ts.URL+"/v1/products", ""); res.StatusCode != 503 {
		t.Fatalf("expected injected 503, got %d", res.StatusCode)
	}
	// Probes are never affected by chaos.
	if res, _ := do(t, "GET", ts.URL+"/healthz", ""); res.StatusCode != 200 {
		t.Fatalf("healthz under chaos: %d", res.StatusCode)
	}
}
