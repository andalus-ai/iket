package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhangun/iket/pkg/config"
)

type fakeEnrollmentRateLimiter struct {
	allowed bool
	err     error
	key     string
}

func (f *fakeEnrollmentRateLimiter) Allow(_ context.Context, key string) (bool, error) {
	f.key = key
	return f.allowed, f.err
}

func (f *fakeEnrollmentRateLimiter) Close() error { return nil }

func TestEnrollmentRateLimitMiddlewareAllowsWithinLimit(t *testing.T) {
	limiter := &fakeEnrollmentRateLimiter{allowed: true}
	api := &ManagementAPI{enrollmentRateLimiter: limiter}
	called := false
	handler := api.enrollmentRateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/enroll", nil)
	req.RemoteAddr = "192.0.2.10:4567"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !called || rec.Code != http.StatusNoContent {
		t.Fatalf("handler called=%v status=%d, want called and 204", called, rec.Code)
	}
	if limiter.key != "192.0.2.10" {
		t.Fatalf("limiter key=%q, want direct peer IP", limiter.key)
	}
}

func TestEnrollmentRateLimitMiddlewareRejectsExceededLimit(t *testing.T) {
	limiter := &fakeEnrollmentRateLimiter{allowed: false}
	api := &ManagementAPI{enrollmentRateLimiter: limiter}
	handler := api.enrollmentRateLimitMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("downstream handler must not run")
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/enroll", nil)
	req.RemoteAddr = "192.0.2.10:4567"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status=%d, want 429", rec.Code)
	}
}

func TestEnrollmentRateLimitMiddlewareFailsClosedOnStoreError(t *testing.T) {
	limiter := &fakeEnrollmentRateLimiter{err: errors.New("database unavailable")}
	api := &ManagementAPI{enrollmentRateLimiter: limiter}
	handler := api.enrollmentRateLimitMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("downstream handler must not run")
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/enroll", nil)
	req.RemoteAddr = "192.0.2.10:4567"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d, want 503", rec.Code)
	}
}

func TestEnrollmentRateLimitMiddlewareTrustsForwardedIPOnlyFromConfiguredProxy(t *testing.T) {
	limiter := &fakeEnrollmentRateLimiter{allowed: true}
	api := &ManagementAPI{
		enrollmentRateLimiter: limiter,
		security: &config.SecurityConfig{TrustedProxyCIDRs: []string{"10.0.0.0/8"}},
	}
	handler := api.enrollmentRateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/enroll", nil)
	req.RemoteAddr = "10.0.0.9:4567"
	req.Header.Set("X-Forwarded-For", "198.51.100.20")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || limiter.key != "198.51.100.20" {
		t.Fatalf("status=%d key=%q, want 204 and trusted forwarded client IP", rec.Code, limiter.key)
	}
}

func TestEnrollmentRateLimitMiddlewareIgnoresForwardedIPFromUntrustedPeer(t *testing.T) {
	limiter := &fakeEnrollmentRateLimiter{allowed: true}
	api := &ManagementAPI{enrollmentRateLimiter: limiter}
	handler := api.enrollmentRateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/enroll", nil)
	req.RemoteAddr = "192.0.2.10:4567"
	req.Header.Set("X-Forwarded-For", "198.51.100.20")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || limiter.key != "192.0.2.10" {
		t.Fatalf("status=%d key=%q, want direct peer IP", rec.Code, limiter.key)
	}
}

func TestEnrollmentRateLimitMiddlewareDoesNotLimitOtherMethods(t *testing.T) {
	limiter := &fakeEnrollmentRateLimiter{allowed: false}
	api := &ManagementAPI{enrollmentRateLimiter: limiter}
	handler := api.enrollmentRateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/enroll", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || limiter.key != "" {
		t.Fatalf("status=%d key=%q, want 204 and no limiter call", rec.Code, limiter.key)
	}
}

func TestEnrollmentRateLimitMiddlewareCanonicalizesMappedIPv4(t *testing.T) {
	limiter := &fakeEnrollmentRateLimiter{allowed: true}
	api := &ManagementAPI{enrollmentRateLimiter: limiter}
	handler := api.enrollmentRateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/enroll", nil)
	req.RemoteAddr = "[::ffff:192.0.2.10]:4567"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || limiter.key != "192.0.2.10" {
		t.Fatalf("status=%d key=%q, want canonical IPv4 key", rec.Code, limiter.key)
	}
}

func TestEnrollmentRateLimitMiddlewareFailsClosedWhenEnabledWithoutLimiter(t *testing.T) {
	api := &ManagementAPI{
		security: &config.SecurityConfig{EnrollmentRateLimit: config.EnrollmentRateLimitConfig{Enabled: true}},
	}
	handler := api.enrollmentRateLimitMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("downstream handler must not run")
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/enroll", nil)
	req.RemoteAddr = "192.0.2.10:4567"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d, want 503", rec.Code)
	}
}

func TestEnrollmentRateLimitMiddlewareRemovesIPv6ZoneFromBucketKey(t *testing.T) {
	limiter := &fakeEnrollmentRateLimiter{allowed: true}
	api := &ManagementAPI{enrollmentRateLimiter: limiter}
	handler := api.enrollmentRateLimitMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/enroll", nil)
	req.RemoteAddr = "[fe80::1%en0]:4567"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || limiter.key != "fe80::1" {
		t.Fatalf("status=%d key=%q, want zone-free IPv6 key", rec.Code, limiter.key)
	}
}
