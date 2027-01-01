package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// EnrollmentRateLimiter atomically decides whether a client may attempt
// certificate enrollment. Implementations used in a multi-instance deployment
// must coordinate decisions through shared storage.
type EnrollmentRateLimiter interface {
	Allow(context.Context, string) (bool, error)
	Close() error
}

// PostgresEnrollmentRateLimiter implements a shared token bucket using one
// atomic PostgreSQL UPSERT per request. Client addresses are HMACed before
// persistence; raw addresses are never stored in the limiter table.
type PostgresEnrollmentRateLimiter struct {
	db               *sql.DB
	key              []byte
	rate             float64
	burst            float64
	retentionSeconds int64
	stop             chan struct{}
	done             chan struct{}
	close            sync.Once
	closeErr         error
}

func NewPostgresEnrollmentRateLimiter(dsn string, requestsPerSecond float64, burst int) (*PostgresEnrollmentRateLimiter, error) {
	if dsn == "" {
		return nil, errors.New("PostgreSQL DSN is required for enrollment rate limiting")
	}
	if math.IsNaN(requestsPerSecond) || math.IsInf(requestsPerSecond, 0) {
		return nil, errors.New("enrollment rate limit requests per second must be finite")
	}
	if requestsPerSecond <= 0 {
		return nil, errors.New("enrollment rate limit requests per second must be positive")
	}
	if burst < 1 {
		return nil, errors.New("enrollment rate limit burst must be at least one")
	}
	if requestsPerSecond < 1.0/3600 {
		return nil, errors.New("enrollment rate limit must allow at least one request per hour")
	}
	if requestsPerSecond > 1000 {
		return nil, errors.New("enrollment rate limit requests per second must not exceed 1000")
	}
	if burst > 1000 {
		return nil, errors.New("enrollment rate limit burst must not exceed 1000")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open enrollment rate-limit database: %w", err)
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect enrollment rate-limit database: %w", err)
	}
	if err := initializePostgresEnrollmentRateLimiterSchema(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}

	// The DSN is already a deployment-wide secret shared by all replicas that
	// use this PostgreSQL store. Derive a stable HMAC key without adding another
	// secret that operators must provision and rotate.
	key := sha256.Sum256([]byte("iket/enrollment-rate-limit/v1:" + dsn))
	retentionSeconds := int64(math.Ceil(float64(burst) / requestsPerSecond))
	if retentionSeconds < int64((24*time.Hour).Seconds()) {
		retentionSeconds = int64((24 * time.Hour).Seconds())
	}
	limiter := &PostgresEnrollmentRateLimiter{
		db:    db,
		key:   key[:],
		rate:  requestsPerSecond,
		burst: float64(burst),
		retentionSeconds: retentionSeconds,
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}
	go limiter.cleanupLoop()
	return limiter, nil
}


func initializePostgresEnrollmentRateLimiterSchema(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin enrollment rate-limit schema transaction: %w", err)
	}
	defer tx.Rollback()

	// Serialize first-startup DDL across replicas. The transaction-scoped
	// advisory lock is released automatically on commit or rollback.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(0x494B4554454E524C)); err != nil {
		return fmt.Errorf("lock enrollment rate-limit schema: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS iket_enrollment_rate_limit_buckets (
	bucket_key TEXT PRIMARY KEY,
	tokens DOUBLE PRECISION NOT NULL,
	updated_at TIMESTAMPTZ NOT NULL,
	last_allowed BOOLEAN NOT NULL
)`); err != nil {
		return fmt.Errorf("initialize enrollment rate-limit table: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
CREATE INDEX IF NOT EXISTS idx_iket_enrollment_rate_limit_updated_at
ON iket_enrollment_rate_limit_buckets(updated_at)`); err != nil {
		return fmt.Errorf("initialize enrollment rate-limit cleanup index: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit enrollment rate-limit schema: %w", err)
	}
	return nil
}

func (l *PostgresEnrollmentRateLimiter) Allow(ctx context.Context, clientKey string) (bool, error) {
	if l == nil || l.db == nil {
		return false, errors.New("enrollment rate limiter is not initialized")
	}
	if clientKey == "" {
		return false, errors.New("enrollment rate-limit client key is empty")
	}

	mac := hmac.New(sha256.New, l.key)
	_, _ = mac.Write([]byte(clientKey))
	bucketKey := hex.EncodeToString(mac.Sum(nil))

	queryCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	var allowed bool
	err := l.db.QueryRowContext(queryCtx, `
INSERT INTO iket_enrollment_rate_limit_buckets (bucket_key, tokens, updated_at, last_allowed)
VALUES ($1, $2::double precision - 1.0, clock_timestamp(), TRUE)
ON CONFLICT (bucket_key) DO UPDATE SET
	tokens = CASE
		WHEN LEAST(
			$2::double precision,
			iket_enrollment_rate_limit_buckets.tokens +
			GREATEST(0.0, EXTRACT(EPOCH FROM (statement_timestamp() - iket_enrollment_rate_limit_buckets.updated_at))::double precision) * $3::double precision
		) >= 1.0
		THEN LEAST(
			$2::double precision,
			iket_enrollment_rate_limit_buckets.tokens +
			GREATEST(0.0, EXTRACT(EPOCH FROM (statement_timestamp() - iket_enrollment_rate_limit_buckets.updated_at))::double precision) * $3::double precision
		) - 1.0
		ELSE iket_enrollment_rate_limit_buckets.tokens
	END,
	last_allowed = LEAST(
		$2::double precision,
		iket_enrollment_rate_limit_buckets.tokens +
		GREATEST(0.0, EXTRACT(EPOCH FROM (statement_timestamp() - iket_enrollment_rate_limit_buckets.updated_at))::double precision) * $3::double precision
	) >= 1.0,
	updated_at = CASE
		WHEN LEAST(
			$2::double precision,
			iket_enrollment_rate_limit_buckets.tokens +
			GREATEST(0.0, EXTRACT(EPOCH FROM (statement_timestamp() - iket_enrollment_rate_limit_buckets.updated_at))::double precision) * $3::double precision
		) >= 1.0
		THEN statement_timestamp()
		ELSE iket_enrollment_rate_limit_buckets.updated_at
	END
RETURNING last_allowed
`, bucketKey, l.burst, l.rate).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("consume enrollment rate-limit token: %w", err)
	}
	return allowed, nil
}

func (l *PostgresEnrollmentRateLimiter) cleanupLoop() {
	defer close(l.done)
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-l.stop:
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_, _ = l.db.ExecContext(ctx, `
DELETE FROM iket_enrollment_rate_limit_buckets
WHERE updated_at < clock_timestamp() - ($1::double precision * INTERVAL '1 second')`, float64(l.retentionSeconds))
			cancel()
		}
	}
}

func (l *PostgresEnrollmentRateLimiter) Close() error {
	if l == nil {
		return nil
	}
	l.close.Do(func() {
		close(l.stop)
		<-l.done
		if l.db != nil {
			l.closeErr = l.db.Close()
		}
	})
	return l.closeErr
}
