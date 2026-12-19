package api

import (
	"sync"
	"time"

	"github.com/bhangun/iket/pkg/config"
	"github.com/bhangun/iket/pkg/core/runtime"
	"github.com/bhangun/iket/pkg/logging"
	"github.com/bhangun/iket/pkg/plugin"
	"github.com/gorilla/websocket"
)

// ManagementAPI provides REST endpoints for gateway management.
type ManagementAPI struct {
	gateway  *runtime.Gateway
	backendTelemetry BackendTelemetryProvider
	logger   *logging.Logger
	registry *plugin.Registry
	security *config.SecurityConfig
	// managementPolicies is the immutable method + route-template authorization
	// registry populated by RegisterRoutes before the server starts.
	managementPolicies map[string]string
	mu       sync.RWMutex

	upgrader websocket.Upgrader

	statusSubscribers  map[*websocket.Conn]bool
	metricsSubscribers map[*websocket.Conn]bool
	subscriberMu       sync.RWMutex

	apiKeyGenerator          APIKeyGenerator
	clientLifecycleHooks     []ClientLifecycleHook
	queueDigestNotifyMu      sync.Mutex
	queueDigestSLABreachState map[string]proposalQueueSLABreachState
	slaBreachEscalationState map[string]proposalQueueSLABreachEscalationState
	lastProposalQueueDigestNotificationAt map[string]time.Time
	lastProposalQueueDigestNotificationChecksum map[string]string
	limitClassAlertIncidentState map[string]gatewayLimitClassAlertIncidentState
	limitAlertIncidentState map[string]gatewayLimitAlertIncidentState
	lastLimitClassSnoozeNotificationAt time.Time
	lastLimitClassSnoozeNotificationChecksum string
	limitClassSnoozeStageState map[string]gatewayLimitClassSnoozeStateSnapshot
	lastReload               time.Time
	startedAt                time.Time
}

// NewManagementAPI creates a new management API instance.
func NewManagementAPI(gateway *runtime.Gateway, logger *logging.Logger, registry *plugin.Registry) *ManagementAPI {
	api := &ManagementAPI{
		gateway:                   gateway,
		backendTelemetry:          gateway,
		logger:                    logger,
		registry:                  registry,
		upgrader:                  websocket.Upgrader{},
		statusSubscribers:         make(map[*websocket.Conn]bool),
		metricsSubscribers:        make(map[*websocket.Conn]bool),
		apiKeyGenerator:           CryptoRandAPIKeyGenerator{},
		clientLifecycleHooks:      []ClientLifecycleHook{noopClientLifecycleHook{}},
		queueDigestSLABreachState: make(map[string]proposalQueueSLABreachState),
		slaBreachEscalationState: make(map[string]proposalQueueSLABreachEscalationState),
		lastProposalQueueDigestNotificationAt: make(map[string]time.Time),
		lastProposalQueueDigestNotificationChecksum: make(map[string]string),
		limitClassAlertIncidentState: make(map[string]gatewayLimitClassAlertIncidentState),
		limitAlertIncidentState: make(map[string]gatewayLimitAlertIncidentState),
		limitClassSnoozeStageState: make(map[string]gatewayLimitClassSnoozeStateSnapshot),
		startedAt:                 time.Now(),
	}

	go api.broadcastStatusUpdates()
	go api.broadcastMetricsUpdates()
	go api.autoNotifyProposalQueueDigestNotifications()

	return api
}
