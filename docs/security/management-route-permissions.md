# Management route permissions

Iket management endpoints use explicit permission declarations keyed by HTTP
method and Gorilla Mux path template. There is no default permission based on
HTTP method or URL prefix. An endpoint without a declaration is denied.

## Role model

| Role | Effective access |
| --- | --- |
| viewer | Read-only gateway and proposal views |
| operator | Viewer access plus operational mutations |
| admin | All management permissions |

A user with no role assignment is denied when RBAC is configured. Legacy
installations with no role map retain the existing authenticated-admin
compatibility behavior.

## Restricted permission groups

- `gateway.config.read`, `gateway.config.write`: configuration and self-test;
  admin only.
- `plugins.manage`: plugin inventory, health, configuration and lifecycle;
  admin only.
- `clients.manage`, `certificates.manage`, `enrollment.manage`: client
  credentials, certificates and enrollment tokens; admin only.
- `backup.manage`, `revisions.read`, `revisions.restore`: backups and
  configuration snapshots; admin only.
- `audit.read`, `logs.read`, `notifications.read`: audit records, logs and
  delivery details; admin only.
- `proposals.approve`: approval, apply, promotion and rejection actions;
  admin only.

## Extension routes

Management route extensions must use the exported
`api.RegisterManagementRouteWithPermission` helper instead of raw
`router.HandleFunc(...).Methods(...)` registration:

```go
api.RegisterManagementRouteWithPermission(
    router,
    http.MethodGet,
    "/enterprise/status",
    "gateway.read",
    handler,
)
```

The helper registers the permission as route metadata. Only the permission
keys declared in `managementPermissionMinimumRole` are accepted. Extensions
that register raw routes remain unclassified and cause startup validation to
fail.

## Startup validation

The gateway validates the complete management route table immediately after
route registration via `api.ValidateManagementRoutePolicies`. Adding a core
endpoint requires an exact entry in `managementEndpointPermissions`; adding
an extension endpoint requires the helper above. Keep validation in startup
and in tests so missing or unknown policy declarations cannot silently ship.
