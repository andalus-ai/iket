package runtime

import (
	"time"

	"github.com/bhangun/iket/pkg/core/telemetry"
)

// RateLimitTelemetry returns deterministic aggregates from the runtime's
// retained rate-limit event history. The history is bounded; this is not a
// durable or lifetime counter API.
func (g *Gateway) RateLimitTelemetry(since time.Time) telemetry.RateLimitSummary {
	snapshot := g.TelemetrySnapshot(since)
	return telemetry.AggregateRateLimits(snapshot.Events, since)
}

// PolicyTelemetry returns deterministic aggregates from the runtime's
// retained policy event history. The history is bounded; this is not a
// durable or lifetime counter API.
func (g *Gateway) PolicyTelemetry(since time.Time) telemetry.PolicySummary {
	snapshot := g.TelemetrySnapshot(since)
	return telemetry.AggregatePolicies(snapshot.Events, since)
}
