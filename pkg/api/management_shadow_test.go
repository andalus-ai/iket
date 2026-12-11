package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"github.com/bhangun/iket/pkg/config"
	gatewaypkg "github.com/bhangun/iket/pkg/core/gateway"
	"github.com/bhangun/iket/pkg/logging"
)

func TestGetGatewayShadowReportReturnsRouteSummaries(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "identity",
				Host: "http://identity-default:8080",
				Routes: []config.RouterConfig{{
					Path:                 "/auth/{rest:.*}",
					Methods:              []string{"GET"},
					ShadowTrafficPercent: 100,
					Backends: []config.Backend{{
						URLPattern: "/v1/{rest:.*}",
						Host:       "http://identity-v1:8080",
					}},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{
		Config: cfg,
		Logger: logging.NewLogger(false),
	}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.GetAllRoutesFromServices(logging.NewLogger(false))[0]
	backend := route.Backends[0]
	destination := strings.TrimSpace(backend.Host)
	gw.RecordBackendSuccessForTest(route, backend, destination, http.StatusOK, 100*time.Millisecond, time.Now().UTC())
	gw.RecordShadowResultForTest(route, backend, destination, http.StatusOK, 140*time.Millisecond, nil)

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/shadow-report", nil)
	resp := httptest.NewRecorder()

	api.getGatewayShadowReport(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	var payload struct {
		Routes []struct {
			ServiceName    string `json:"service_name"`
			RoutePath      string `json:"route_path"`
			ShadowRequests int    `json:"shadow_requests"`
		} `json:"routes"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Total != 1 || len(payload.Routes) != 1 {
		t.Fatalf("expected one shadow route summary, got %+v", payload)
	}
	if payload.Routes[0].ServiceName != "identity" || payload.Routes[0].ShadowRequests != 1 {
		t.Fatalf("unexpected shadow report payload: %+v", payload.Routes[0])
	}
}

func TestGetGatewayShadowEvaluationReturnsThresholdResults(t *testing.T) {
	cfg := &config.Config{
		Server: config.ServerConfig{Port: 8080},
		Services: []config.ServiceConfig{{
			Version: 1,
			Services: []config.Service{{
				Name: "identity",
				Host: "http://identity-default:8080",
				Routes: []config.RouterConfig{{
					Path:                  "/auth/{rest:.*}",
					Methods:               []string{"GET"},
					ShadowTrafficPercent:  100,
					ShadowMinRequests:     1,
					ShadowMaxLatencyDelta: "10ms",
					Backends: []config.Backend{{
						URLPattern: "/v1/{rest:.*}",
						Host:       "http://identity-v1:8080",
					}},
				}},
			}},
		}},
	}
	gw, err := gatewaypkg.NewGateway(gatewaypkg.Dependencies{
		Config: cfg,
		Logger: logging.NewLogger(false),
	}, "test")
	if err != nil {
		t.Fatalf("failed to create gateway: %v", err)
	}
	route := cfg.GetAllRoutesFromServices(logging.NewLogger(false))[0]
	backend := route.Backends[0]
	destination := strings.TrimSpace(backend.Host)
	gw.RecordBackendSuccessForTest(route, backend, destination, http.StatusOK, 100*time.Millisecond, time.Now().UTC())
	gw.RecordShadowResultForTest(route, backend, destination, http.StatusOK, 140*time.Millisecond, nil)

	api := NewManagementAPI(gw, logging.NewLogger(false), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/shadow-evaluate", nil)
	resp := httptest.NewRecorder()

	api.getGatewayShadowEvaluation(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	var payload struct {
		Total      int  `json:"total"`
		Failed     int  `json:"failed"`
		WithPolicy int  `json:"with_policy"`
		AllHealthy bool `json:"all_healthy"`
		Routes     []struct {
			ServiceName      string   `json:"service_name"`
			PolicyConfigured bool     `json:"policy_configured"`
			Healthy          bool     `json:"healthy"`
			Reasons          []string `json:"reasons"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if payload.Total != 1 || payload.WithPolicy != 1 || payload.Failed != 1 || payload.AllHealthy {
		t.Fatalf("unexpected shadow evaluation payload: %+v", payload)
	}
	if payload.Routes[0].ServiceName != "identity" || payload.Routes[0].Healthy || !payload.Routes[0].PolicyConfigured {
		t.Fatalf("unexpected route evaluation: %+v", payload.Routes[0])
	}
}
