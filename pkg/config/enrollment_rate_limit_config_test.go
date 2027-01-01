package config

import (
	"math"
	"strings"
	"testing"
)

func TestEnrollmentRateLimitRequiresPostgresStorage(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Security: SecurityConfig{EnrollmentRateLimit: EnrollmentRateLimitConfig{Enabled: true}},
		Storage: StorageConfig{Mode: StorageModeSQLite},
	}
	err := NewConfigValidator().Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "requires storage.mode=postgres") {
		t.Fatalf("expected PostgreSQL storage validation error, got %v", err)
	}
}

func TestEnrollmentRateLimitAcceptsPostgresStorage(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Security: SecurityConfig{TLS: TLSConfig{Enabled: true, EnrollmentPort: 9443, CertFile: "server.crt", KeyFile: "server.key"}, EnrollmentRateLimit: EnrollmentRateLimitConfig{
			Enabled: true, RequestsPerSecond: 0.1, Burst: 5,
		}},
		Storage: StorageConfig{Mode: StorageModePostgres, PostgresURL: "postgres://iket:secret@localhost:5432/iket?sslmode=disable"},
	}
	if err := NewConfigValidator().Validate(cfg); err != nil {
		t.Fatalf("expected valid shared enrollment limiter configuration, got %v", err)
	}
}

func TestEnrollmentRateLimitRejectsUnsafeValues(t *testing.T) {
	cases := []struct {
		name string
		policy EnrollmentRateLimitConfig
		want string
	}{
		{"negative rate", EnrollmentRateLimitConfig{RequestsPerSecond: -1}, "must not be negative"},
		{"NaN rate", EnrollmentRateLimitConfig{RequestsPerSecond: math.NaN()}, "must be finite"},
		{"infinite rate", EnrollmentRateLimitConfig{RequestsPerSecond: math.Inf(1)}, "must be finite"},
		{"negative burst", EnrollmentRateLimitConfig{Burst: -1}, "must not be negative"},
		{"too slow rate", EnrollmentRateLimitConfig{RequestsPerSecond: 0.000001}, "at least one request per hour"},
		{"excessive rate", EnrollmentRateLimitConfig{RequestsPerSecond: 1001}, "must not exceed 1000"},
		{"excessive burst", EnrollmentRateLimitConfig{Burst: 1001}, "must not exceed 1000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Server: ServerConfig{Port: 8080}, Security: SecurityConfig{EnrollmentRateLimit: tc.policy}}
			err := NewConfigValidator().Validate(cfg)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q validation error, got %v", tc.want, err)
			}
		})
	}
}

func TestEnrollmentRateLimitEffectiveDefaults(t *testing.T) {
	policy := EnrollmentRateLimitConfig{}
	if got := policy.EffectiveRequestsPerSecond(); got != 0.1 {
		t.Fatalf("requests per second=%v, want 0.1", got)
	}
	if got := policy.EffectiveBurst(); got != 5 {
		t.Fatalf("burst=%d, want 5", got)
	}
}

func TestEnrollmentRateLimitRequiresEnabledEnrollmentListener(t *testing.T) {
	cfg := &Config{
		Server: ServerConfig{Port: 8080},
		Security: SecurityConfig{EnrollmentRateLimit: EnrollmentRateLimitConfig{Enabled: true}},
		Storage: StorageConfig{Mode: StorageModePostgres, PostgresURL: "postgres://iket:secret@localhost:5432/iket?sslmode=disable"},
	}
	err := NewConfigValidator().Validate(cfg)
	if err == nil || !strings.Contains(err.Error(), "requires an enabled TLS enrollment listener") {
		t.Fatalf("expected TLS enrollment listener validation error, got %v", err)
	}
}
