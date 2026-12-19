# Production operations

This guide describes the operational security and deployment contracts that should be in place before exposing Iket to production traffic. For installation commands and scaffold details, see [INSTALL.md](INSTALL.md); for the complete command syntax, see [CLI_COMMANDS.md](CLI_COMMANDS.md).

## Deployment model

Iket supports host-native and Docker deployments. Prefer generated scaffolds over hand-maintained Compose files because the scaffold includes the configuration, service definitions, environment file, persistent directories, and optional service-manager integration expected by the current CLI.

Docker deployment:

```bash
iket server init --mode docker --output ./iket-deployment
cd ./iket-deployment
docker compose config
docker compose up -d
iket server doctor --mode docker --output .
```

Host-native deployment:

```bash
iket server init --mode host --output ./iket-deployment
cd ./iket-deployment
iket server doctor --mode host --output .
```

Keep configuration, certificate, enrollment-token, backup, and log data on persistent storage. In Docker deployments, verify host ownership and permissions for mounted directories; the container must be able to read its configuration and certificates and write to the configured runtime data paths.

## Management-plane security

Management API requests under `/api/v1` are protected by both verified mutual TLS and Basic Auth. These are independent requirements: a valid client certificate does not replace the user credential, and Basic Auth must never be sent over plaintext HTTP.

The management API fails closed when Basic Auth is not configured or no usable management account exists. In that state, management access is unavailable rather than accepting an empty password.

Configure explicit roles for every management username:

```yaml
security:
  enableBasicAuth: true
  basicAuthUsers:
    viewer: "${IKET_VIEWER_PASSWORD}"
    operator: "${IKET_OPERATOR_PASSWORD}"
    administrator: "${IKET_ADMIN_PASSWORD}"
  basicAuthRoles:
    viewer: viewer
    operator: operator
    administrator: admin
```

Role capabilities are:

- **viewer** — permitted read-only management operations.
- **operator** — viewer permissions plus approved operational mutations.
- **admin** — all management permissions, including sensitive configuration, plugin lifecycle, certificates, enrollment, backups, and restore operations.

When a role map is configured, missing or unknown role assignments are denied. For backward compatibility, installations with no role map retain the historical authenticated-admin behavior. Treat this as a migration compatibility mode, not a recommended production configuration. Assign each account the least privilege it needs.

Management route authorization is declared per HTTP method and route template. An undeclared route is denied; extension routes must register through the permission-aware registration helper and pass startup validation. See [Management RBAC](security/management-rbac.md) and [Management route permissions](security/management-route-permissions.md).

## Bootstrap secrets

Generated configuration intentionally references environment variables instead of embedding usable default credentials. Supply strong, unique values through the process environment or a protected secret file before starting the service. Use a secret manager in production.

At minimum, review the variables required by the generated deployment scaffold, including:

- `IKET_ADMIN_PASSWORD`
- `IKET_CLIENT_SECRET`
- `IKET_API_KEY`
- `IKET_JWT_SECRET` when HS* JWT validation is enabled

Do not commit `.env` files, bake secrets into container images, pass secrets as command-line arguments, or paste them into tickets and logs. Restrict secret-file permissions. Iket's configuration-printing command redacts secret fields; normal startup does not print the generated configuration.

See [Secure bootstrap credentials](security/secure-bootstrap.md) for the exact bootstrap contract.

## Certificate lifecycle and enrollment

Use certificates issued by the configured CA. Ensure the server certificate SANs cover the hostname or IP address used by remote CLI clients. Keep the CA private key separate from ordinary application configuration and restrict access to it.

For remote administration, use named CLI contexts so operators can verify the target before making changes:

```bash
iket context list
iket context use production
iket context test production
iket gateway status
```

Certificate enrollment uses short-lived, single-use tokens created through the authenticated management API. The plaintext token is returned once; stored records contain only a digest. A successful redemption consumes the token. If a redemption is interrupted after the claim is committed, issue a new token rather than attempting to reuse the old one.

For multiple replicas, all replicas handling the same enrollment token must use a shared persistent filesystem with atomic same-volume rename semantics. Independent local or ephemeral token directories do not provide fleet-wide single-use guarantees. If this storage contract cannot be met, keep enrollment on one active instance. Token revocation does not revoke certificates that have already been issued.

See [Certificate enrollment security](security/enrollment-hardening.md).

## Configuration changes and recovery

Use the management CLI and its revision/proposal workflows for remote changes. Before high-impact changes, capture the current state and use preview/confirmation paths where available. Keep backups outside ephemeral container layers and test restore procedures periodically.

Useful operational commands:

```bash
iket gateway status
iket gateway reload
iket server doctor --mode docker --output ./iket-deployment
iket server backups
iket server restore --all --latest --preview
```

The exact available flags depend on the command; consult [CLI_COMMANDS.md](CLI_COMMANDS.md) and the command's `--help` output. Do not assume that a host-edited file is the configuration currently mounted inside a running container.

## Observability and telemetry

Iket exposes Prometheus metrics and structured operational logs. Protect management and metrics endpoints according to the deployment's network policy; do not expose administrative surfaces publicly by default.

Runtime telemetry is intentionally bounded and uses stable, low-cardinality operational dimensions. Management summaries derived from retained event history are not durable accounting systems or lifetime totals. A time filter cannot recover events that have already been overwritten. Do not treat missing retained events as proof that no activity occurred.

See [Runtime telemetry contract](telemetry-runtime-contract.md).

## Production readiness checklist

- [ ] Use a supported host or Docker scaffold and validate it before startup.
- [ ] Provide strong, unique secrets through a protected environment or secret manager.
- [ ] Require verified mTLS and Basic Auth for management access.
- [ ] Assign explicit least-privilege roles to every management account.
- [ ] Keep management and enrollment listeners on restricted network paths.
- [ ] Verify server certificate SANs against the actual remote hostname/IP.
- [ ] Persist configuration, certificates, enrollment state, logs, and backups.
- [ ] Validate Docker bind-mount ownership and permissions.
- [ ] Protect the enrollment listener with ingress/network rate limits.
- [ ] Confirm the shared-storage contract before enabling multi-replica enrollment.
- [ ] Exercise backup preview and restore procedures.
- [ ] Monitor gateway health, admission metrics, logs, and certificate expiry.
- [ ] Re-run `server doctor` after deployment changes.

## Troubleshooting

**Management API returns 503**

Check that Basic Auth is enabled and at least one non-empty management username/password is configured. Confirm the required environment variables are present in the server process/container.

**Management API returns 401**

Verify the Basic Auth username and password and ensure the intended account exists in `basicAuthUsers`.

**Management API returns 403**

Check that the client certificate was verified, that the account has an explicit role when RBAC is configured, and that the method/route has a declared permission. An authenticated request can still be denied by RBAC.

**Remote CLI reports a TLS name error**

Ensure the server certificate SANs include the exact DNS name or IP used by the CLI context. Check the context's CA, client certificate, and private-key paths.

**Docker startup reports certificate or log permission errors**

Inspect host ownership and permissions on the mounted `certs/` and `logs/` directories. Run the generated scaffold's `server doctor` checks and inspect the actual mounted files inside the container.
