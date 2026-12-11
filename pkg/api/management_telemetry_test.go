package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"github.com/bhangun/iket/pkg/config"
	gatewaypkg "github.com/bhangun/iket/pkg/core/gateway"
	"github.com/bhangun/iket/pkg/logging"
)

func TestGetGatewayLimitHitsReturnsAggregatedCounters(t *testing.T) {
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
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{Config: cfg, Logger: logging.NewLogger(false)}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	gw.RecordRouteLimitHit(route, "rate_limit", "header")
	gw.RecordRouteLimitHit(route, "concurrency_limit", "jwt_sub")
	gw.RecordRouteLimitHitWithWait(route, "concurrency_queued", "jwt_sub", 120*time.Millisecond)
	gw.RecordRouteLimitHit(route, "concurrency_queue_full", "jwt_sub")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/limit-hits?window=5m", nil)
	resp := httptest.NewRecorder()
	api.getGatewayLimitHits(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Total int `json:"total"`
		Types []struct {
			Type  string `json:"type"`
			Count int    `json:"count"`
		} `json:"types"`
		Routes []struct {
			RoutePath           string         `json:"route_path"`
			ByType              map[string]int `json:"by_type"`
			QueuedAdmissions    int            `json:"queued_admissions"`
			QueueFullRejections int            `json:"queue_full_rejections"`
			AverageQueueWaitMs  int64          `json:"average_queue_wait_ms"`
			MaxQueueWaitMs      int64          `json:"max_queue_wait_ms"`
		} `json:"routes"`
		RecentWindow struct {
			Total int `json:"total"`
		} `json:"recent_window"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Total != 4 || payload.RecentWindow.Total != 4 {
		t.Fatalf("expected total 2 in both lifetime and recent window, got %+v", payload)
	}
	if len(payload.Types) != 4 {
		t.Fatalf("expected four type summaries, got %+v", payload.Types)
	}
	if len(payload.Routes) != 1 || payload.Routes[0].RoutePath != "/ai/chat" {
		t.Fatalf("unexpected route summaries: %+v", payload.Routes)
	}
	if payload.Routes[0].ByType["rate_limit"] != 1 || payload.Routes[0].ByType["concurrency_limit"] != 1 || payload.Routes[0].ByType["concurrency_queued"] != 1 || payload.Routes[0].ByType["concurrency_queue_full"] != 1 {
		t.Fatalf("unexpected route type counters: %+v", payload.Routes[0].ByType)
	}
	if payload.Routes[0].QueuedAdmissions != 1 || payload.Routes[0].QueueFullRejections != 1 {
		t.Fatalf("unexpected queue counters: %+v", payload.Routes[0])
	}
	if payload.Routes[0].AverageQueueWaitMs < 100 || payload.Routes[0].MaxQueueWaitMs < payload.Routes[0].AverageQueueWaitMs {
		t.Fatalf("unexpected queue wait metrics: %+v", payload.Routes[0])
	}
}

func TestGetGatewayLimitBucketsReturnsRecentBucketPressure(t *testing.T) {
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
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, now.Add(-90*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queued", "jwt_sub", "vip-a", 120*time.Millisecond, now.Add(-75*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "rate_limit", "header", "x-agent-session:tenant-b", 0, now.Add(-30*time.Second))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/limit-buckets?window=5m&min_count=1", nil)
	resp := httptest.NewRecorder()
	api.getGatewayLimitBuckets(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Window       string `json:"window"`
		MinCount     int    `json:"min_count"`
		TotalBuckets int    `json:"total_buckets"`
		TopBucketID  string `json:"top_bucket_id"`
		Entries      []struct {
			RoutePath           string `json:"route_path"`
			LimitType           string `json:"limit_type"`
			KeyType             string `json:"key_type"`
			BucketID            string `json:"bucket_id"`
			Count               int    `json:"count"`
			QueuedAdmissions    int    `json:"queued_admissions"`
			QueueFullRejections int    `json:"queue_full_rejections"`
			AverageQueueWaitMs  int64  `json:"average_queue_wait_ms"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Window != "5m" || payload.MinCount != 1 || payload.TotalBuckets != 3 {
		t.Fatalf("unexpected bucket summary header: %+v", payload)
	}
	if len(payload.Entries) != 3 || payload.TopBucketID == "" {
		t.Fatalf("expected three bucket entries with top bucket id, got %+v", payload)
	}
	if payload.Entries[0].BucketID == "" || payload.Entries[0].KeyType != "jwt_sub" || payload.Entries[0].Count != 2 || payload.Entries[0].QueueFullRejections != 2 {
		t.Fatalf("unexpected top bucket entry: %+v", payload.Entries[0])
	}
	if payload.Entries[1].LimitType != "concurrency_queued" || payload.Entries[1].QueuedAdmissions != 1 || payload.Entries[1].AverageQueueWaitMs < 100 {
		t.Fatalf("unexpected queued bucket entry: %+v", payload.Entries[1])
	}
}

func TestGetGatewayLimitClassesReturnsRecentClassPressure(t *testing.T) {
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
					Enabled:  true,
					Window:   "5m",
					MinCount: 3,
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
	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	route := cfg.Services[0].Services[0].Routes[0]
	route.ServiceName = "agent"
	now := time.Now().UTC()
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-a", 0, now.Add(-2*time.Minute))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queue_full", "jwt_sub", "vip-b", 0, now.Add(-90*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "concurrency_queued", "jwt_sub", "vip-a", 120*time.Millisecond, now.Add(-75*time.Second))
	gw.RecordRouteLimitHitForBucketTest(route, "rate_limit", "api_key", "tenant-c", 0, now.Add(-30*time.Second))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/limit-classes?window=5m&min_count=1", nil)
	resp := httptest.NewRecorder()
	api.getGatewayLimitClasses(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Window         string `json:"window"`
		MinCount       int    `json:"min_count"`
		TotalClasses   int    `json:"total_classes"`
		TopBucketClass string `json:"top_bucket_class"`
		Entries        []struct {
			RoutePath           string `json:"route_path"`
			LimitType           string `json:"limit_type"`
			KeyType             string `json:"key_type"`
			BucketClass         string `json:"bucket_class"`
			Count               int    `json:"count"`
			QueuedAdmissions    int    `json:"queued_admissions"`
			QueueFullRejections int    `json:"queue_full_rejections"`
			AverageQueueWaitMs  int64  `json:"average_queue_wait_ms"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Window != "5m" || payload.MinCount != 1 || payload.TotalClasses != 2 || payload.TopBucketClass != "vip-jwt" {
		t.Fatalf("unexpected class summary header: %+v", payload)
	}
	if len(payload.Entries) != 2 {
		t.Fatalf("expected two class entries, got %+v", payload.Entries)
	}
	if payload.Entries[0].BucketClass != "vip-jwt" || payload.Entries[0].Count != 2 || payload.Entries[0].QueueFullRejections != 2 {
		t.Fatalf("unexpected top class entry: %+v", payload.Entries[0])
	}
	if payload.Entries[1].LimitType != "concurrency_queued" || payload.Entries[1].QueuedAdmissions != 1 || payload.Entries[1].AverageQueueWaitMs < 100 {
		t.Fatalf("unexpected queued class entry: %+v", payload.Entries[1])
	}
}

func TestGetGatewayPolicyHitsReturnsAggregatedCounters(t *testing.T) {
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
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", now.Add(-2*time.Minute))
	gw.RecordPolicyHitForTest(routes[0], "request_content_policy", now.Add(-30*time.Second))
	gw.RecordPolicyHitForTest(routes[1], "tool_allowlist", now.Add(-2*time.Hour))

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/policy-hits?window=5m", nil)
	resp := httptest.NewRecorder()
	api.getGatewayPolicyHits(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Total   int `json:"total"`
		Reasons []struct {
			Reason string `json:"reason"`
			Count  int    `json:"count"`
		} `json:"reasons"`
		Routes []struct {
			ServiceName string         `json:"service_name"`
			RoutePath   string         `json:"route_path"`
			Total       int            `json:"total"`
			ByReason    map[string]int `json:"by_reason"`
		} `json:"routes"`
		RecentWindow struct {
			Window        string `json:"window"`
			WindowSeconds int64  `json:"window_seconds"`
			Total         int    `json:"total"`
			TopReason     string `json:"top_reason"`
			TopRoutePath  string `json:"top_route_path"`
			Routes        []struct {
				RoutePath string `json:"route_path"`
				Total     int    `json:"total"`
			} `json:"routes"`
		} `json:"recent_window"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Total != 3 {
		t.Fatalf("expected total 3, got %+v", payload)
	}
	if len(payload.Reasons) != 2 || payload.Reasons[0].Reason != "request_content_policy" || payload.Reasons[0].Count != 2 {
		t.Fatalf("unexpected reason payload: %+v", payload.Reasons)
	}
	if len(payload.Routes) != 2 || payload.Routes[0].RoutePath != "/ai/chat" || payload.Routes[0].ByReason["request_content_policy"] != 2 {
		t.Fatalf("unexpected route payload: %+v", payload.Routes)
	}
	if payload.RecentWindow.Window != "5m" || payload.RecentWindow.Total != 2 || payload.RecentWindow.TopReason != "request_content_policy" || payload.RecentWindow.TopRoutePath != "/ai/chat" {
		t.Fatalf("unexpected recent window payload: %+v", payload.RecentWindow)
	}
}
