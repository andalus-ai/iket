package upstream

import (
	"strings"
	"sync"
)

const maxTrackedUpstreamHosts = 1024

// hostAdmission is a bounded, process-local bulkhead. It deliberately rejects
// excess work instead of queueing requests or retaining arbitrary host keys.
type hostAdmission struct {
	mu            sync.Mutex
	limit         int
	maxHosts      int
	active        int
	rejected      uint64
	hosts         map[string]int
}

func newHostAdmission(limit, maxHosts int) *hostAdmission {
	if limit <= 0 {
		limit = 100
	}
	if maxHosts <= 0 {
		maxHosts = maxTrackedUpstreamHosts
	}
	return &hostAdmission{
		limit:    limit,
		maxHosts: maxHosts,
		hosts:    make(map[string]int),
	}
}

// TryAcquire reserves one slot for a normalized configured upstream authority.
// Host keys are retained only up to maxHosts; an unseen host is rejected when
// that bound is reached, preventing unbounded map growth.
func (a *hostAdmission) TryAcquire(authority string) (func(), bool) {
	if a == nil {
		return func() {}, true
	}
	key := strings.ToLower(strings.TrimSpace(authority))
	if key == "" {
		return nil, false
	}

	a.mu.Lock()
	if _, exists := a.hosts[key]; !exists && len(a.hosts) >= a.maxHosts {
		a.rejected++
		a.mu.Unlock()
		return nil, false
	}
	if a.hosts[key] >= a.limit {
		a.rejected++
		a.mu.Unlock()
		return nil, false
	}
	a.hosts[key]++
	a.active++
	a.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			a.mu.Lock()
			if a.hosts[key] > 1 {
				a.hosts[key]--
			} else {
				delete(a.hosts, key)
			}
			a.active--
			a.mu.Unlock()
		})
	}, true
}

func (a *hostAdmission) SetLimit(limit int) {
	if a == nil || limit <= 0 {
		return
	}
	a.mu.Lock()
	a.limit = limit
	a.mu.Unlock()
}

// Snapshot intentionally omits hostnames. The counters are aggregate and safe
// for operational diagnostics without exposing upstream topology.
func (a *hostAdmission) Snapshot() map[string]int {
	if a == nil {
		return map[string]int{"limit": 0, "tracked_hosts": 0, "active": 0, "rejected": 0}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return map[string]int{
		"limit":         a.limit,
		"tracked_hosts": len(a.hosts),
		"active":        a.active,
		"rejected":      int(a.rejected),
	}
}
