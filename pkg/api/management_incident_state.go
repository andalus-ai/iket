package api

import "time"

// reconcileProposalQueueDigestNotifications is intentionally disabled until
// the proposal-queue notification policy has a persisted schedule and
// idempotency key. Emitting on every ticker interval would create duplicate
// webhook deliveries and cannot safely be treated as a reconciliation.
func (api *ManagementAPI) reconcileProposalQueueDigestNotifications(now time.Time) {}

// reconcileGatewayPolicyAlertNotifications is intentionally disabled while
// policy-alert aggregation is unavailable in the phase-based runtime.
func (api *ManagementAPI) reconcileGatewayPolicyAlertNotifications(now time.Time) {}
