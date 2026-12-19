package api

import "testing"

func TestProposalQueueNotificationChecksumIgnoresAgeDrift(t *testing.T) {
	first := map[string]interface{}{
		"environment": "prod",
		"queue_summary": map[string]interface{}{
			"total": 1,
			"oldest_blocked": map[string]interface{}{"proposal_id": "proposal-1", "age_seconds": int64(3600)},
			"oldest_sla_breach": map[string]interface{}{"proposal_id": "proposal-1", "age_seconds": int64(3600)},
		},
		"attention_required": map[string]interface{}{
			"sla_breach_count": 1,
			"oldest_sla_breach": map[string]interface{}{"proposal_id": "proposal-1", "age_seconds": int64(3600)},
		},
		"top_sla_breaches": []map[string]interface{}{
			{"proposal_id": "proposal-1", "sla_age_seconds": int64(3600), "sla_breached": true},
		},
	}
	second := map[string]interface{}{
		"environment": "prod",
		"queue_summary": map[string]interface{}{
			"total": 1,
			"oldest_blocked": map[string]interface{}{"proposal_id": "proposal-1", "age_seconds": int64(3660)},
			"oldest_sla_breach": map[string]interface{}{"proposal_id": "proposal-1", "age_seconds": int64(3660)},
		},
		"attention_required": map[string]interface{}{
			"sla_breach_count": 1,
			"oldest_sla_breach": map[string]interface{}{"proposal_id": "proposal-1", "age_seconds": int64(3660)},
		},
		"top_sla_breaches": []map[string]interface{}{
			{"proposal_id": "proposal-1", "sla_age_seconds": int64(3660), "sla_breached": true},
		},
	}
	if proposalQueueNotificationChecksum(first) != proposalQueueNotificationChecksum(second) {
		t.Fatal("expected age-only changes to preserve the proposal queue notification checksum")
	}

	second["queue_summary"].(map[string]interface{})["total"] = 2
	if proposalQueueNotificationChecksum(first) == proposalQueueNotificationChecksum(second) {
		t.Fatal("expected a substantive queue change to change the proposal queue notification checksum")
	}
}
