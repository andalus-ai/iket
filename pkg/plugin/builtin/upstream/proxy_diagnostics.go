package upstream

// Diagnostics exposes aggregate, non-secret operational state through the
// plugin management contract. It intentionally omits individual authorities.
func (p *UpstreamProxyPlugin) Diagnostics() map[string]interface{} {
	if p == nil {
		return map[string]interface{}{
			"status": "unavailable",
			"warning_codes": []string{"upstream_proxy_unavailable"},
		}
	}

	stats := p.GetStats()
	admission, _ := stats["upstream_admission"].(map[string]int)
	warnings := make([]string, 0, 3)
	if admission["rejected_capacity"] > 0 {
		warnings = append(warnings, "upstream_bulkhead_rejections_observed")
	}
	if admission["rejected_registry_capacity"] > 0 {
		warnings = append(warnings, "upstream_host_registry_exhaustion_observed")
	}
	if admission["rejected_invalid_authority"] > 0 {
		warnings = append(warnings, "upstream_invalid_authority_rejected")
	}

	status := "healthy"
	if admission["limit"] > 0 && admission["active"] >= admission["limit"] {
		status = "saturated"
		warnings = append([]string{"upstream_bulkhead_saturated"}, warnings...)
	} else if len(warnings) > 0 {
		status = "degraded"
	}

	return map[string]interface{}{
		"status": status,
		"warning_codes": warnings,
		"upstream_admission": admission,
		"transport_observations": stats["transport_observations"],
	}
}
