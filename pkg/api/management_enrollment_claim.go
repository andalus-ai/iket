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

func verifyEnrollmentTokenSecret(record enrollmentTokenRecord, secret string) bool {
	expected := []byte(record.TokenHash)
	actual := []byte(hashEnrollmentSecret(secret))
	return len(expected) == len(actual) && subtle.ConstantTimeCompare(expected, actual) == 1
}

// claimEnrollmentTokenAt atomically moves the token record from the active
// namespace to the consumed namespace. Rename is atomic within the token
// directory, so redemption and revocation have a well-defined winner even
// when separate gateway processes handle the requests.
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

	activePath := filepath.Join(dir, record.ID+".json")
	usedPath := filepath.Join(dir, record.ID+".used.json")
	if err := os.Rename(activePath, usedPath); err != nil {
		if _, statErr := os.Stat(usedPath); statErr == nil {
			return errEnrollmentTokenAlreadyUsed
		}
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("claim enrollment token: %w", errEnrollmentTokenAlreadyUsed)
		}
		return fmt.Errorf("claim enrollment token: %w", err)
	}
	return nil
}
