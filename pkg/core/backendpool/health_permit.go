package backendpool

import (
	"sync"
	"time"
)

// HealthPermit ties one request outcome to the exact circuit generation that
// admitted it. Complete each permit exactly once with Success, Failure, or Release.
type HealthPermit struct {
	registry   *HealthRegistry
	backendID  string
	generation uint64
	halfOpen   bool
	once       sync.Once
	state      HealthState
	err        error
}

// AcquirePermit admits a request and returns an outcome token. A nil permit
// means the circuit is open or its half-open concurrency limit is exhausted.
func (r *HealthRegistry) AcquirePermit(backendID string, policy HealthPolicy) (*HealthPermit, HealthState, error) {
	id, normalized, err := normalizeHealthInput(backendID, policy)
	if err != nil {
		return nil, HealthState{}, err
	}
	now := r.clock.Now()
	r.mu.Lock()
	defer r.mu.Unlock()

	entry := r.states[id]
	circuit := circuitFor(entry, now)
	if circuit == "open" {
		return nil, snapshotHealth(id, entry, now), nil
	}
	halfOpen := circuit == "half_open"
	if halfOpen {
		if entry.inFlight >= normalized.HalfOpenMaxRequests {
			return nil, snapshotHealth(id, entry, now), nil
		}
		entry.inFlight++
		r.states[id] = entry
	}
	permit := &HealthPermit{
		registry: r,
		backendID: id,
		generation: entry.generation,
		halfOpen: halfOpen,
	}
	return permit, snapshotHealth(id, entry, now), nil
}

// Success records a successful outcome. A stale result from an older circuit
// generation is ignored and cannot close a circuit opened by a newer failure.
func (p *HealthPermit) Success(policy HealthPolicy) (HealthState, error) {
	return p.finish(policy, permitSuccess)
}

// Failure records a failed outcome. A half-open failure immediately reopens
// the circuit; closed circuits open after FailureThreshold failures.
func (p *HealthPermit) Failure(policy HealthPolicy) (HealthState, error) {
	return p.finish(policy, permitFailure)
}

// Release returns a half-open slot without counting success or failure. Use it
// when the request is cancelled before an upstream outcome can be established.
func (p *HealthPermit) Release() (HealthState, error) {
	return p.finish(HealthPolicy{}, permitRelease)
}

type permitOutcome uint8

const (
	permitSuccess permitOutcome = iota
	permitFailure
	permitRelease
)

func (p *HealthPermit) finish(policy HealthPolicy, outcome permitOutcome) (HealthState, error) {
	if p == nil || p.registry == nil {
		return HealthState{}, ErrInvalidHealthPolicy
	}
	p.once.Do(func() {
		r := p.registry
		now := r.clock.Now()
		r.mu.Lock()
		defer r.mu.Unlock()

		entry := r.states[p.backendID]
		if entry.generation != p.generation {
			p.state = snapshotHealth(p.backendID, entry, now)
			return
		}
		if circuitFor(entry, now) == "open" || (p.halfOpen && circuitFor(entry, now) != "half_open") {
			p.state = snapshotHealth(p.backendID, entry, now)
			return
		}
		normalized := policy
		if outcome != permitRelease {
			var err error
			_, normalized, err = normalizeHealthInput(p.backendID, policy)
			if err != nil {
				p.err = err
				return
			}
		}
		if p.halfOpen && entry.inFlight > 0 {
			entry.inFlight--
		}
		switch outcome {
		case permitSuccess:
			entry.failures = 0
			if p.halfOpen {
				entry.successes++
				if entry.successes >= normalized.RecoverySuccessThreshold {
					generation := entry.generation
					entry = healthEntry{generation: generation}
				}
			} else {
				entry.successes = 0
			}
		case permitFailure:
			entry.failures++
			entry.successes = 0
			if p.halfOpen || entry.failures >= normalized.FailureThreshold {
				entry.openUntil = now.Add(normalized.Cooldown)
				entry.generation++
				entry.inFlight = 0
			}
		case permitRelease:
			// The half-open slot was released above; no health signal is recorded.
		}
		r.states[p.backendID] = entry
		p.state = snapshotHealth(p.backendID, entry, now)
	})
	return p.state, p.err
}
