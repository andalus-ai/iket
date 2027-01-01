package config

import "fmt"

func validateEnrollmentRateLimit(cfg *Config) error {
	policy := cfg.Security.EnrollmentRateLimit
	if policy.RequestsPerSecond < 0 {
		return fmt.Errorf("security.enrollmentRateLimit.requestsPerSecond must not be negative")
	}
	if policy.Burst < 0 {
		return fmt.Errorf("security.enrollmentRateLimit.burst must not be negative")
	}
	if policy.RequestsPerSecond > 1000 {
		return fmt.Errorf("security.enrollmentRateLimit.requestsPerSecond must not exceed 1000")
	}
	if policy.Burst > 10000 {
		return fmt.Errorf("security.enrollmentRateLimit.burst must not exceed 10000")
	}
	if !policy.Enabled {
		return nil
	}
	if cfg.Storage.EffectiveMode() != StorageModePostgres {
		return fmt.Errorf("security.enrollmentRateLimit.enabled requires storage.mode=postgres for shared enforcement")
	}
	return nil
}
