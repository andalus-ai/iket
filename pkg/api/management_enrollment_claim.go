package api

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var (
	errEnrollmentTokenSecretInvalid = errors.New("invalid enrollment token secret")
	errEnrollmentTokenExpired = errors.New("enrollment token expired")
	errEnrollmentTokenAlreadyUsed = errors.New("enrollment token already used")
)

// enrollmentTokenUsedAt reads the durable redemption marker. The marker is
// created with O_EXCL, making the single-use transition atomic across gateway
// processes that share the enrollment-token directory.
func enrollmentTokenUsedAt(dir, id string) (time.Time, error) {
	info, err := os.Stat(filepath.Join(dir, id+".used"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return time.Time{}, nil
		}
		return time.Time{}, err
	}
	data, err := os.ReadFile(filepath.Join(dir, id+".used"))
	if err == nil {
		if usedAt, parseErr := time.Parse(time.RFC3339Nano, string(data)); parseErr == nil {
			return usedAt.UTC(), nil
		}
	}
	// A marker that exists but could not be read is still consumed. Its
	// modification time provides a useful audit timestamp without reopening it.
	return info.ModTime().UTC(), nil
}

func verifyEnrollmentTokenSecret(record enrollmentTokenRecord, secret string) bool {
	expected := []byte(record.TokenHash)
	actual := []byte(hashEnrollmentSecret(secret))
	return len(expected) == len(actual) && subtle.ConstantTimeCompare(expected, actual) == 1
}

// claimEnrollmentTokenAt atomically consumes a token after its CSR has been
// validated and signed. A crash after marker creation fails closed: the token
// remains consumed rather than allowing a second certificate to be issued.
func claimEnrollmentTokenAt(dir string, record enrollmentTokenRecord, secret string, now time.Time) error {
	if !verifyEnrollmentTokenSecret(record, secret) {
		return errEnrollmentTokenSecretInvalid
	}
	if !record.UsedAt.IsZero() {
		return errEnrollmentTokenAlreadyUsed
	}
	if !now.Before(record.ExpiresAt) {
		return errEnrollmentTokenExpired
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create enrollment token directory: %w", err)
	}

	path := filepath.Join(dir, record.ID+".used")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return errEnrollmentTokenAlreadyUsed
		}
		return fmt.Errorf("claim enrollment token: %w", err)
	}
	// Keep the marker if a write or sync fails. Removing it could make a
	// partially completed redemption reusable after a crash.
	_, writeErr := file.WriteString(now.UTC().Format(time.RFC3339Nano))
	syncErr := file.Sync()
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("persist enrollment redemption marker: %w", writeErr)
	}
	if syncErr != nil {
		return fmt.Errorf("sync enrollment redemption marker: %w", syncErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close enrollment redemption marker: %w", closeErr)
	}
	return nil
}
