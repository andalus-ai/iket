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
          - id: catalog-secondary
            host: http://catalog-b.internal
            weight: 1
```

## Identity and validation

- Each backend in a multi-backend route must have a unique, explicit `id`.
- Each backend must provide its own `host` endpoint.
- IDs are logical identities. Do not derive them from hostnames or URLs; endpoint
  rotation must not reset backend health or selection state.
- A zero or omitted weight defaults to 1. Negative weights are rejected.
- A service-wide `host` remains required by the current runtime as the compatibility upstream; routes without candidates continue to use it.
- A single configured backend may omit its ID and host to use a deterministic
  route-scoped ID and the service host for compatibility.

## Runtime boundary

The compiler retains candidates as runtime-neutral
`backendpool.Backend` descriptors on `CompiledRoute`. HTTP middleware publishes
a defensive copy in the execution state key `upstream_backends`. This keeps
upstream plugins independent of compiler and configuration package types.

This handoff is groundwork only: the active upstream proxy continues to use its
existing single `upstream_url` until selector and health-permit integration is
implemented and covered by proxy-level tests. Configuring a backend list does
not yet enable multi-backend request routing.
