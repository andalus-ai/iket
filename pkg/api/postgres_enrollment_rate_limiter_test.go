package api

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPostgresEnrollmentRateLimiterConcurrentBudget(t *testing.T) {
	dsn := os.Getenv("IKET_TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("IKET_TEST_POSTGRES_URL is not configured")
	}

	limiter, err := NewPostgresEnrollmentRateLimiter(dsn, 1.0/3600, 7)
	if err != nil {
		t.Fatalf("initialize PostgreSQL enrollment limiter: %v", err)
	}
	defer limiter.Close()

	key := fmt.Sprintf("integration-test-%d", time.Now().UnixNano())
	var allowed atomic.Int32
	const requests = 64
	var wg sync.WaitGroup
	errs := make(chan error, requests)
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, allowErr := limiter.Allow(context.Background(), key)
			if allowErr != nil {
				errs <- allowErr
				return
			}
			if ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for allowErr := range errs {
		t.Errorf("rate-limit decision failed: %v", allowErr)
	}
	if got := allowed.Load(); got != 7 {
		t.Fatalf("allowed %d concurrent requests, want exactly 7", got)
	}
}

func TestPostgresEnrollmentRateLimiterRejectsInvalidConstruction(t *testing.T) {
	if _, err := NewPostgresEnrollmentRateLimiter("", 1, 1); err == nil {
		t.Fatal("expected missing DSN to fail")
	}
	if _, err := NewPostgresEnrollmentRateLimiter("postgres://invalid", 0, 1); err == nil {
		t.Fatal("expected non-positive rate to fail")
	}
	if _, err := NewPostgresEnrollmentRateLimiter("postgres://invalid", 1, 0); err == nil {
		t.Fatal("expected zero burst to fail")
	}
}


func TestPostgresEnrollmentRateLimiterRefillsAfterDeniedAttempt(t *testing.T) {
	dsn := os.Getenv("IKET_TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("IKET_TEST_POSTGRES_URL is not configured")
	}

	limiter, err := NewPostgresEnrollmentRateLimiter(dsn, 2, 1)
	if err != nil {
		t.Fatalf("initialize PostgreSQL enrollment limiter: %v", err)
	}
	defer limiter.Close()

	key := fmt.Sprintf("refill-test-%d", time.Now().UnixNano())
	if allowed, err := limiter.Allow(context.Background(), key); err != nil || !allowed {
		t.Fatalf("first request allowed=%v err=%v, want allowed", allowed, err)
	}
	if allowed, err := limiter.Allow(context.Background(), key); err != nil || allowed {
		t.Fatalf("immediate retry allowed=%v err=%v, want denied", allowed, err)
	}

	time.Sleep(600 * time.Millisecond)
	if allowed, err := limiter.Allow(context.Background(), key); err != nil || !allowed {
		t.Fatalf("request after refill allowed=%v err=%v, want allowed", allowed, err)
	}
}

func TestPostgresEnrollmentRateLimiterConcurrentInitialization(t *testing.T) {
	dsn := os.Getenv("IKET_TEST_POSTGRES_URL")
	if dsn == "" {
		t.Skip("IKET_TEST_POSTGRES_URL is not configured")
	}

	const instances = 4
	limiters := make(chan *PostgresEnrollmentRateLimiter, instances)
	errs := make(chan error, instances)
	var wg sync.WaitGroup
	for i := 0; i < instances; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limiter, err := NewPostgresEnrollmentRateLimiter(dsn, 0.1, 5)
			if err != nil {
				errs <- err
				return
			}
			limiters <- limiter
		}()
	}
	wg.Wait()
	close(errs)
	close(limiters)
	for err := range errs {
		t.Errorf("concurrent limiter initialization failed: %v", err)
	}
	for limiter := range limiters {
		if err := limiter.Close(); err != nil {
			t.Errorf("close concurrent limiter: %v", err)
		}
	}
}
