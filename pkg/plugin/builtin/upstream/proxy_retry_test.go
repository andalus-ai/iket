package upstream

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/bhangun/iket/pkg/core/engine"
	"github.com/bhangun/iket/pkg/logging"
)

func newRetryTestPlugin(t *testing.T, retries int) *UpstreamProxyPlugin {
	t.Helper()
	plugin := NewUpstreamProxyPlugin(logging.NewLogger(false))
	if err := plugin.Initialize(map[string]interface{}{
		"enabled": true,
		"max_retries": float64(retries),
	}); err != nil {
		t.Fatalf("initialize proxy: %v", err)
	}
	t.Cleanup(func() { _ = plugin.Close() })
	return plugin
}

func TestProxyRetriesBeforeCommittingRetryableResponse(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, "temporary failure")
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "recovered")
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	plugin := newRetryTestPlugin(t, 1)
	exec := engine.NewExecutionContext(context.Background(), "retry-1", "", "route-retry")
	request := httptest.NewRequest(http.MethodGet, "/resource", nil)
	response := httptest.NewRecorder()

	if err := plugin.proxyRequest(exec, response, request, target); err != nil {
		t.Fatalf("proxy request: %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected two upstream attempts, got %d", calls.Load())
	}
	if response.Code != http.StatusOK || response.Body.String() != "recovered" {
		t.Fatalf("client received intermediate retry response: status=%d body=%q", response.Code, response.Body.String())
	}
}

func TestProxyDoesNotReplayOneShotRequestBody(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, "unavailable")
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	plugin := newRetryTestPlugin(t, 3)
	exec := engine.NewExecutionContext(context.Background(), "retry-2", "", "route-retry")
	request := httptest.NewRequest(http.MethodPost, "/resource", strings.NewReader("payload"))
	response := httptest.NewRecorder()

	if err := plugin.proxyRequest(exec, response, request, target); err != nil {
		t.Fatalf("proxy request: %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("one-shot request body was replayed: attempts=%d", calls.Load())
	}
	if response.Code != http.StatusServiceUnavailable || response.Body.String() != "unavailable" {
		t.Fatalf("unexpected final response: status=%d body=%q", response.Code, response.Body.String())
	}
}

func TestProxyReturnsFinalRetryableResponseAfterExhaustion(t *testing.T) {
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, "upstream unavailable")
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	plugin := newRetryTestPlugin(t, 1)
	exec := engine.NewExecutionContext(context.Background(), "retry-3", "", "route-retry")
	response := httptest.NewRecorder()

	if err := plugin.proxyRequest(exec, response, httptest.NewRequest(http.MethodGet, "/resource", nil), target); err != nil {
		t.Fatalf("proxy request: %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected retry exhaustion after two attempts, got %d", calls.Load())
	}
	if response.Code != http.StatusBadGateway || response.Body.String() != "upstream unavailable" {
		t.Fatalf("unexpected final response: status=%d body=%q", response.Code, response.Body.String())
	}
}
