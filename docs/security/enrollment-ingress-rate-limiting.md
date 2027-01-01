# Enrollment ingress rate limiting

Iket's `POST /api/v1/enroll` endpoint is a bootstrap surface. Possession of
a valid, single-use enrollment token is the credential; the listener is
separate from management authentication. Use both Iket's shared limiter and
an ingress-level control for defense in depth.

## Native shared limiter

Iket can enforce a shared token bucket backed by PostgreSQL. Enable it under
`security`:

```yaml
security:
  enrollmentRateLimit:
    enabled: true
    requestsPerSecond: 0.1
    burst: 5
storage:
  mode: postgres
  postgres_url: "${IKET_POSTGRES_URL}"
```

The example allows an initial burst of five requests per client address and
refills at 0.1 requests per second (one token every ten seconds). If omitted,
the rate and burst default to 0.1 and 5 respectively. Configured rates must
allow at least one request per hour and cannot exceed 1,000 requests per
second; burst is bounded from 1 through 1,000. The limiter applies to
every `POST /api/v1/enroll` request, including malformed payloads and invalid
tokens; CORS preflight and other methods are not charged.

**PostgreSQL is required.** Startup creates the limiter table and index and
fails if the shared store cannot be initialized. At request time, a PostgreSQL
error returns HTTP 503 and enrollment is not attempted. A denied request
returns HTTP 429 so clients should apply bounded exponential backoff. There is no in-memory fallback and no
fail-open path.

All replicas must use the same PostgreSQL database, the same exact
PostgreSQL connection string, and identical rate/burst settings so client
buckets resolve and refill consistently. Rate/burst settings are startup-only;
coordinate changes and restart every replica so no instance continues enforcing
an old policy. The database role needs permission to create the limiter
table/index on first startup and to read, insert, update, and delete limiter
rows afterward. The table stores HMACs of client addresses rather than raw IP
addresses. The HMAC key is derived from the configured PostgreSQL DSN; rotating
or changing that DSN resets the effective client buckets and should be treated
as a limiter state reset. Stale buckets are cleaned up periodically.

The client address is resolved using the direct socket peer by default.
Forwarded addresses are considered only when the direct peer is included in
`security.trustedProxyCIDRs`; configure only exact, controlled proxy CIDRs.
The proxy must overwrite, not append untrusted client-provided forwarding
metadata at the trust boundary.

## Ingress controls

The native limiter protects Iket after traffic reaches the enrollment
listener. A reverse proxy, API gateway, WAF, or load balancer should still
apply connection limits, request-body limits, request timeouts, and a shared
edge rate limit to reduce connection and TLS-handshake resource exhaustion.
Keep the Iket enrollment port private and expose only `POST /api/v1/enroll`
through the enrollment virtual host.

The gateway's route rate limiter remains process-local and applies to
configured proxy routes; it is not automatically applied to
`RegisterEnrollmentRoutes`. The native PostgreSQL limiter described above is
a separate control and is the fleet-wide application-level enforcement.

## Nginx example

This example terminates public TLS at Nginx and re-encrypts traffic to Iket's
private TLS enrollment listener. Replace certificate paths and the internal
hostname for the deployment. The rate zone shown here is local to an Nginx
instance; use a shared-capable ingress rate-limit service or account for
per-instance limits when operating multiple Nginx replicas.

Place the shared zones in the Nginx `http` context:

```nginx
http {
    limit_req_zone  $binary_remote_addr zone=iket_enroll_rate:10m rate=5r/m;
    limit_conn_zone $binary_remote_addr zone=iket_enroll_conn:10m;

    server {
        listen 443 ssl;
        server_name enroll.example.com;

        ssl_certificate     /etc/nginx/tls/enroll.example.com.crt;
        ssl_certificate_key /etc/nginx/tls/enroll.example.com.key;

        location = /api/v1/enroll {
            limit_req  zone=iket_enroll_rate burst=5 nodelay;
            limit_conn iket_enroll_conn 5;
            limit_req_status 429;

            client_max_body_size 64k;
            client_body_timeout 10s;
            proxy_connect_timeout 3s;
            proxy_send_timeout 10s;
            proxy_read_timeout 10s;
            proxy_request_buffering on;

            proxy_pass https://iket-enrollment.internal:9444;
            proxy_ssl_server_name on;
            proxy_ssl_name iket-enrollment.internal;
            proxy_ssl_trusted_certificate /etc/nginx/tls/iket-internal-ca.pem;
            proxy_ssl_verify on;
            proxy_ssl_verify_depth 2;

            proxy_set_header Host $host;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
            proxy_set_header X-Forwarded-Proto https;
        }

        location / {
            return 404;
        }
    }
}
```

Validate before reload:

```bash
nginx -t
nginx -s reload
```

If Nginx receives traffic from another load balancer, its real-IP module must
trust only the exact load-balancer source CIDRs. Ensure that the load balancer
overwrites the client-address header. Do not trust a broad private network.

Iket's native limiter uses the same trusted-proxy policy for client attribution,
but ingress rate-limit keys and Iket audit-log attribution remain separate
controls. Enrollment rejection logs currently record the direct peer address.

## Network and deployment requirements

- Bind Iket's enrollment listener to a private interface or private network;
  allow inbound access only from the ingress tier.
- Do not publish the Iket enrollment port directly to the Internet when the
  proxy is intended to be the only public entry point.
- Keep the enrollment listener on TLS even when the public proxy terminates
  TLS; verify the upstream certificate as in the example.
- Keep management endpoints on a separate listener and access policy.
- Use PostgreSQL-backed native rate limiting on every replica and retain an
  ingress-level limit for connection/TLS resource protection.
- Keep the token store on the persistent shared storage required by the
  [enrollment security contract](enrollment-hardening.md).

These controls reduce brute-force and resource-exhaustion exposure; they do
not replace short token lifetimes, single-use token claims, TLS, or network
isolation.
