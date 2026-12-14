# Runtime upstream admission control

Iket applies a process-local admission limit to matched proxy routes before executing the request pipeline.

## Configuration

Set `server.maxInFlightRequests` to bound the number of concurrently executing proxy requests in one gateway process:

```yaml
server:
  port: 8080
  maxInFlightRequests: 1000
```

If omitted or set to zero, Iket uses 1000. Valid explicit values are 1–100000; negative and larger values fail configuration validation.

## Overload behavior

Admission is non-blocking. When the process reaches its limit, new proxy requests receive HTTP 503 with `Retry-After: 1`. Iket deliberately does not queue requests in memory: an unbounded waiter queue would retain request bodies, goroutines, and connection state while the gateway is already saturated.

Health, readiness, metrics, and management routes are registered outside the proxy fallback handler and remain available during proxy saturation.

The budget covers the matched proxy route's full execution pipeline, not just the upstream socket. It is independent of `max_conns_per_host`, which limits connections in each upstream proxy transport.

## Graceful shutdown

Shutdown first closes the admission gate. Existing requests retain their leases and may complete. The HTTP server then stops accepting new connections and waits for active handlers. Iket also waits for admission leases because Go's server shutdown does not account for hijacked connections. The graceful wait is bounded to 30 seconds when the caller does not supply a deadline; after that, ordinary server connections are force-closed and shutdown reports a drain timeout. Hijacked streams must still cooperate with request cancellation or their own protocol-level close behavior.

Each Gateway runtime instance enforces its own limit (normally one instance per process). Multiple Gateway instances in one process do not share this budget, and replicas do not share a distributed cluster-wide quota. Operators should size the per-replica value together with replica count, upstream connection limits, CPU, memory, and file-descriptor capacity.
