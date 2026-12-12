# Upstream Proxy Retry Contract

Iket retries are a resilience mechanism, not a general-purpose request replay facility. They must not duplicate non-idempotent operations or allow a retry policy to consume unbounded memory, time, or upstream capacity.

## Retry eligibility

Automatic retries are limited to HTTP methods with idempotent semantics:

- GET
- HEAD
- OPTIONS
- TRACE
- PUT
- DELETE

POST, PATCH, CONNECT, and unknown methods are not retried automatically. A replayable request body is not sufficient evidence that repeating the operation is safe. If a future API supports application-defined idempotency keys, that must be an explicit, separately reviewed contract.

The request body must also be replayable. When a body exists but the request has no `GetBody` function, Iket makes only one attempt.

## Bounds

- Configured retries are capped at five (six total attempts including the first request).
- Negative retry counts fail the request rather than producing a zero-attempt loop.
- Retry backoff is exponential, starts at 100 ms, and is bounded by the retry-count cap.
- Each attempt buffers at most 1 MiB of response data while deciding whether to retry.
- If a response exceeds the buffer limit, Iket commits the buffered prefix and streams the remainder. That response is not retried.
- An explicit response flush commits the response and disables retries for that attempt.

The response buffer is per in-flight request. The 1 MiB limit is not a global memory budget; operators should still size concurrency limits and process memory for expected traffic.

## Cancellation and errors

The original request context is propagated to every attempt and to the backoff wait. A canceled request stops before another attempt. Upstream transport failures are converted to a gateway error response by the reverse proxy; the final transport error remains available to the caller's error path.

Retry decisions are made before committing a buffered response. Once a response has been committed or streamed, no further attempt is allowed.

## Security and observability

- Do not retry non-idempotent methods solely because their bodies can be replayed.
- Do not log request bodies, authorization headers, credentials, or idempotency material.
- Keep retry telemetry low-cardinality; never add full upstream URLs or raw transport errors as dimensions.
- Retry policy must not perform database, control-plane, or other network lookups on the proxy hot path.

## Validation

Focused tests should cover retryable status recovery, exhausted retries, one-shot body handling, replayable POST rejection, response-buffer overflow, method classification, and retry-count bounds. Run:

```bash
go test ./pkg/plugin/builtin/upstream
go test ./...
```
