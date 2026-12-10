package telemetry

import (
	"testing"
	"time"
)

func TestAggregateRequestsFiltersAndSortsRetainedEvents(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	events := []Event{
		{Kind: KindRequest, At: now.Add(-time.Minute), Outcome: "success", StatusCode: 200, Duration: 10 * time.Millisecond},
		{Kind: KindRequest, At: now, Outcome: "error", StatusCode: 503, Duration: 30 * time.Millisecond},
		{Kind: KindRequest, At: now, Outcome: "error", StatusCode: 503, Duration: 20 * time.Millisecond},
		{Kind: KindPolicy, At: now, Outcome: "denied", StatusCode: 403},
	}
	got := AggregateRequests(events, now)
	if got.Total != 2 || got.AverageLatency != 25*time.Millisecond || got.MaxLatency != 30*time.Millisecond {
		t.Fatalf("unexpected request summary: %+v", got)
	}
	if len(got.Outcomes) != 1 || got.Outcomes[0].Value != "error" || got.Outcomes[0].Count != 2 {
		t.Fatalf("unexpected outcomes: %+v", got.Outcomes)
	}
	if len(got.StatusCodes) != 1 || got.StatusCodes[0].Value != "503" || got.StatusCodes[0].Count != 2 {
		t.Fatalf("unexpected statuses: %+v", got.StatusCodes)
	}
}

func TestAggregateRequestsInitializesEmptyCollectionsAndUnknownOutcome(t *testing.T) {
	got := AggregateRequests([]Event{{Kind: KindRequest}}, time.Time{})
	if got.Total != 1 || len(got.Outcomes) != 1 || got.Outcomes[0].Value != "unknown" {
		t.Fatalf("unexpected request summary: %+v", got)
	}
	if got.StatusCodes == nil || got.Outcomes == nil {
		t.Fatalf("expected initialized collections: %+v", got)
	}
}
