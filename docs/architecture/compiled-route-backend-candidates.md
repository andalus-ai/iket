# Compiled route backend candidates

Route configuration may provide a backend list when an individual route needs
more than the service-wide upstream host.

```yaml
services:
  - name: catalog
    routes:
      - name: list-items
        path: /items
        methods: [GET]
        backend:
          - id: catalog-primary
            host: http://catalog-a.internal
            weight: 3
            failureThreshold: 5
            cooldown: 30s
            halfOpenMaxRequests: 2
            recoverySuccessThreshold: 3
          - id: catalog-secondary
            host: http://catalog-b.internal
            weight: 1
```

## Identity and validation

- Each backend in a multi-backend route must have a unique, explicit `id`.
- Each backend must provide its own `host` endpoint.
- IDs are logical identities. Do not derive them from hostnames or URLs; endpoint
  rotation must not reset backend health or selection state. IDs are unique
  across distinct backend endpoints in the compiled gateway; reusing an ID for
  the same endpoint across routes intentionally shares health and scheduling state.
- A zero or omitted weight defaults to 1. Negative weights are rejected.
- A route is limited to 128 backend candidates to bound selection, health-permit
  acquisition, and failover work on the request path.
- A service-wide `host` remains required by the current runtime as the
  compatibility upstream; routes without candidates continue to use it.
- A single configured backend may omit its ID and host to use a deterministic
  route-scoped ID and the service host for compatibility.

## Runtime boundary

The compiler retains candidates as runtime-neutral
`backendpool.Backend` descriptors on `CompiledRoute`. HTTP middleware publishes
a defensive copy in the execution state key `upstream_backends`. This keeps
upstream plugins independent of compiler and configuration package types.

## Active proxy behavior

The active upstream proxy consumes `upstream_backends` when present:

- Smooth weighted round-robin selects among candidates whose health permits can
  be acquired. Open circuits and exhausted half-open permits are excluded.
- A final 5xx response or transport failure marks that backend as failed and
  allows the proxy to try another eligible candidate only for idempotent HTTP
  methods with a replayable body (or no body). POST/PATCH and one-shot request
  bodies are never replayed across backends. Each candidate response is
  buffered up to 64 KiB before it is exposed, so small intermediate failures
  are not sent to the client. Larger or flushed responses are committed and
  disable failover to avoid retaining unbounded response bodies.
- If every candidate is circuit-open, the gateway returns `503 Service
  Unavailable` with `Retry-After: 1`. If all candidates were attempted and
  failed, the final backend response is returned.
- HTTP upgrades select one healthy backend without response-buffered failover,
  preserving the existing hijack/upgrade path.
- Routes without `upstream_backends` retain the existing single
  `upstream_url` behavior.

The proxy health policy is process-local and configurable through upstream
plugin settings:

| Setting | Default | Meaning |
|---|---:|---|
| `backend_health_failure_threshold` | `3` | Consecutive failures before opening a circuit |
| `backend_health_cooldown` | `15s` | Time before a circuit can enter half-open |
| `backend_health_half_open_max_requests` | `1` | Concurrent half-open requests |
| `backend_health_recovery_success_threshold` | `2` | Consecutive half-open successes to close |

These settings are defaults for the plugin's backend registry. A route backend may
override individual circuit fields with `failureThreshold`, `cooldown`,
`halfOpenMaxRequests`, and `recoverySuccessThreshold`. Omitted or zero numeric
values and an omitted cooldown inherit the plugin default; a configured cooldown
must be a positive Go duration (for example, `30s` or `1m`). Negative numeric
values and invalid/non-positive cooldowns are rejected during compilation.

Per-backend overrides affect request-driven circuit admission and outcomes only.
Health state is not persisted across process restarts. Active health-check probes
and outlier latency detection are not part of this integration; the existing
`healthCheckPath`, `healthInterval`, `healthTimeout`, and outlier settings
remain configuration-only until a separate bounded probe lifecycle is implemented.
