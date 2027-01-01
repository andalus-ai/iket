package config

// EnrollmentRateLimitConfig controls the shared PostgreSQL-backed enrollment
// redemption limiter. It is opt-in so existing deployments keep their current
// request behavior until operators explicitly enable it.
type EnrollmentRateLimitConfig struct {
	Enabled           bool    `yaml:"enabled,omitempty" json:"enabled,omitempty"`
	RequestsPerSecond float64 `yaml:"requestsPerSecond,omitempty" json:"requestsPerSecond,omitempty"`
	Burst             int     `yaml:"burst,omitempty" json:"burst,omitempty"`
}

func (c EnrollmentRateLimitConfig) EffectiveRequestsPerSecond() float64 {
	if c.RequestsPerSecond <= 0 {
		return 0.1
	}
	return c.RequestsPerSecond
}

func (c EnrollmentRateLimitConfig) EffectiveBurst() int {
	if c.Burst <= 0 {
		return 5
	}
	return c.Burst
}
