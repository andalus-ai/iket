package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bhangun/iket/pkg/config"
	"github.com/bhangun/iket/pkg/logging"
)

func TestLegacyDetailedLimitTelemetryEndpointsReportUnavailableCapability(t *testing.T) {
	gateway := newRuntimeManagementTestGateway(t, &config.Config{Server: config.ServerConfig{Port: 8080}})
	api := NewManagementAPI(gateway, logging.NewLogger(false), nil)
	tests := []struct {
		name string
		handler http.HandlerFunc
	}{
		{name: "limit hits", handler: api.getGatewayLimitHits},
		{name: "limit buckets", handler: api.getGatewayLimitBuckets},
		{name: "limit classes", handler: api.getGatewayLimitClasses},
		{name: "limit alerts", handler: api.getGatewayLimitAlerts},
		{name: "limit class alerts", handler: api.getGatewayLimitClassAlerts},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			tc.handler(rec, req)
			if rec.Code != http.StatusNotImplemented {
				t.Fatalf("expected 501 for unavailable legacy aggregation, got %d: %s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), "rate-limit telemetry is not available in the phase-based runtime") {
				t.Fatalf("expected explicit capability message, got %q", rec.Body.String())
			}
		})
	}
}
