package compiler

import (
	"fmt"
	"strings"

	"github.com/bhangun/iket/pkg/config"
	"github.com/bhangun/iket/pkg/core/backendpool"
	"github.com/bhangun/iket/pkg/core/provider"
)

// compileBackends converts route configuration into immutable runtime-neutral
// descriptors. Multi-backend routes require explicit IDs and endpoints so
// health state and selection state never depend on endpoint strings or order.
func compileBackends(service provider.Service, route config.RouterConfig, routeID string) ([]backendpool.Backend, error) {
	if len(route.Backends) == 0 {
		return nil, nil
	}
	if len(route.Backends) > backendpool.MaxBackendCandidates {
		return nil, fmt.Errorf("route %q has %d backends; maximum is %d", routeID, len(route.Backends), backendpool.MaxBackendCandidates)
	}

	compiled := make([]backendpool.Backend, 0, len(route.Backends))
	seen := make(map[string]struct{}, len(route.Backends))
	for i, configured := range route.Backends {
		id := strings.TrimSpace(configured.ID)
		endpoint := strings.TrimSpace(configured.Host)
		if endpoint == "" && len(route.Backends) == 1 {
			endpoint = strings.TrimSpace(service.Host)
		}
		if id == "" && len(route.Backends) == 1 {
			id = fmt.Sprintf("%s:backend:%d", routeID, i)
		}
		if id == "" {
			return nil, fmt.Errorf("route %q backend %d requires an explicit stable ID", routeID, i)
		}
		if endpoint == "" {
			return nil, fmt.Errorf("route %q backend %q requires a host endpoint", routeID, id)
		}
		if _, exists := seen[id]; exists {
			return nil, fmt.Errorf("route %q has duplicate backend ID %q", routeID, id)
		}
		seen[id] = struct{}{}
		weight := configured.Weight
		if weight < 0 {
			return nil, fmt.Errorf("route %q backend %q weight must not be negative", routeID, id)
		}
		if weight == 0 {
			weight = 1
		}
		compiled = append(compiled, backendpool.Backend{
			ID: id, Endpoint: endpoint, Weight: weight,
		})
	}
	return compiled, nil
}
