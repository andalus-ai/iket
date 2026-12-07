# Runtime telemetry contract

The phase-based runtime owns operational telemetry. Management APIs and runtime
phases consume the shared `pkg/core/telemetry` package; they must not depend on
the legacy `pkg/core/gateway` implementation.

## Recorder guarantees

- Concurrent `Record` and `Snapshot` calls are safe.
- Event history is bounded. The oldest event is overwritten when capacity is
  reached, while lifetime totals and per-kind counters continue increasing.
- Snapshots are copies, ordered oldest-to-newest, and safe for callers to mutate.
- A time-filtered snapshot filters retained events only; aggregate counters
  remain lifetime counters.
- Non-positive capacity selects a default capacity of 10,000 events.

## Event dimensions and data handling

Events currently support request, rate-limit, policy, shadow, and backend kinds.
The common event shape uses stable service/route identifiers and bounded
operational values. Producers must not record credentials, authorization
headers, raw client identifiers, raw rate-limit bucket keys, request bodies,
or arbitrary untrusted values. If a future use case needs richer dimensions,
add an explicitly reviewed, low-cardinality field rather than an open-ended
attributes map.

## Integration sequence

1. Runtime phases emit typed events to the runtime-owned recorder.
2. Management API handlers query recorder snapshots and derive API response
   models without importing legacy gateway state.
3. Alerting and notification policies consume the same event stream/snapshot
   contract, with their state and delivery lifecycle kept outside the recorder.
4. Legacy gateway telemetry is retired only after equivalent runtime behavior
   and API compatibility tests are in place.

This package is the foundation only. It does not claim that the runtime traffic
pipeline or management telemetry endpoints are integrated yet.
