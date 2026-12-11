package api

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestClaimEnrollmentTokenIsSingleUseAcrossConcurrentCallers(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	record := enrollmentTokenRecord{
		ID:        "0123456789ab",
		TokenHash: hashEnrollmentSecret("one-time-secret"),
		ExpiresAt: now.Add(time.Minute),
	}

	var succeeded atomic.Int32
	var alreadyUsed atomic.Int32
	var unexpected atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := claimEnrollmentTokenAt(dir, record, "one-time-secret", now)
			switch {
			case err == nil:
				succeeded.Add(1)
			case errors.Is(err, errEnrollmentTokenAlreadyUsed):
				alreadyUsed.Add(1)
			default:
				unexpected.Add(1)
			}
		}()
	}
	wg.Wait()

	if succeeded.Load() != 1 {
		t.Fatalf("expected exactly one successful claim, got %d", succeeded.Load())
	}
	if alreadyUsed.Load() != 63 {
		t.Fatalf("expected 63 already-used responses, got %d", alreadyUsed.Load())
	}
	if unexpected.Load() != 0 {
		t.Fatalf("unexpected claim failures: %d", unexpected.Load())
	}
	if _, err := os.Stat(filepath.Join(dir, record.ID+".used")); err != nil {
		t.Fatalf("expected durable redemption marker: %v", err)
	}
}

func TestClaimEnrollmentTokenRejectsInvalidAndExpiredSecrets(t *testing.T) {
	now := time.Date(2026, 12, 11, 1, 0, 0, 0, time.UTC)
	record := enrollmentTokenRecord{
		ID:        "0123456789ab",
		TokenHash: hashEnrollmentSecret("expected-secret"),
		ExpiresAt: now.Add(time.Minute),
	}
	dir := t.TempDir()

	if err := claimEnrollmentTokenAt(dir, record, "wrong-secret", now); !errors.Is(err, errEnrollmentTokenSecretInvalid) {
		t.Fatalf("expected invalid-secret error, got %v", err)
	}
	if err := claimEnrollmentTokenAt(dir, record, "expected-secret", now.Add(2*time.Minute)); !errors.Is(err, errEnrollmentTokenExpired) {
		t.Fatalf("expected expired-token error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, record.ID+".used")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("invalid attempts must not create a claim marker, stat error: %v", err)
	}
}

func TestEnrollmentTokenUsedAtReadsDurableMarker(t *testing.T) {
	dir := t.TempDir()
	usedAt := time.Date(2026, 12, 11, 1, 2, 3, 456000000, time.UTC)
	path := filepath.Join(dir, "0123456789ab.used")
	if err := os.WriteFile(path, []byte(usedAt.Format(time.RFC3339Nano)), 0600); err != nil {
		t.Fatal(err)
	}

	got, err := enrollmentTokenUsedAt(dir, "0123456789ab")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(usedAt) {
		t.Fatalf("expected used_at %s, got %s", usedAt, got)
	}
}
