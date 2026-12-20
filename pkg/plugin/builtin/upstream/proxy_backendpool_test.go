package upstream

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bhangun/iket/pkg/core/backendpool"
	"github.com/bhangun/iket/pkg/core/engine"
	"github.com/bhangun/iket/pkg/logging"
)

func newBackendPoolTestPlugin(t *testing.T) *UpstreamProxyPlugin {
	t.Helper()
	plugin := newRetryTestPlugin(t, 0)
	plugin.healthPolicy = backendpool.HealthPolicy{
		FailureThreshold: 1,
		Cooldown: time.Minute,
		HalfOpenMaxRequests: 1,
		RecoverySuccessThreshold: 1,
	}
	return plugin
}

func TestProxyBackendCandidatesFailOverFromFailedBackend(t *testing.T) {
	var firstCalls, secondCalls atomic.Int32
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		firstCalls.Add(1)
		http.Error(w, "first backend failed", http.StatusServiceUnavailable)
	}))
	defer first.Close()
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		secondCalls.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("served by second"))
	}))
	defer second.Close()

	plugin := newBackendPoolTestPlugin(t)
	ctx := engine.NewExecutionContext(context.Background(), "backend-failover", "", "route")
	writer := httptest.NewRecorder()
	backends := []backendpool.Backend{
		{ID: "backend-a", Endpoint: first.URL, Weight: 1},
		{ID: "backend-b", Endpoint: second.URL, Weight: 1},
	}

	selected, err := plugin.proxyBackendCandidates(ctx, writer, httptest.NewRequest(http.MethodGet, "/items", nil), backends)
	if err != nil { t.Fatalf("proxyBackendCandidates: %v", err) }
	if selected != second.URL { t.Fatalf("selected endpoint = %q, want second backend %q", selected, second.URL) }
	if writer.Code != http.StatusOK || writer.Body.String() != "served by second" {
		t.Fatalf("client response = %d %q, want second backend response", writer.Code, writer.Body.String())
	}
	if firstCalls.Load() != 1 || secondCalls.Load() != 1 {
		t.Fatalf("backend attempts = first:%d second:%d, want 1 each", firstCalls.Load(), secondCalls.Load())
	}
	if got, _ := ctx.GetState("upstream_backend_id"); got != "backend-b" {
		t.Fatalf("selected backend state = %v, want backend-b", got)
	}
	state, err := plugin.backendHealth.Snapshot("backend-a")
	if err != nil { t.Fatal(err) }
	if state.Circuit != "open" { t.Fatalf("failed backend circuit = %q, want open", state.Circuit) }
}

func TestProxyBackendCandidatesSkipOpenCircuit(t *testing.T) {
	var openCalls, healthyCalls atomic.Int32
	openBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		openCalls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer openBackend.Close()
	healthyBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		healthyCalls.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer healthyBackend.Close()

	plugin := newBackendPoolTestPlugin(t)
	if _, err := plugin.backendHealth.RecordFailure("backend-open", plugin.healthPolicy); err != nil { t.Fatal(err) }
	ctx := engine.NewExecutionContext(context.Background(), "backend-open", "", "route")
	writer := httptest.NewRecorder()
	backends := []backendpool.Backend{
		{ID: "backend-open", Endpoint: openBackend.URL, Weight: 100},
		{ID: "backend-healthy", Endpoint: healthyBackend.URL, Weight: 1},
	}

	if _, err := plugin.proxyBackendCandidates(ctx, writer, httptest.NewRequest(http.MethodGet, "/items", nil), backends); err != nil {
		t.Fatalf("proxyBackendCandidates: %v", err)
	}
	if openCalls.Load() != 0 || healthyCalls.Load() != 1 {
		t.Fatalf("calls open:%d healthy:%d, want 0 and 1", openCalls.Load(), healthyCalls.Load())
	}
	if writer.Code != http.StatusOK { t.Fatalf("status = %d, want 200", writer.Code) }
}

func TestProxyBackendCandidatesReturn503WhenAllCircuitsOpen(t *testing.T) {
	plugin := newBackendPoolTestPlugin(t)
	for _, id := range []string{"backend-a", "backend-b"} {
		if _, err := plugin.backendHealth.RecordFailure(id, plugin.healthPolicy); err != nil { t.Fatal(err) }
	}
	ctx := engine.NewExecutionContext(context.Background(), "backend-none-healthy", "", "route")
	writer := httptest.NewRecorder()
	backends := []backendpool.Backend{
		{ID: "backend-a", Endpoint: "http://127.0.0.1:1", Weight: 1},
		{ID: "backend-b", Endpoint: "http://127.0.0.1:2", Weight: 1},
	}

	selected, err := plugin.proxyBackendCandidates(ctx, writer, httptest.NewRequest(http.MethodGet, "/items", nil), backends)
	if err != nil { t.Fatalf("proxyBackendCandidates: %v", err) }
	if selected != "" { t.Fatalf("selected endpoint = %q, want none", selected) }
	if writer.Code != http.StatusServiceUnavailable { t.Fatalf("status = %d, want 503", writer.Code) }
	if writer.Header().Get("Retry-After") != "1" { t.Fatalf("Retry-After = %q, want 1", writer.Header().Get("Retry-After")) }
	if got, _ := ctx.GetState("upstream_health_unavailable"); got != true { t.Fatalf("health unavailable state = %v, want true", got) }
}

func TestProxyBackendCandidatesPreserveSingleCandidateRouting(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	defer upstream.Close()
	plugin := newBackendPoolTestPlugin(t)
	ctx := engine.NewExecutionContext(context.Background(), "backend-single", "", "route")
	writer := httptest.NewRecorder()

	selected, err := plugin.proxyBackendCandidates(ctx, writer, httptest.NewRequest(http.MethodGet, "/items", nil), []backendpool.Backend{
		{ID: "only-backend", Endpoint: upstream.URL, Weight: 1},
	})
	if err != nil { t.Fatalf("proxyBackendCandidates: %v", err) }
	if selected != upstream.URL || writer.Code != http.StatusCreated {
		t.Fatalf("selected=%q status=%d, want %q and 201", selected, writer.Code, upstream.URL)
	}
}

func TestUpstreamBackendsFromContextCopiesCandidates(t *testing.T) {
	ctx := engine.NewExecutionContext(context.Background(), "backend-copy", "", "route")
	configured := []backendpool.Backend{{ID: "backend-a", Endpoint: "http://a.internal", Weight: 1}}
	ctx.SetState("upstream_backends", configured)
	got, ok := upstreamBackendsFromContext(ctx)
	if !ok || len(got) != 1 { t.Fatalf("candidates = %#v, present=%v", got, ok) }
	got[0].Endpoint = "http://mutated.internal"
	if configured[0].Endpoint != "http://a.internal" { t.Fatal("context candidates were not defensively copied") }
}

var _ = logging.NewLogger
