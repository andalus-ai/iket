package config

import (
	"fmt"
	"math"
)

func validateEnrollmentRateLimit(cfg *Config) error {
	policy := cfg.Security.EnrollmentRateLimit
	if math.IsNaN(policy.RequestsPerSecond) || math.IsInf(policy.RequestsPerSecond, 0) {
		return fmt.Errorf("security.enrollmentRateLimit.requestsPerSecond must be finite")
	}
	if policy.RequestsPerSecond < 0 {
		return fmt.Errorf("security.enrollmentRateLimit.requestsPerSecond must not be negative")
	}
	if policy.Burst < 0 {
		return fmt.Errorf("security.enrollmentRateLimit.burst must not be negative")
	}
	if policy.RequestsPerSecond > 0 && policy.RequestsPerSecond < 1.0/3600 {
		return fmt.Errorf("security.enrollmentRateLimit.requestsPerSecond must be at least one request per hour")
	}
	if policy.RequestsPerSecond > 1000 {
		return fmt.Errorf("security.enrollmentRateLimit.requestsPerSecond must not exceed 1000")
	}
	if policy.Burst > 1000 {
		return fmt.Errorf("security.enrollmentRateLimit.burst must not exceed 1000")
	}
	if !policy.Enabled {
		return nil
	}
	if cfg.Storage.EffectiveMode() != StorageModePostgres {
		return fmt.Errorf("security.enrollmentRateLimit.enabled requires storage.mode=postgres for shared enforcement")
	}
	if !cfg.Security.TLS.Enabled || cfg.Security.TLS.EffectiveEnrollmentPort() <= 0 {
		return fmt.Errorf("security.enrollmentRateLimit.enabled requires an enabled TLS enrollment listener")
	}
	return nil
}
