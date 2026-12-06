package api

import "time"

// gatewayLimitClassAlertIncidentState tracks the lifecycle and operator
// controls for one limiter bucket-class incident.
type gatewayLimitClassAlertIncidentState struct {
	IncidentID       string
	Severity         string
	ServiceName      string
	RoutePath        string
	LimitType        string
	KeyType          string
	BucketClass      string
	FirstSeenAt      time.Time
	LastSeenAt       time.Time
	LastCount        int
	AcknowledgedAt   time.Time
	AcknowledgedBy   string
	AcknowledgeNote  string
	SnoozedUntil     time.Time
	SnoozedBy        string
	SnoozeNote       string
}

// gatewayLimitAlertIncidentState tracks the lifecycle and operator controls
// for one legacy route-limit alert incident.
type gatewayLimitAlertIncidentState struct {
	IncidentID       string
	Severity         string
	ServiceName      string
	RoutePath        string
	LimitType        string
	KeyType          string
	BucketID         string
	BucketClass      string
	FirstSeenAt      time.Time
	LastSeenAt       time.Time
	LastCount        int
	AcknowledgedAt   time.Time
	AcknowledgedBy   string
	AcknowledgeNote  string
	SnoozedUntil     time.Time
	SnoozedBy        string
	SnoozeNote       string
}

// reconcileProposalQueueDigestNotifications is intentionally disabled until
// the proposal-queue notification policy has a persisted schedule and
// idempotency key. Emitting on every ticker interval would create duplicate
// webhook deliveries and cannot safely be treated as a reconciliation.
func (api *ManagementAPI) reconcileProposalQueueDigestNotifications(now time.Time) {}

// reconcileGatewayPolicyAlertNotifications is intentionally disabled while
// policy-alert aggregation is unavailable in the phase-based runtime.
func (api *ManagementAPI) reconcileGatewayPolicyAlertNotifications(now time.Time) {}
