package compiler

import (
	"fmt"
	"testing"

	"github.com/bhangun/iket/pkg/config"
	"github.com/bhangun/iket/pkg/core/backendpool"
)

func TestCompileBackendsPreservesStableIDsAndWeights(t *testing.T) {
	service := config.Service{Name: "catalog", Host: "http://fallback.internal"}
	route := config.RouterConfig{Backends: []config.Backend{
		{ID: "catalog-a", Host: "http://a.internal", Weight: 3},
		{ID: "catalog-b", Host: "http://b.internal", Weight: 1},
	}}
	got, err := compileBackends(service, route, "catalog:/items")
	if err != nil { t.Fatal(err) }
	if len(got) != 2 { t.Fatalf("got %d backends, want 2", len(got)) }
	if got[0].ID != "catalog-a" || got[0].Endpoint != "http://a.internal" || got[0].Weight != 3 {
		t.Fatalf("unexpected first backend: %#v", got[0])
	}
	if got[1].ID != "catalog-b" || got[1].Endpoint != "http://b.internal" || got[1].Weight != 1 {
		t.Fatalf("unexpected second backend: %#v", got[1])
	}
}

func TestCompileBackendsUsesLegacySingleBackendFallback(t *testing.T) {
	service := config.Service{Name: "catalog", Host: "http://catalog.internal"}
	route := config.RouterConfig{Backends: []config.Backend{{Weight: 0}}}
	got, err := compileBackends(service, route, "catalog:/items")
	if err != nil { t.Fatal(err) }
	if len(got) != 1 || got[0].ID != "catalog:/items:backend:0" || got[0].Endpoint != service.Host || got[0].Weight != 1 {
		t.Fatalf("unexpected compatibility backend: %#v", got)
	}
}

func TestCompileBackendsRejectsUnstableMultiBackendConfiguration(t *testing.T) {
	service := config.Service{Name: "catalog"}
	route := config.RouterConfig{Backends: []config.Backend{
		{Host: "http://a.internal"},
		{ID: "catalog-b", Host: "http://b.internal"},
	}}
	if _, err := compileBackends(service, route, "catalog:/items"); err == nil {
		t.Fatal("expected missing stable backend ID to be rejected")
	}
}

func TestCompileBackendsRejectsDuplicateIDsAndMissingEndpoints(t *testing.T) {
	tests := []struct {
		name string
		route config.RouterConfig
	}{
		{name: "duplicate IDs", route: config.RouterConfig{Backends: []config.Backend{
			{ID: "same", Host: "http://a.internal"}, {ID: "same", Host: "http://b.internal"},
		}}},
		{name: "missing endpoint", route: config.RouterConfig{Backends: []config.Backend{
			{ID: "backend-a"},
		}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := compileBackends(config.Service{}, tt.route, "route"); err == nil {
				t.Fatal("expected invalid backend configuration to be rejected")
			}
		})
	}
}

func TestCompileBackendsRejectsNegativeWeight(t *testing.T) {
	route := config.RouterConfig{Backends: []config.Backend{{
		ID: "catalog-a", Host: "http://a.internal", Weight: -1,
	}}}
	if _, err := compileBackends(config.Service{Host: "http://fallback.internal"}, route, "catalog:/items"); err == nil {
		t.Fatal("expected negative backend weight to be rejected")
	}
}

func TestRoutesEqualDetectsBackendConfigurationChanges(t *testing.T) {
	compiler := &Compiler{}
	base := &CompiledRoute{
		Path: "/items", Upstream: "http://catalog.internal",
		Backends: []backendpool.Backend{{ID: "catalog-a", Endpoint: "http://a.internal", Weight: 1}},
	}
	changed := &CompiledRoute{
		Path: "/items", Upstream: "http://catalog.internal",
		Backends: []backendpool.Backend{{ID: "catalog-a", Endpoint: "http://a.internal", Weight: 2}},
	}
	if compiler.routesEqual(base, changed) {
		t.Fatal("backend weight change must be detected during configuration reload")
	}
}

func TestCompileBackendsRejectsOversizedCandidateSet(t *testing.T) {
	backends := make([]config.Backend, backendpool.MaxBackendCandidates+1)
	for i := range backends {
		backends[i] = config.Backend{
			ID: fmt.Sprintf("backend-%d", i),
			Host: fmt.Sprintf("http://backend-%d.internal", i),
		}
	}
	route := config.RouterConfig{Backends: backends}
	if _, err := compileBackends(config.Service{Host: "http://fallback.internal"}, route, "catalog:/items"); err == nil {
		t.Fatalf("expected more than %d backend candidates to be rejected", backendpool.MaxBackendCandidates)
	}
}
