package api

import (
	"fmt"
	"sort"
	"strings"\n\n\t"github.com/gorilla/mux"
)

// managementEndpointPermissions is the explicit authorization contract for
// built-in management endpoints. Every route is declared by HTTP method and
// Gorilla Mux path template; no method-based or prefix-based fallback grants
// access. Add a declaration whenever a built-in endpoint is added.
var managementEndpointPermissions = map[string]string{
\t"GET /api/v1/gateway/status": "gateway.read",
\t"GET /api/v1/gateway/edition": "gateway.read",
\t"GET /api/v1/gateway/capabilities": "gateway.read",
\t"GET /api/v1/gateway/capabilities/{key}": "gateway.read",
\t"GET /api/v1/gateway/extensions": "gateway.read",
\t"GET /api/v1/gateway/extensions/{name}": "gateway.read",
\t"GET /api/v1/gateway/config": "gateway.config.read",
\t"PUT /api/v1/gateway/config": "gateway.config.write",
\t"GET /api/v1/gateway/config/self-test": "gateway.read",
\t"POST /api/v1/gateway/reload": "gateway.operate",
\t"GET /api/v1/gateway/metrics": "gateway.read",
\t"GET /api/v1/gateway/telemetry/requests": "gateway.read",
\t"GET /api/v1/gateway/telemetry/rate-limits": "gateway.read",
\t"GET /api/v1/gateway/telemetry/policies": "gateway.read",
\t"GET /api/v1/gateway/backends": "gateway.read",
\t"GET /api/v1/gateway/route-policy": "gateway.read",
\t"GET /api/v1/gateway/route-policy/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-profile": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-profile/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-profile/explain": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-profile/explain/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-profile/explain/bundle": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-profile/explain/bundle/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-preset": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-preset/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-group-preset": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-group-preset/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-group-preset/explain": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-group-preset/explain/bundle": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-group-preset/explain/bundle/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-group-preset/explain/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-preset/explain": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-preset/explain/bundle": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-preset/explain/bundle/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-class-digest-assertion-preset/explain/diff": "gateway.read",
\t"GET /api/v1/gateway/limit-hits": "gateway.read",
\t"GET /api/v1/gateway/limit-buckets": "gateway.read",
\t"GET /api/v1/gateway/limit-classes": "gateway.read",
\t"GET /api/v1/gateway/limit-class-alerts": "gateway.read",
\t"GET /api/v1/gateway/limit-class-incidents": "gateway.read",
\t"GET /api/v1/gateway/limit-class-snoozes": "gateway.read",
\t"POST /api/v1/gateway/limit-class-snoozes/notify": "gateway.operate",
\t"POST /api/v1/gateway/limit-class-incidents/{id}/acknowledge": "gateway.operate",
\t"POST /api/v1/gateway/limit-class-incidents/{id}/snooze": "gateway.operate",
\t"POST /api/v1/gateway/limit-class-alerts/notify": "gateway.operate",
\t"GET /api/v1/gateway/limit-alerts": "gateway.read",
\t"POST /api/v1/gateway/limit-alerts/notify": "gateway.operate",
\t"GET /api/v1/gateway/policy-hits": "gateway.read",
\t"GET /api/v1/gateway/policy-alerts": "gateway.read",
\t"POST /api/v1/gateway/policy-alerts/notify": "gateway.operate",
\t"GET /api/v1/gateway/shadow-report": "gateway.read",
\t"GET /api/v1/gateway/shadow-evaluate": "gateway.read",
\t"GET /api/v1/plugins": "plugins.manage",
\t"GET /api/v1/plugins/{name}": "plugins.manage",
\t"PUT /api/v1/plugins/{name}/config": "plugins.manage",
\t"POST /api/v1/plugins/{name}/enable": "plugins.manage",
\t"POST /api/v1/plugins/{name}/disable": "plugins.manage",
\t"GET /api/v1/plugins/{name}/health": "plugins.manage",
\t"GET /api/v1/plugins/{name}/status": "plugins.manage",
\t"GET /api/v1/routes": "gateway.read",
\t"POST /api/v1/routes": "gateway.operate",
\t"GET /api/v1/routes/{id}": "gateway.read",
\t"PUT /api/v1/routes/{id}": "gateway.operate",
\t"DELETE /api/v1/routes/{id}": "gateway.operate",
\t"POST /api/v1/routes/{id}/enable": "gateway.operate",
\t"POST /api/v1/routes/{id}/disable": "gateway.operate",
\t"GET /api/v1/logs": "logs.read",
\t"GET /api/v1/logs/stream": "logs.read",
\t"GET /api/v1/metrics/system": "gateway.read",
\t"GET /api/v1/ws/status": "gateway.read",
\t"GET /api/v1/ws/metrics": "gateway.read",
\t"GET /api/v1/ws/logs": "logs.read",
\t"GET /api/v1/certificates": "certificates.manage",
\t"POST /api/v1/certificates": "certificates.manage",
\t"DELETE /api/v1/certificates/{id}": "certificates.manage",
\t"POST /api/v1/enrollment/tokens": "enrollment.manage",
\t"GET /api/v1/enrollment/tokens": "enrollment.manage",
\t"DELETE /api/v1/enrollment/tokens/{id}": "enrollment.manage",
\t"GET /api/v1/configuration-audit": "audit.read",
\t"GET /api/v1/configuration-audit/verify": "audit.read",
\t"POST /api/v1/backup": "backup.manage",
\t"GET /api/v1/backup": "backup.manage",
\t"POST /api/v1/backup/{id}/restore": "backup.manage",
\t"GET /api/v1/revisions": "revisions.read",
\t"GET /api/v1/revisions/diff": "revisions.read",
\t"GET /api/v1/revisions/{id}": "revisions.read",
\t"POST /api/v1/revisions/{id}/restore": "revisions.restore",
\t"GET /api/v1/proposals": "proposals.read",
\t"GET /api/v1/proposals/queue": "proposals.read",
\t"GET /api/v1/proposals/queue/blocked-report": "proposals.read",
\t"POST /api/v1/proposals/queue/notify-digest": "proposals.manage",
\t"POST /api/v1/proposals/queue/approve-ready": "proposals.approve",
\t"POST /api/v1/proposals/queue/apply-ready": "proposals.approve",
\t"GET /api/v1/proposals/{id}": "proposals.read",
\t"GET /api/v1/proposals/{id}/verify": "proposals.read",
\t"GET /api/v1/proposals/{id}/readiness": "proposals.read",
\t"GET /api/v1/proposals/{id}/explain-blocked": "proposals.read",
\t"GET /api/v1/proposals/{id}/canary": "proposals.read",
\t"GET /api/v1/proposals/{id}/canary/evaluate": "proposals.read",
\t"POST /api/v1/proposals/{id}/canary/advance": "proposals.manage",
\t"POST /api/v1/proposals/{id}/canary/reconcile": "proposals.manage",
\t"POST /api/v1/proposals/{id}/canary/expand": "proposals.manage",
\t"POST /api/v1/proposals/{id}/canary/complete": "proposals.manage",
\t"POST /api/v1/proposals/{id}/approve": "proposals.approve",
\t"POST /api/v1/proposals/{id}/apply": "proposals.approve",
\t"POST /api/v1/proposals/{id}/promote": "proposals.approve",
\t"POST /api/v1/proposals/{id}/reject": "proposals.approve",
\t"GET /api/v1/notifications/deliveries": "notifications.read",
\t"GET /api/v1/notifications/deliveries/{id}": "notifications.read",
\t"POST /api/v1/notifications/deliveries/{id}/replay": "notifications.manage",
\t"POST /api/v1/notifications/deliveries/replay-failed": "notifications.manage",
\t"GET /api/v1/services": "gateway.read",
\t"POST /api/v1/services": "gateway.operate",
\t"PUT /api/v1/services/{name}": "gateway.operate",
\t"DELETE /api/v1/services/{name}": "gateway.operate",
\t"GET /api/v1/clients": "clients.manage",
\t"POST /api/v1/clients": "clients.manage",
\t"POST /api/v1/clients/{key}/enable": "clients.manage",
\t"POST /api/v1/clients/{key}/disable": "clients.manage",
\t"POST /api/v1/clients/{key}/rotate": "clients.manage",
\t"GET /api/v1/clients/{key}": "clients.manage",
\t"PATCH /api/v1/clients/{key}": "clients.manage",
\t"PUT /api/v1/clients/{key}": "clients.manage",
\t"DELETE /api/v1/clients/{key}": "clients.manage",
}

var managementPermissionMinimumRole = map[string]string{
	"gateway.read": managementRoleViewer,
	"proposals.read": managementRoleViewer,
	"gateway.operate": managementRoleOperator,
	"proposals.manage": managementRoleOperator,
	"notifications.manage": managementRoleOperator,
	"gateway.config.read": managementRoleAdmin,
	"gateway.config.write": managementRoleAdmin,
	"plugins.manage": managementRoleAdmin,
	"clients.manage": managementRoleAdmin,
	"certificates.manage": managementRoleAdmin,
	"enrollment.manage": managementRoleAdmin,
	"backup.manage": managementRoleAdmin,
	"revisions.read": managementRoleAdmin,
	"revisions.restore": managementRoleAdmin,
	"audit.read": managementRoleAdmin,
	"logs.read": managementRoleAdmin,
	"notifications.read": managementRoleAdmin,
	"proposals.approve": managementRoleAdmin,
}

func managementPermissionAllows(role, permission string) bool {
	minimumRole, ok := managementPermissionMinimumRole[permission]
	return ok && managementRoleAllows(role, minimumRole)
}

// validateManagementPolicyRegistry reports every registered v1 route that
// lacks an explicit permission declaration or references an unknown permission.
func validateManagementPolicyRegistry(router *mux.Router, policies map[string]string) error {
	var problems []string
	_ = router.Walk(func(route *mux.Route, _ *mux.Router, _ []*mux.Route) error {
		path, err := route.GetPathTemplate()
		if err != nil || !strings.HasPrefix(path, "/api/v1/") {
			return nil
		}
		methods, err := route.GetMethods()
		if err != nil {
			problems = append(problems, "route has no explicit HTTP method: "+path)
			return nil
		}
		for _, method := range methods {
			key := managementPolicyKey(method, path)
			permission, ok := policies[key]
			if !ok {
				problems = append(problems, "missing permission: "+key)
				continue
			}
			if _, ok := managementPermissionMinimumRole[permission]; !ok {
				problems = append(problems, fmt.Sprintf("unknown permission %q: %s", permission, key))
			}
		}
		return nil
	})
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return fmt.Errorf("management route policy validation failed: %s", strings.Join(problems, "; "))
}
