package upstream

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bhangun/iket/pkg/core/backendpool"
)

func testHealthCheckBackend() backendpool.Backend {
	return backendpool.Backend{
		ID: "catalog-primary",
		Endpoint: "http://catalog.internal",
		HealthCheck: &backendpool.HealthCheckConfig{
			Path: "/readyz", Interval: time.Minute, Timeout: time.Second,
		},
	}
}

func TestActiveHealthCheckerRequiresSuccessfulInitialProbe(t *testing.T) {
	completed := make(chan struct{}, 1)
	checker := newActiveHealthChecker(func(context.Context, backendpool.Backend) error {
		completed <- struct{}{}
		return nil
	})
	if err := checker.Register(testHealthCheckBackend()); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if checker.Healthy("catalog-primary") {
		t.Fatal("backend must remain ineligible before its first successful probe")
	}
	select {
	case <-completed:
	case <-time.After(2 * time.Second):
		t.Fatal("initial probe did not execute")
	}
	deadline := time.Now().Add(time.Second)
	for !checker.Healthy("catalog-primary") && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !checker.Healthy("catalog-primary") {
		t.Fatal("successful initial probe did not make backend eligible")
	}
	checker.Close()
}

func TestActiveHealthCheckerMarksProbeFailureUnhealthy(t *testing.T) {
	completed := make(chan struct{}, 1)
	checker := newActiveHealthChecker(func(context.Context, backendpool.Backend) error {
		completed <- struct{}{}
		return errors.New("probe failed")
	})
	if err := checker.Register(testHealthCheckBackend()); err != nil {
		t.Fatalf("Register: %v", err)
	}
	select {
	case <-completed:
	case <-time.After(2 * time.Second):
		t.Fatal("probe did not execute")
	}
	deadline := time.Now().Add(time.Second)
	for {
		snapshots := checker.Snapshot()
		if len(snapshots) == 1 && snapshots[0].Known && !snapshots[0].Healthy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("failed probe did not mark backend unhealthy: %#v", snapshots)
		}
		time.Sleep(time.Millisecond)
	}
	checker.Close()
}

func TestActiveHealthCheckerBoundsConcurrentProbes(t *testing.T) {
	var active atomic.Int32
	var maximum atomic.Int32
	started := make(chan struct{}, maxConcurrentBackendHealthChecks+1)
	release := make(chan struct{})
	checker := newActiveHealthChecker(func(ctx context.Context, _ backendpool.Backend) error {
		current := active.Add(1)
		for {
			observed := maximum.Load()
			if current <= observed || maximum.CompareAndSwap(observed, current) { break }
		}
		started <- struct{}{}
		select {
		case <-release:
		case <-ctx.Done():
		}
		active.Add(-1)
		return nil
	})
	for i := 0; i < maxConcurrentBackendHealthChecks+1; i++ {
		backend := testHealthCheckBackend()
		backend.ID = fmt.Sprintf("backend-%d", i)
		if err := checker.Register(backend); err != nil {
			t.Fatalf("Register: %v", err)
		}
	}
	for i := 0; i < maxConcurrentBackendHealthChecks; i++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("bounded probe workers did not start")
		}
	}
	if got := maximum.Load(); got > maxConcurrentBackendHealthChecks {
		t.Fatalf("active probe count %d exceeds limit %d", got, maxConcurrentBackendHealthChecks)
	}
	close(release)
	checker.Close()
}

func TestActiveHealthCheckerCloseCancelsInFlightProbe(t *testing.T) {
	started := make(chan struct{})
	cancelled := make(chan struct{})
	checker := newActiveHealthChecker(func(ctx context.Context, _ backendpool.Backend) error {
		close(started)
		<-ctx.Done()
		close(cancelled)
		return ctx.Err()
	})
	if err := checker.Register(testHealthCheckBackend()); err != nil {
		t.Fatalf("Register: %v", err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("probe did not start")
	}
	done := make(chan struct{})
	go func() { checker.Close(); close(done) }()
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("Close did not cancel in-flight probe")
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Close did not wait for workers to exit")
	}
}


func TestProbeBackendUsesConfiguredPathAndRequiresSuccessStatus(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/readyz" {
			t.Errorf("unexpected health check path %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	plugin := newRetryTestPlugin(t, 0)
	backend := testHealthCheckBackend()
	backend.Endpoint = server.URL
	if err := plugin.probeBackend(context.Background(), backend); err != nil {
		t.Fatalf("probeBackend: %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("expected one health check request, got %d", calls.Load())
	}

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer failing.Close()
	backend.Endpoint = failing.URL
	if err := plugin.probeBackend(context.Background(), backend); err == nil {
		t.Fatal("expected non-2xx health check response to fail")
	}
}

func TestProbeBackendDoesNotFollowRedirects(t *testing.T) {
	var destinationCalls atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		destinationCalls.Add(1)
	}))
	defer destination.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", destination.URL)
		w.WriteHeader(http.StatusFound)
	}))
	defer redirect.Close()

	plugin := newRetryTestPlugin(t, 0)
	backend := testHealthCheckBackend()
	backend.Endpoint = redirect.URL
	if err := plugin.probeBackend(context.Background(), backend); err == nil {
		t.Fatal("expected redirect response to fail health check")
	}
	if destinationCalls.Load() != 0 {
		t.Fatalf("health check followed redirect to another origin: %d requests", destinationCalls.Load())
	}
}
