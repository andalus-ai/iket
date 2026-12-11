package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"github.com/bhangun/iket/pkg/config"
	gatewaypkg "github.com/bhangun/iket/pkg/core/gateway"
	"github.com/bhangun/iket/pkg/logging"
)

func TestGetGatewayLimitClassAlertsReturnsRecentClassSpikes(t *testing.T) {
	cfg := &config.Config{
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
				},
			},
		},
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, now.Add(-2*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-b", 0, now.Add(-90*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-c", 0, now.Add(-75*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queued", "jwt_sub", "vip-a", 140*time.Millisecond, now.Add(-45*time.Second))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/limit-class-alerts?window=5m&min_count=2", nil)
	resp := httptest.NewRecorder()
	api.getGatewayLimitClassAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Window         string         `json:"window"`
		MinCount       int            `json:"min_count"`
		TotalAlerts    int            `json:"total_alerts"`
		TopBucketClass string         `json:"top_bucket_class"`
		BySeverity     map[string]int `json:"by_severity"`
		Alerts         []struct {
			Severity            string `json:"severity"`
			RoutePath           string `json:"route_path"`
			LimitType           string `json:"limit_type"`
			KeyType             string `json:"key_type"`
			BucketClass         string `json:"bucket_class"`
			Count               int    `json:"count"`
			QueueFullRejections int    `json:"queue_full_rejections"`
		} `json:"alerts"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Window != "5m" || payload.MinCount != 2 || payload.TotalAlerts != 1 || payload.TopBucketClass != "vip-jwt" {
		t.Fatalf("unexpected class alert header: %+v", payload)
	}
	if payload.BySeverity["elevated"] != 1 {
		t.Fatalf("expected one elevated class alert, got %+v", payload.BySeverity)
	}
	if len(payload.Alerts) != 1 {
		t.Fatalf("expected one class alert, got %+v", payload.Alerts)
	}
	if payload.Alerts[0].BucketClass != "vip-jwt" || payload.Alerts[0].LimitType != "concurrency_queue_full" || payload.Alerts[0].Count != 3 || payload.Alerts[0].QueueFullRejections != 3 {
		t.Fatalf("unexpected class alert entry: %+v", payload.Alerts[0])
	}
}

func TestGetGatewayPolicyAlertsReturnsRecentSpikeAlerts(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{
					{
						Path:    "/ai/chat",
						Methods: []string{"POST"},
						Backends: []config.Backend{
							{URLPattern: "/"},
						},
					},
					{
						Path:    "/ai/tools",
						Methods: []string{"POST"},
						Backends: []config.Backend{
							{URLPattern: "/"},
						},
					},
				},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	routes := cfg.GetAllRoutesFromServices(logging.NewLogger(false))
	now := time.Now().UTC()
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", now.Add(-4*time.Minute))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", now.Add(-3*time.Minute))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", now.Add(-2*time.Minute))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", now.Add(-1*time.Minute))
	gw.RecordPolicyHitForTest(routes[1], "tool_allowlist", now.Add(-30*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/policy-alerts?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.getGatewayPolicyAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Window      string         `json:"window"`
		MinCount    int            `json:"min_count"`
		TotalAlerts int            `json:"total_alerts"`
		BySeverity  map[string]int `json:"by_severity"`
		Alerts      []struct {
			Severity  string `json:"severity"`
			RoutePath string `json:"route_path"`
			Reason    string `json:"reason"`
			Count     int    `json:"count"`
		} `json:"alerts"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Window != "5m" || payload.MinCount != 3 || payload.TotalAlerts != 1 {
		t.Fatalf("unexpected alert summary: %+v", payload)
	}
	if payload.BySeverity["warning"] != 1 || len(payload.Alerts) != 1 {
		t.Fatalf("unexpected alert severity payload: %+v", payload)
	}
	if payload.Alerts[0].RoutePath != "/ai/chat" || payload.Alerts[0].Reason != "request_content_policy" || payload.Alerts[0].Count != 4 {
		t.Fatalf("unexpected alert entry: %+v", payload.Alerts[0])
	}
}

func TestGetGatewayLimitAlertsReturnsRecentLimiterAlerts(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{
					{
						Path:    "/ai/chat",
						Methods: []string{"POST"},
						Backends: []config.Backend{
							{URLPattern: "/"},
						},
					},
				},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"

	now := time.Now().UTC()
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-4*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-3*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-2*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queued", "jwt_sub", 150*time.Millisecond, now.Add(-90*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/limit-alerts?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.getGatewayLimitAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Window      string         `json:"window"`
		MinCount    int            `json:"min_count"`
		TotalAlerts int            `json:"total_alerts"`
		BySeverity  map[string]int `json:"by_severity"`
		Alerts      []struct {
			Severity            string `json:"severity"`
			RoutePath           string `json:"route_path"`
			LimitType           string `json:"limit_type"`
			Count               int    `json:"count"`
			QueueFullRejections int    `json:"queue_full_rejections"`
		} `json:"alerts"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Window != "5m" || payload.MinCount != 3 || payload.TotalAlerts != 1 {
		t.Fatalf("unexpected alert summary: %+v", payload)
	}
	if payload.BySeverity["elevated"] != 1 || len(payload.Alerts) != 1 {
		t.Fatalf("unexpected alert severity payload: %+v", payload)
	}
	if payload.Alerts[0].RoutePath != "/ai/chat" || payload.Alerts[0].LimitType != "concurrency_queue_full" || payload.Alerts[0].Count != 3 || payload.Alerts[0].QueueFullRejections != 3 {
		t.Fatalf("unexpected alert entry: %+v", payload.Alerts[0])
	}
}

func TestGetGatewayLimitAlertsAppliesTypeSpecificSeverityThresholds(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{
					{
						Path:    "/ai/chat",
						Methods: []string{"POST"},
						Backends: []config.Backend{
							{URLPattern: "/"},
						},
					},
				},
			}},
		}},
		Security: config.SecurityConfig{
			MutationPolicy: config.MutationPolicy{
				LimitAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled: true,
					LimitTypePolicies: map[string]config.LimitAlertTypePolicy{
						"concurrency_queue_full": {
							WarningCount:  2,
							ElevatedCount: 3,
							CriticalCount: 4,
						},
					},
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-4*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-3*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-2*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-1*time.Minute))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/limit-alerts?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.getGatewayLimitAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		TotalAlerts int `json:"total_alerts"`
		Alerts      []struct {
			Severity  string `json:"severity"`
			LimitType string `json:"limit_type"`
			Count     int    `json:"count"`
		} `json:"alerts"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.TotalAlerts != 1 || len(payload.Alerts) != 1 {
		t.Fatalf("expected one limit alert, got %+v", payload)
	}
	if payload.Alerts[0].LimitType != "concurrency_queue_full" || payload.Alerts[0].Count != 4 || payload.Alerts[0].Severity != "critical" {
		t.Fatalf("expected critical queue-full alert after type policy override, got %+v", payload.Alerts[0])
	}
}

func TestGetGatewayLimitAlertsAppliesRouteSpecificPolicyOverrides(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{
					{
						Path:    "/ai/chat",
						Methods: []string{"POST"},
						ConcurrencyLimitPolicy: &config.ConcurrencyLimitPolicyConfig{
							MaxInFlight: 4,
							KeyBy:       "global",
						},
						LimitAlertPolicy: &config.RouteLimitAlertPolicyConfig{
							MinCount: 2,
							LimitTypePolicies: map[string]config.LimitAlertTypePolicy{
								"concurrency_queue_full": {
									WarningCount:  2,
									ElevatedCount: 3,
									CriticalCount: 3,
								},
							},
						},
						Backends: []config.Backend{
							{URLPattern: "/"},
						},
					},
				},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-3*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-2*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-1*time.Minute))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/limit-alerts?window=5m&min_count=5", nil)
	resp := httptest.NewRecorder()
	api.getGatewayLimitAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		TotalAlerts int `json:"total_alerts"`
		Alerts      []struct {
			Severity  string `json:"severity"`
			LimitType string `json:"limit_type"`
			Count     int    `json:"count"`
		} `json:"alerts"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.TotalAlerts != 1 || len(payload.Alerts) != 1 {
		t.Fatalf("expected one route-scoped limit alert, got %+v", payload)
	}
	if payload.Alerts[0].LimitType != "concurrency_queue_full" || payload.Alerts[0].Count != 3 || payload.Alerts[0].Severity != "critical" {
		t.Fatalf("expected critical queue-full alert from route policy override, got %+v", payload.Alerts[0])
	}
}

func TestGetGatewayLimitAlertsAppliesBucketSpecificPolicyOverrides(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{
					{
						Path:    "/ai/chat",
						Methods: []string{"POST"},
						ConcurrencyLimitPolicy: &config.ConcurrencyLimitPolicyConfig{
							MaxInFlight: 4,
							KeyBy:       "jwt_sub",
						},
						LimitAlertPolicy: &config.RouteLimitAlertPolicyConfig{
							GroupBy:  "bucket",
							MinCount: 5,
							BucketPolicies: []config.LimitAlertBucketPolicyConfig{{
								BucketClass: "vip-jwt",
								MinCount:    2,
								MinSeverity: "critical",
								LimitTypePolicies: map[string]config.LimitAlertTypePolicy{
									"concurrency_queue_full": {
										WarningCount:  2,
										ElevatedCount: 2,
										CriticalCount: 2,
									},
								},
							}},
						},
						Backends: []config.Backend{
							{URLPattern: "/"},
						},
					},
				},
			}},
		}},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-tenant-1", 0, now.Add(-2*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-tenant-1", 0, now.Add(-1*time.Minute))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/limit-alerts?window=5m&min_count=5", nil)
	resp := httptest.NewRecorder()
	api.getGatewayLimitAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		TotalAlerts int `json:"total_alerts"`
		Alerts      []struct {
			Severity    string `json:"severity"`
			KeyType     string `json:"key_type"`
			BucketID    string `json:"bucket_id"`
			BucketClass string `json:"bucket_class"`
			Count       int    `json:"count"`
		} `json:"alerts"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.TotalAlerts != 1 || len(payload.Alerts) != 1 {
		t.Fatalf("expected one bucket-scoped alert, got %+v", payload)
	}
	if payload.Alerts[0].Severity != "critical" || payload.Alerts[0].Count != 2 || payload.Alerts[0].KeyType != "jwt_sub" || strings.TrimSpace(payload.Alerts[0].BucketID) == "" || payload.Alerts[0].BucketClass != "vip-jwt" {
		t.Fatalf("expected critical vip bucket alert, got %+v", payload.Alerts[0])
	}
}

func TestNotifyGatewayPolicyAlertsEmitsDigestAndAlertEvents(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	receivedEvents := make([]string, 0, 4)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		receivedEvents = append(receivedEvents, fmt.Sprint(payload["event"]))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{
					{
						Path:    "/ai/chat",
						Methods: []string{"POST"},
						Backends: []config.Backend{
							{URLPattern: "/"},
						},
					},
				},
			}},
		}},
		Security: config.SecurityConfig{
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:    server.URL,
					Events: []string{"gateway.policy_alert_digest", "gateway.policy_alert"},
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	routes := cfg.GetAllRoutesFromServices(logging.NewLogger(false))
	now := time.Now().UTC()
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", now.Add(-4*time.Minute))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", now.Add(-3*time.Minute))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", now.Add(-2*time.Minute))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/policy-alerts/notify?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.notifyGatewayPolicyAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(receivedEvents) != 2 {
		t.Fatalf("expected 2 notification events, got %d (%v)", len(receivedEvents), receivedEvents)
	}
	if !strings.Contains(strings.Join(receivedEvents, ","), "gateway.policy_alert_digest") || !strings.Contains(strings.Join(receivedEvents, ","), "gateway.policy_alert") {
		t.Fatalf("expected gateway.policy_alert_digest and gateway.policy_alert events, got %v", receivedEvents)
	}

	deliveries, err := listNotificationDeliveryRecords()
	if err != nil {
		t.Fatalf("failed to list notification deliveries: %v", err)
	}
	if len(deliveries) != 2 {
		t.Fatalf("expected 2 persisted delivery records, got %d", len(deliveries))
	}
}

func TestNotifyGatewayLimitAlertsEmitsDigestAndAlertEvents(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	receivedEvents := make([]string, 0, 4)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		receivedEvents = append(receivedEvents, fmt.Sprint(payload["event"]))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{
					{
						Path:    "/ai/chat",
						Methods: []string{"POST"},
						Backends: []config.Backend{
							{URLPattern: "/"},
						},
					},
				},
			}},
		}},
		Security: config.SecurityConfig{
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:    server.URL,
					Events: []string{"gateway.limit_alert_digest", "gateway.limit_alert"},
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-4*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-3*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-2*time.Minute))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-alerts/notify?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.notifyGatewayLimitAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(receivedEvents) != 2 {
		t.Fatalf("expected 2 notification events, got %d (%v)", len(receivedEvents), receivedEvents)
	}
	if !strings.Contains(strings.Join(receivedEvents, ","), "gateway.limit_alert_digest") || !strings.Contains(strings.Join(receivedEvents, ","), "gateway.limit_alert") {
		t.Fatalf("expected gateway.limit_alert_digest and gateway.limit_alert events, got %v", receivedEvents)
	}

	deliveries, err := listNotificationDeliveryRecords()
	if err != nil {
		t.Fatalf("failed to list notification deliveries: %v", err)
	}
	if len(deliveries) != 2 {
		t.Fatalf("expected 2 persisted delivery records, got %d", len(deliveries))
	}
}

func TestNotifyGatewayLimitAlertsHonorsWebhookTypeSeverityAndCooldown(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	received := make([]string, 0, 6)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		received = append(received, strings.TrimSpace(fmt.Sprint(payload["event"]))+":"+strings.TrimSpace(fmt.Sprint(data["severity"]))+":"+strings.TrimSpace(fmt.Sprint(data["limit_type"])))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
		Security: config.SecurityConfig{
			NotificationWebhooks: []config.NotificationWebhook{
				{
					Name:                  "limit-escalation",
					URL:                   server.URL,
					Events:                []string{"gateway.limit_alert"},
					MinLimitAlertSeverity: "elevated",
					LimitAlertTypes:       []string{"concurrency_queue_full"},
					LimitAlertCooldown:    "1h",
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-4*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-3*time.Minute))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, now.Add(-2*time.Minute))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-alerts/notify?window=5m&min_count=3", nil)

	resp := httptest.NewRecorder()
	api.notifyGatewayLimitAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected first notify to return 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 1 || received[0] != "gateway.limit_alert:elevated:concurrency_queue_full" {
		t.Fatalf("expected one elevated queue-full limit alert, got %v", received)
	}

	resp = httptest.NewRecorder()
	api.notifyGatewayLimitAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected second notify to return 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 1 {
		t.Fatalf("expected cooldown to suppress duplicate limit alert, got %v", received)
	}

	for i := 0; i < 9; i++ {
		gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, time.Now().UTC())
	}
	resp = httptest.NewRecorder()
	api.notifyGatewayLimitAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected third notify to return 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 2 || received[1] != "gateway.limit_alert:critical:concurrency_queue_full" {
		t.Fatalf("expected critical limit alert to bypass cooldown, got %v", received)
	}
}

func TestNotifyGatewayLimitClassAlertsEmitsDigestAndAlertEvents(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	receivedEvents := make([]string, 0, 4)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		receivedEvents = append(receivedEvents, fmt.Sprint(payload["event"]))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:    server.URL,
					Events: []string{"gateway.limit_class_alert_digest", "gateway.limit_class_alert"},
				},
			},
		},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{
					{
						Path:    "/ai/chat",
						Methods: []string{"POST"},
						Backends: []config.Backend{
							{URLPattern: "/"},
						},
					},
				},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, now.Add(-4*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-b", 0, now.Add(-3*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-c", 0, now.Add(-2*time.Minute))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-class-alerts/notify?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.notifyGatewayLimitClassAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(receivedEvents) != 2 {
		t.Fatalf("expected 2 notification events, got %d (%v)", len(receivedEvents), receivedEvents)
	}
	if !strings.Contains(strings.Join(receivedEvents, ","), "gateway.limit_class_alert_digest") || !strings.Contains(strings.Join(receivedEvents, ","), "gateway.limit_class_alert") {
		t.Fatalf("expected gateway.limit_class_alert_digest and gateway.limit_class_alert events, got %v", receivedEvents)
	}

	deliveries, err := listNotificationDeliveryRecords()
	if err != nil {
		t.Fatalf("failed to list notification deliveries: %v", err)
	}
	if len(deliveries) != 2 {
		t.Fatalf("expected 2 persisted delivery records, got %d", len(deliveries))
	}
}

func TestNotifyGatewayLimitAlertsHonorsBucketAwareWebhookRoutingAndCooldown(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	received := make([]string, 0, 6)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		received = append(received,
			strings.TrimSpace(fmt.Sprint(payload["event"]))+":"+
				strings.TrimSpace(fmt.Sprint(data["bucket_id"]))+":"+
				strings.TrimSpace(fmt.Sprint(data["key_type"]))+":"+
				strings.TrimSpace(fmt.Sprint(data["bucket_class"])))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					LimitAlertPolicy: &config.RouteLimitAlertPolicyConfig{
						GroupBy: "bucket",
					},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
		Security: config.SecurityConfig{
			NotificationWebhooks: []config.NotificationWebhook{
				{
					Name:                    "tenant-buckets",
					URL:                     server.URL,
					Events:                  []string{"gateway.limit_alert"},
					MinLimitAlertSeverity:   "warning",
					LimitAlertTypes:         []string{"concurrency_queue_full"},
					LimitAlertKeyTypes:      []string{"jwt_sub"},
					LimitAlertBucketIDRegex: "^jwt_sub:",
					LimitAlertCooldown:      "1h",
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, now.Add(-4*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, now.Add(-3*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-b", 0, now.Add(-2*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-b", 0, now.Add(-1*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "api_key", "header:key-1", 0, now.Add(-90*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "api_key", "header:key-1", 0, now.Add(-30*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-alerts/notify?window=5m&min_count=2", nil)

	resp := httptest.NewRecorder()
	api.notifyGatewayLimitAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected first notify to return 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 2 {
		t.Fatalf("expected two jwt_sub bucket deliveries, got %v", received)
	}
	if received[0] == received[1] {
		t.Fatalf("expected distinct bucket deliveries, got %v", received)
	}

	resp = httptest.NewRecorder()
	api.notifyGatewayLimitAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected second notify to return 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 2 {
		t.Fatalf("expected cooldown to suppress duplicate per-bucket alerts, got %v", received)
	}
}

func TestNotifyGatewayLimitAlertsAppliesNamedWebhookProfile(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	received := make([]string, 0, 4)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		received = append(received,
			strings.TrimSpace(fmt.Sprint(payload["event"]))+":"+
				strings.TrimSpace(fmt.Sprint(data["bucket_id"]))+":"+
				strings.TrimSpace(fmt.Sprint(data["key_type"]))+":"+
				strings.TrimSpace(fmt.Sprint(data["bucket_class"])))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					LimitAlertPolicy: &config.RouteLimitAlertPolicyConfig{
						GroupBy: "bucket",
					},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
				},
			},
			LimitAlertProfiles: map[string]config.LimitAlertRecipientProfile{
				"vip-jwt": {
					MinLimitAlertSeverity:   "warning",
					LimitAlertTypes:         []string{"concurrency_queue_full"},
					LimitAlertKeyTypes:      []string{"jwt_sub"},
					LimitAlertBucketClasses: []string{"vip-jwt"},
					LimitAlertCooldown:      "1h",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					Name:              "vip-jwt-target",
					URL:               server.URL,
					Events:            []string{"gateway.limit_alert"},
					LimitAlertProfile: "vip-jwt",
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, now.Add(-2*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, now.Add(-90*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "api_key", "header:key-1", 0, now.Add(-75*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "api_key", "header:key-1", 0, now.Add(-30*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-alerts/notify?window=5m&min_count=2", nil)
	resp := httptest.NewRecorder()
	api.notifyGatewayLimitAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected notify to return 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 1 {
		t.Fatalf("expected one delivery from named limiter profile, got %v", received)
	}
	if !strings.Contains(received[0], "gateway.limit_alert:") || !strings.Contains(received[0], ":jwt_sub:vip-jwt") {
		t.Fatalf("expected jwt_sub bucket delivery from named profile, got %v", received)
	}
}

func TestReconcileGatewayLimitAlertNotificationsAutoEmitsAndHonorsInterval(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	receivedEvents := make([]string, 0, 6)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload struct {
			Event string `json:"event"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		receivedEvents = append(receivedEvents, payload.Event)
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
		Security: config.SecurityConfig{
			MutationPolicy: config.MutationPolicy{
				LimitAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled:                 true,
					Interval:                "1m",
					MinNotificationInterval: "1m",
					OnlyOnChange:            true,
					Window:                  "5m",
					MinCount:                3,
					MinSeverity:             "warning",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:    server.URL,
					Events: []string{"gateway.limit_alert_digest", "gateway.limit_alert"},
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	base := time.Now().UTC()
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, base.Add(-30*time.Second))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, base.Add(-20*time.Second))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, base.Add(-10*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	api.reconcileGatewayLimitAlertNotifications(base)
	if len(receivedEvents) != 2 {
		t.Fatalf("expected digest plus one alert on first reconcile, got %d (%v)", len(receivedEvents), receivedEvents)
	}

	api.reconcileGatewayLimitAlertNotifications(base.Add(30 * time.Second))
	if len(receivedEvents) != 2 {
		t.Fatalf("expected min interval to suppress duplicate notifications, got %d (%v)", len(receivedEvents), receivedEvents)
	}
}

func TestReconcileGatewayLimitAlertNotificationsEmitsLifecycleEvents(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	type webhookRecord struct {
		Event      string
		IncidentID string
		Severity   string
		Previous   string
	}
	received := make([]webhookRecord, 0, 8)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		received = append(received, webhookRecord{
			Event:      strings.TrimSpace(fmt.Sprint(payload["event"])),
			IncidentID: strings.TrimSpace(fmt.Sprint(data["incident_id"])),
			Severity:   strings.TrimSpace(fmt.Sprint(data["severity"])),
			Previous:   strings.TrimSpace(fmt.Sprint(data["previous_severity"])),
		})
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
		Security: config.SecurityConfig{
			MutationPolicy: config.MutationPolicy{
				LimitAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled:     true,
					Interval:    "1m",
					Window:      "5m",
					MinCount:    3,
					MinSeverity: "warning",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL: server.URL,
					Events: []string{
						"gateway.limit_alert_opened",
						"gateway.limit_alert_stage_changed",
						"gateway.limit_alert_resolved",
					},
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	base := time.Now().UTC()
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, base.Add(-30*time.Second))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, base.Add(-20*time.Second))
	gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, base.Add(-10*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	api.reconcileGatewayLimitAlertNotifications(base)
	if len(received) != 1 || received[0].Event != "gateway.limit_alert_opened" || strings.TrimSpace(received[0].IncidentID) == "" || received[0].Severity != "elevated" {
		t.Fatalf("expected opened limit incident event, got %+v", received)
	}
	incidentID := received[0].IncidentID

	for i := 0; i < 9; i++ {
		gw.RecordRouteLimitHitForTest(route, "concurrency_queue_full", "jwt_sub", 0, base.Add(90*time.Second))
	}
	api.reconcileGatewayLimitAlertNotifications(base.Add(2 * time.Minute))
	if len(received) != 2 || received[1].Event != "gateway.limit_alert_stage_changed" || received[1].Previous != "elevated" || received[1].Severity != "critical" || received[1].IncidentID != incidentID {
		t.Fatalf("expected limit alert stage change for same incident, got %+v", received)
	}

	api.reconcileGatewayLimitAlertNotifications(base.Add(10 * time.Minute))
	if len(received) != 3 || received[2].Event != "gateway.limit_alert_resolved" || received[2].IncidentID != incidentID {
		t.Fatalf("expected resolved limit incident event, got %+v", received)
	}
}

func TestReconcileGatewayLimitAlertNotificationsSplitsBucketScopedIncidents(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	type webhookRecord struct {
		Event      string
		IncidentID string
		BucketID   string
	}
	received := make([]webhookRecord, 0, 8)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		received = append(received, webhookRecord{
			Event:      strings.TrimSpace(fmt.Sprint(payload["event"])),
			IncidentID: strings.TrimSpace(fmt.Sprint(data["incident_id"])),
			BucketID:   strings.TrimSpace(fmt.Sprint(data["bucket_id"])),
		})
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					ConcurrencyLimitPolicy: &config.ConcurrencyLimitPolicyConfig{
						MaxInFlight: 4,
						KeyBy:       "jwt_sub",
					},
					LimitAlertPolicy: &config.RouteLimitAlertPolicyConfig{
						MinCount: 2,
						GroupBy:  "bucket",
					},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
		Security: config.SecurityConfig{
			MutationPolicy: config.MutationPolicy{
				LimitAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled:     true,
					Interval:    "1m",
					Window:      "5m",
					MinCount:    2,
					MinSeverity: "warning",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:    server.URL,
					Events: []string{"gateway.limit_alert_opened"},
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	base := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "tenant-a", 0, base.Add(-30*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "tenant-a", 0, base.Add(-20*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "tenant-b", 0, base.Add(-15*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "tenant-b", 0, base.Add(-10*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	api.reconcileGatewayLimitAlertNotifications(base)
	if len(received) != 2 {
		t.Fatalf("expected two opened limit incidents, got %+v", received)
	}
	if received[0].Event != "gateway.limit_alert_opened" || received[1].Event != "gateway.limit_alert_opened" {
		t.Fatalf("expected opened events, got %+v", received)
	}
	if received[0].IncidentID == "" || received[1].IncidentID == "" || received[0].IncidentID == received[1].IncidentID {
		t.Fatalf("expected distinct incident ids, got %+v", received)
	}
	if received[0].BucketID == "" || received[1].BucketID == "" || received[0].BucketID == received[1].BucketID {
		t.Fatalf("expected distinct bucket ids, got %+v", received)
	}
}

func TestReconcileGatewayLimitClassAlertNotificationsAutoEmitsAndHonorsInterval(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	receivedEvents := make([]string, 0, 4)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		receivedEvents = append(receivedEvents, fmt.Sprint(payload["event"]))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
				},
			},
			MutationPolicy: config.MutationPolicy{
				LimitClassAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled:                 true,
					Interval:                "1m",
					MinNotificationInterval: "1m",
					OnlyOnChange:            true,
					Window:                  "5m",
					MinCount:                3,
					MinSeverity:             "warning",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:    server.URL,
					Events: []string{"gateway.limit_class_alert_digest", "gateway.limit_class_alert"},
				},
			},
		},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	base := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, base.Add(-30*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-b", 0, base.Add(-20*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-c", 0, base.Add(-10*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-class-alerts/notify?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.notifyGatewayLimitClassAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200 from notify-limit-class-alerts, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(receivedEvents) != 2 {
		t.Fatalf("expected digest plus one class alert on first reconcile, got %d (%v)", len(receivedEvents), receivedEvents)
	}

	api.queueDigestNotifyMu.Lock()
	api.lastLimitClassAlertNotificationAt = base
	api.queueDigestNotifyMu.Unlock()
	api.reconcileGatewayLimitClassAlertNotifications(base.Add(30 * time.Second))
	if len(receivedEvents) != 2 {
		t.Fatalf("expected min interval to suppress duplicate class notifications, got %d (%v)", len(receivedEvents), receivedEvents)
	}
}

func TestReconcileGatewayLimitClassAlertNotificationsHonorsDetailedMinBucketClassPriority(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	type receivedEvent struct {
		Event                string
		Count                int
		SummarizedCount      int
		SummarizedByClassLen int
		TopSummarizedClass   string
	}
	received := make([]receivedEvent, 0, 8)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		count := 0
		if alerts, ok := data["alerts"].([]interface{}); ok {
			count = len(alerts)
		}
		summarizedCount := 0
		if value, ok := data["summarized_class_alert_count"]; ok {
			summarizedCount = intValue(value)
		}
		summarizedByClassLen := 0
		topSummarizedClass := ""
		if summarized, ok := data["summarized_class_alerts_by_class"].([]interface{}); ok {
			summarizedByClassLen = len(summarized)
			if len(summarized) > 0 {
				if entry, ok := summarized[0].(map[string]interface{}); ok {
					topSummarizedClass = strings.TrimSpace(fmt.Sprint(entry["bucket_class"]))
				}
			}
		}
		received = append(received, receivedEvent{
			Event:                strings.TrimSpace(fmt.Sprint(payload["event"])),
			Count:                count,
			SummarizedCount:      summarizedCount,
			SummarizedByClassLen: summarizedByClassLen,
			TopSummarizedClass:   topSummarizedClass,
		})
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
					Priority:    10,
				},
				"standard-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^std-",
					Priority:    1,
				},
			},
			MutationPolicy: config.MutationPolicy{
				LimitClassAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled:                        true,
					Interval:                       "1m",
					MinNotificationInterval:        "1m",
					Window:                         "5m",
					MinCount:                       3,
					MinSeverity:                    "warning",
					DetailedMinBucketClassPriority: 5,
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:    server.URL,
					Events: []string{"gateway.limit_class_alert_digest", "gateway.limit_class_alert"},
				},
			},
		},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	base := time.Now().UTC()
	for _, bucket := range []string{"vip-a", "vip-b", "vip-c"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, base.Add(-20*time.Second))
	}
	for _, bucket := range []string{"std-a", "std-b", "std-c"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, base.Add(-10*time.Second))
	}

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	api.reconcileGatewayLimitClassAlertNotifications(base)
	if len(received) != 3 {
		t.Fatalf("expected digest plus two class alerts, got %d (%+v)", len(received), received)
	}
	digest := received[0]
	if digest.Event != "gateway.limit_class_alert_digest" || digest.Count != 1 || digest.SummarizedCount != 1 || digest.SummarizedByClassLen != 1 || digest.TopSummarizedClass != "standard-jwt" {
		t.Fatalf("expected digest to keep one detailed class alert and summarize one lower-priority class, got %+v", digest)
	}
}

func TestReconcileGatewayLimitClassAlertNotificationsHonorsDetailedMaxBucketClasses(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	type receivedEvent struct {
		Event                string
		Count                int
		SummarizedCount      int
		SummarizedByClassLen int
		TopSummarizedClass   string
	}
	received := make([]receivedEvent, 0, 8)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		count := 0
		if alerts, ok := data["alerts"].([]interface{}); ok {
			count = len(alerts)
		}
		summarizedCount := 0
		if value, ok := data["summarized_class_alert_count"]; ok {
			summarizedCount = intValue(value)
		}
		summarizedByClassLen := 0
		topSummarizedClass := ""
		if summarized, ok := data["summarized_class_alerts_by_class"].([]interface{}); ok {
			summarizedByClassLen = len(summarized)
			if len(summarized) > 0 {
				if entry, ok := summarized[0].(map[string]interface{}); ok {
					topSummarizedClass = strings.TrimSpace(fmt.Sprint(entry["bucket_class"]))
				}
			}
		}
		received = append(received, receivedEvent{
			Event:                strings.TrimSpace(fmt.Sprint(payload["event"])),
			Count:                count,
			SummarizedCount:      summarizedCount,
			SummarizedByClassLen: summarizedByClassLen,
			TopSummarizedClass:   topSummarizedClass,
		})
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
					Priority:    10,
				},
				"gold-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^gold-",
					Priority:    7,
				},
			},
			MutationPolicy: config.MutationPolicy{
				LimitClassAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled:                        true,
					Interval:                       "1m",
					MinNotificationInterval:        "1m",
					Window:                         "5m",
					MinCount:                       3,
					MinSeverity:                    "warning",
					DetailedMinBucketClassPriority: 5,
					DetailedMaxBucketClasses:       1,
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:    server.URL,
					Events: []string{"gateway.limit_class_alert_digest", "gateway.limit_class_alert"},
				},
			},
		},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	base := time.Now().UTC()
	for _, bucket := range []string{"vip-a", "vip-b", "vip-c"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, base.Add(-20*time.Second))
	}
	for _, bucket := range []string{"gold-a", "gold-b", "gold-c"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, base.Add(-10*time.Second))
	}

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	api.reconcileGatewayLimitClassAlertNotifications(base)
	if len(received) != 3 {
		t.Fatalf("expected digest plus two class alerts, got %d (%+v)", len(received), received)
	}
	digest := received[0]
	if digest.Event != "gateway.limit_class_alert_digest" || digest.Count != 1 || digest.SummarizedCount != 1 || digest.SummarizedByClassLen != 1 || digest.TopSummarizedClass != "gold-jwt" {
		t.Fatalf("expected digest quota to keep only the top class detailed and summarize the next class, got %+v", digest)
	}
}

func TestNotifyGatewayLimitClassAlertsShapesDigestPerWebhookBudget(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	type digestView struct {
		Count           int
		SummarizedCount int
	}
	views := make([]digestView, 0, 2)
	serverA := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		if strings.TrimSpace(fmt.Sprint(payload["event"])) == "gateway.limit_class_alert_digest" {
			data, _ := payload["data"].(map[string]interface{})
			count := 0
			if alerts, ok := data["alerts"].([]interface{}); ok {
				count = len(alerts)
			}
			views = append(views, digestView{
				Count:           count,
				SummarizedCount: intValue(data["summarized_class_alert_count"]),
			})
		}
		w.WriteHeader(http.StatusOK)
	})
	defer serverA.Close()
	serverB := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		if strings.TrimSpace(fmt.Sprint(payload["event"])) == "gateway.limit_class_alert_digest" {
			data, _ := payload["data"].(map[string]interface{})
			count := 0
			if alerts, ok := data["alerts"].([]interface{}); ok {
				count = len(alerts)
			}
			views = append(views, digestView{
				Count:           count,
				SummarizedCount: intValue(data["summarized_class_alert_count"]),
			})
		}
		w.WriteHeader(http.StatusOK)
	})
	defer serverB.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt":  {KeyType: "jwt_sub", BucketRegex: "^vip-", Priority: 10},
				"gold-jwt": {KeyType: "jwt_sub", BucketRegex: "^gold-", Priority: 7},
			},
			LimitAlertProfiles: map[string]config.LimitAlertRecipientProfile{
				"top-one": {LimitClassDigestMaxBucketClasses: 1},
				"top-two": {LimitClassDigestMaxBucketClasses: 2},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{URL: serverA.URL, Events: []string{"gateway.limit_class_alert_digest"}, LimitAlertProfile: "top-one"},
				{URL: serverB.URL, Events: []string{"gateway.limit_class_alert_digest"}, LimitAlertProfile: "top-two"},
			},
		},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	for _, bucket := range []string{"vip-a", "vip-b", "vip-c"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, now.Add(-20*time.Second))
	}
	for _, bucket := range []string{"gold-a", "gold-b", "gold-c"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, now.Add(-10*time.Second))
	}

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-class-alerts/notify?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.notifyGatewayLimitClassAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(views) != 2 {
		t.Fatalf("expected two per-webhook digest views, got %d (%+v)", len(views), views)
	}
	if views[0].Count != 1 || views[0].SummarizedCount != 1 {
		t.Fatalf("expected top-one receiver to get one detailed class and one summarized class, got %+v", views[0])
	}
	if views[1].Count != 2 || views[1].SummarizedCount != 0 {
		t.Fatalf("expected top-two receiver to get both detailed classes, got %+v", views[1])
	}
}

func TestNotifyGatewayLimitClassAlertsShapesDigestPerWebhookSeverity(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	type digestView struct {
		Count           int
		SummarizedCount int
	}
	views := make([]digestView, 0, 2)
	serverA := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		if strings.TrimSpace(fmt.Sprint(payload["event"])) == "gateway.limit_class_alert_digest" {
			data, _ := payload["data"].(map[string]interface{})
			count := 0
			if alerts, ok := data["alerts"].([]interface{}); ok {
				count = len(alerts)
			}
			views = append(views, digestView{
				Count:           count,
				SummarizedCount: intValue(data["summarized_class_alert_count"]),
			})
		}
		w.WriteHeader(http.StatusOK)
	})
	defer serverA.Close()
	serverB := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		if strings.TrimSpace(fmt.Sprint(payload["event"])) == "gateway.limit_class_alert_digest" {
			data, _ := payload["data"].(map[string]interface{})
			count := 0
			if alerts, ok := data["alerts"].([]interface{}); ok {
				count = len(alerts)
			}
			views = append(views, digestView{
				Count:           count,
				SummarizedCount: intValue(data["summarized_class_alert_count"]),
			})
		}
		w.WriteHeader(http.StatusOK)
	})
	defer serverB.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt":  {KeyType: "jwt_sub", BucketRegex: "^vip-", Priority: 10},
				"gold-jwt": {KeyType: "jwt_sub", BucketRegex: "^gold-", Priority: 7},
			},
			LimitAlertProfiles: map[string]config.LimitAlertRecipientProfile{
				"critical-only": {LimitClassDigestMinSeverity: "critical"},
				"warning-plus":  {LimitClassDigestMinSeverity: "warning"},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{URL: serverA.URL, Events: []string{"gateway.limit_class_alert_digest"}, LimitAlertProfile: "critical-only"},
				{URL: serverB.URL, Events: []string{"gateway.limit_class_alert_digest"}, LimitAlertProfile: "warning-plus"},
			},
		},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	for _, bucket := range []string{"vip-a", "vip-b", "vip-c", "vip-d", "vip-e", "vip-f", "vip-g", "vip-h", "vip-i", "vip-j", "vip-k", "vip-l"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, now.Add(-20*time.Second))
	}
	for _, bucket := range []string{"gold-a", "gold-b", "gold-c"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, now.Add(-10*time.Second))
	}

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-class-alerts/notify?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.notifyGatewayLimitClassAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(views) != 2 {
		t.Fatalf("expected two per-webhook severity-shaped digest views, got %d (%+v)", len(views), views)
	}
	if views[0].Count != 1 || views[0].SummarizedCount != 1 {
		t.Fatalf("expected critical-only receiver to keep only the critical class detailed, got %+v", views[0])
	}
	if views[1].Count != 2 || views[1].SummarizedCount != 0 {
		t.Fatalf("expected warning-plus receiver to keep both classes detailed, got %+v", views[1])
	}
}

func TestReconcileGatewayLimitClassAlertNotificationsEmitsLifecycleEvents(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	type webhookRecord struct {
		Event      string
		IncidentID string
		Severity   string
		Previous   string
	}
	received := make([]webhookRecord, 0, 8)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		received = append(received, webhookRecord{
			Event:      strings.TrimSpace(fmt.Sprint(payload["event"])),
			IncidentID: strings.TrimSpace(fmt.Sprint(data["incident_id"])),
			Severity:   strings.TrimSpace(fmt.Sprint(data["severity"])),
			Previous:   strings.TrimSpace(fmt.Sprint(data["previous_severity"])),
		})
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
				},
			},
			MutationPolicy: config.MutationPolicy{
				LimitClassAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled:     true,
					Interval:    "1m",
					Window:      "5m",
					MinCount:    3,
					MinSeverity: "warning",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL: server.URL,
					Events: []string{
						"gateway.limit_class_alert_opened",
						"gateway.limit_class_alert_stage_changed",
						"gateway.limit_class_alert_resolved",
					},
				},
			},
		},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	base := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, base.Add(-30*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-b", 0, base.Add(-20*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-c", 0, base.Add(-10*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	api.reconcileGatewayLimitClassAlertNotifications(base)
	if len(received) != 1 || received[0].Event != "gateway.limit_class_alert_opened" || strings.TrimSpace(received[0].IncidentID) == "" || received[0].Severity != "elevated" {
		t.Fatalf("expected opened limit class incident event, got %+v", received)
	}
	incidentID := received[0].IncidentID

	for i := 0; i < 9; i++ {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-z", 0, base.Add(90*time.Second))
	}
	api.reconcileGatewayLimitClassAlertNotifications(base.Add(2 * time.Minute))
	if len(received) != 2 || received[1].Event != "gateway.limit_class_alert_stage_changed" || received[1].Previous != "elevated" || received[1].Severity != "critical" || received[1].IncidentID != incidentID {
		t.Fatalf("expected limit class alert stage change for same incident, got %+v", received)
	}

	api.reconcileGatewayLimitClassAlertNotifications(base.Add(10 * time.Minute))
	if len(received) != 3 || received[2].Event != "gateway.limit_class_alert_resolved" || received[2].IncidentID != incidentID {
		t.Fatalf("expected resolved limit class incident event, got %+v", received)
	}
}

func TestNotifyGatewayLimitClassAlertsHonorsWebhookClassFiltersAndCooldown(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	received := make([]string, 0, 6)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		received = append(received, strings.TrimSpace(fmt.Sprint(payload["event"]))+":"+strings.TrimSpace(fmt.Sprint(data["severity"]))+":"+strings.TrimSpace(fmt.Sprint(data["bucket_class"])))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:                     server.URL,
					Events:                  []string{"gateway.limit_class_alert"},
					MinLimitAlertSeverity:   "elevated",
					LimitAlertBucketClasses: []string{"vip-jwt"},
					LimitAlertCooldown:      "30m",
				},
			},
		},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, now.Add(-4*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-b", 0, now.Add(-3*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-c", 0, now.Add(-2*time.Minute))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-class-alerts/notify?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.notifyGatewayLimitClassAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 1 || received[0] != "gateway.limit_class_alert:elevated:vip-jwt" {
		t.Fatalf("expected one filtered class alert delivery, got %v", received)
	}

	resp = httptest.NewRecorder()
	api.notifyGatewayLimitClassAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200 on repeat notify, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 1 {
		t.Fatalf("expected cooldown to suppress duplicate class alert, got %v", received)
	}

	for i := 0; i < 9; i++ {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-z", 0, now.Add(-30*time.Second))
	}
	resp = httptest.NewRecorder()
	api.notifyGatewayLimitClassAlerts(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200 on escalated notify, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 2 || received[1] != "gateway.limit_class_alert:critical:vip-jwt" {
		t.Fatalf("expected critical class alert to break cooldown, got %v", received)
	}
}

func TestNotifyGatewayLimitClassAlertsHonorsWebhookClassPriorityFloor(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	received := make([]string, 0, 6)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		received = append(received,
			strings.TrimSpace(fmt.Sprint(payload["event"]))+":"+
				strings.TrimSpace(fmt.Sprint(data["bucket_class"]))+":"+
				strings.TrimSpace(fmt.Sprint(data["bucket_class_priority"])))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Security: config.SecurityConfig{
			LimitAlertBucketClasses: map[string]config.LimitAlertBucketClassConfig{
				"vip-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^vip-",
					Priority:    10,
				},
				"standard-jwt": {
					KeyType:     "jwt_sub",
					BucketRegex: "^std-",
					Priority:    1,
				},
			},
			LimitAlertProfiles: map[string]config.LimitAlertRecipientProfile{
				"high-priority-only": {
					MinLimitAlertBucketClassPriority: 5,
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:               server.URL,
					Events:            []string{"gateway.limit_class_alert"},
					LimitAlertProfile: "high-priority-only",
				},
			},
		},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	for _, bucket := range []string{"vip-a", "vip-b", "vip-c"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, now.Add(-2*time.Minute))
	}
	for _, bucket := range []string{"std-a", "std-b", "std-c"} {
		gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", bucket, 0, now.Add(-90*time.Second))
	}

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/gateway/limit-class-alerts/notify?window=5m&min_count=3", nil)
	resp := httptest.NewRecorder()
	api.notifyGatewayLimitClassAlerts(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	if len(received) != 1 || received[0] != "gateway.limit_class_alert:vip-jwt:10" {
		t.Fatalf("expected only high-priority class alert delivery, got %v", received)
	}
}

func TestReconcileGatewayPolicyAlertNotificationsAutoEmitsAndHonorsInterval(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	receivedEvents := make([]string, 0, 8)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		receivedEvents = append(receivedEvents, fmt.Sprint(payload["event"]))
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
		Security: config.SecurityConfig{
			MutationPolicy: config.MutationPolicy{
				PolicyAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled:     true,
					Interval:    "1m",
					Window:      "5m",
					MinCount:    3,
					MinSeverity: "warning",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL:    server.URL,
					Events: []string{"gateway.policy_alert_digest", "gateway.policy_alert_opened"},
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	routes := cfg.GetAllRoutesFromServices(logging.NewLogger(false))
	base := time.Now().UTC()
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", base.Add(-30*time.Second))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", base.Add(-20*time.Second))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", base.Add(-10*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	api.reconcileGatewayPolicyAlertNotifications(base)
	if len(receivedEvents) != 2 {
		t.Fatalf("expected initial digest+opened webhook events, got %d (%v)", len(receivedEvents), receivedEvents)
	}

	api.reconcileGatewayPolicyAlertNotifications(base.Add(30 * time.Second))
	if len(receivedEvents) != 2 {
		t.Fatalf("expected interval gate to suppress early re-notify, got %d (%v)", len(receivedEvents), receivedEvents)
	}
}

func TestReconcileGatewayPolicyAlertNotificationsEmitsLifecycleEvents(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(wd)
	}()

	type webhookRecord struct {
		Event      string
		IncidentID string
		Severity   string
		Previous   string
	}
	received := make([]webhookRecord, 0, 8)
	server := newNotificationTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode webhook payload: %v", err)
		}
		data, _ := payload["data"].(map[string]interface{})
		received = append(received, webhookRecord{
			Event:      strings.TrimSpace(fmt.Sprint(payload["event"])),
			IncidentID: strings.TrimSpace(fmt.Sprint(data["incident_id"])),
			Severity:   strings.TrimSpace(fmt.Sprint(data["severity"])),
			Previous:   strings.TrimSpace(fmt.Sprint(data["previous_severity"])),
		})
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "agent",
				Host: "http://agent-default:8080",
				Routes: []config.RouterConfig{{
					Path:    "/ai/chat",
					Methods: []string{"POST"},
					Backends: []config.Backend{
						{URLPattern: "/"},
					},
				}},
			}},
		}},
		Security: config.SecurityConfig{
			MutationPolicy: config.MutationPolicy{
				PolicyAlertNotifications: config.PolicyAlertNotificationPolicy{
					Enabled:     true,
					Interval:    "1m",
					Window:      "5m",
					MinCount:    3,
					MinSeverity: "warning",
				},
			},
			NotificationWebhooks: []config.NotificationWebhook{
				{
					URL: server.URL,
					Events: []string{
						"gateway.policy_alert_opened",
						"gateway.policy_alert_stage_changed",
						"gateway.policy_alert_resolved",
					},
				},
			},
		},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	routes := cfg.GetAllRoutesFromServices(logging.NewLogger(false))
	base := time.Now().UTC()
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", base.Add(-30*time.Second))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", base.Add(-20*time.Second))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", base.Add(-10*time.Second))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	api.reconcileGatewayPolicyAlertNotifications(base)
	if len(received) != 1 || received[0].Event != "gateway.policy_alert_opened" || strings.TrimSpace(received[0].IncidentID) == "" || received[0].Severity != "warning" {
		t.Fatalf("expected opened incident event, got %+v", received)
	}
	incidentID := received[0].IncidentID

	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", time.Now().UTC())
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", time.Now().UTC())
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", time.Now().UTC())
	api.reconcileGatewayPolicyAlertNotifications(base.Add(2 * time.Minute))
	if len(received) != 2 || received[1].Event != "gateway.policy_alert_stage_changed" || received[1].Previous != "warning" || received[1].Severity != "elevated" || received[1].IncidentID != incidentID {
		t.Fatalf("expected stage change for same incident, got %+v", received)
	}

	api.reconcileGatewayPolicyAlertNotifications(base.Add(10 * time.Minute))
	if len(received) != 3 || received[2].Event != "gateway.policy_alert_resolved" || received[2].IncidentID != incidentID {
		t.Fatalf("expected resolved incident event, got %+v", received)
	}
}
