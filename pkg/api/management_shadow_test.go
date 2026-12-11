package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bhangun/iket/pkg/config"
	"github.com/bhangun/iket/pkg/logging"
)

func TestGatewayShadowHandlersFailClosedUntilRuntimeProducerExists(t *testing.T) {
	gateway := newRuntimeManagementTestGateway(t, &config.Config{Server: config.ServerConfig{Port: 8080}})
	api := NewManagementAPI(gateway, logging.NewLogger(false), nil)
	tests := []struct {
		name string
		handler http.HandlerFunc
		message string
	}{
		{name: "report", handler: api.getGatewayShadowReport, message: "shadow route reporting is not available in the phase-based runtime"},
		{name: "evaluation", handler: api.getGatewayShadowEvaluation, message: "shadow route evaluation is not available in the phase-based runtime"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			tc.handler(rec, req)
			if rec.Code != http.StatusNotImplemented {
				t.Fatalf("expected 501 until a real shadow telemetry producer is available, got %d: %s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.message) {
				t.Fatalf("expected explicit capability message %q, got %q", tc.message, rec.Body.String())
			}
		})
	}
}
