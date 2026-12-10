package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhangun/iket/pkg/core/telemetry"
)

func TestGatewayTelemetryHandlersReturnEmptyRetainedSummaries(t *testing.T) {
	api := &ManagementAPI{}
	tests := []struct {
		name string
		handler http.HandlerFunc
		decode func([]byte) error
	}{
		{
			name: "requests",
			handler: api.getGatewayRequestTelemetry,
			decode: func(body []byte) error {
				var got telemetry.RequestSummary
				if err := json.Unmarshal(body, &got); err != nil { return err }
				if got.Total != 0 || got.Outcomes == nil || got.StatusCodes == nil {
					t.Fatalf("unexpected empty request summary: %+v", got)
				}
				return nil
			},
		},
		{
			name: "rate limits",
			handler: api.getGatewayRateLimitTelemetry,
			decode: func(body []byte) error {
				var got telemetry.RateLimitSummary
				if err := json.Unmarshal(body, &got); err != nil { return err }
				if got.Total != 0 || got.Types == nil || got.Routes == nil || got.Buckets == nil {
					t.Fatalf("unexpected empty rate-limit summary: %+v", got)
				}
				return nil
			},
		},
		{
			name: "policies",
			handler: api.getGatewayPolicyTelemetry,
			decode: func(body []byte) error {
				var got telemetry.PolicySummary
				if err := json.Unmarshal(body, &got); err != nil { return err }
				if got.Total != 0 || got.Reasons == nil || got.Routes == nil {
					t.Fatalf("unexpected empty policy summary: %+v", got)
				}
				return nil
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			tc.handler(rec, req)
			if rec.Code != http.StatusOK { t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String()) }
			if err := tc.decode(rec.Body.Bytes()); err != nil { t.Fatal(err) }
		})
	}
}

func TestGatewayTelemetryHandlersValidateSince(t *testing.T) {
	api := &ManagementAPI{}
	handlers := []http.HandlerFunc{api.getGatewayRequestTelemetry, api.getGatewayRateLimitTelemetry, api.getGatewayPolicyTelemetry}
	for _, handler := range handlers {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/?since=not-a-time", nil)
		handler(rec, req)
		if rec.Code != http.StatusBadRequest { t.Fatalf("expected 400, got %d", rec.Code) }
	}
}

func TestTelemetrySinceAcceptsRFC3339Nano(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?since=2026-12-10T10:30:00.123Z", nil)
	got, err := telemetrySince(req)
	if err != nil { t.Fatal(err) }
	if got.IsZero() || got.Nanosecond() != 123000000 { t.Fatalf("unexpected parsed timestamp: %s", got) }
}
