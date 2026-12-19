package api

import (
	"crypto/sha1"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	coreerrors "github.com/bhangun/iket/pkg/core/errors"
)

type enrollmentTokenRecord struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	TokenHash string    `json:"token_hash"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	UsedAt    time.Time `json:"used_at,omitempty"`
	ServerURL string    `json:"server_url,omitempty"`
	EnrollURL string    `json:"enroll_url,omitempty"`
	ClientCN  string    `json:"client_cn,omitempty"`
}

func loadManagedCertificates() ([]map[string]interface{}, error) {
	if err := os.MkdirAll(certificatesDir(), 0700); err != nil {
		return nil, err
	}
	if err := os.Chmod(certificatesDir(), 0700); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(certificatesDir())
	if err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0)
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		path := filepath.Join(certificatesDir(), entry.Name())
		// Older versions stored private keys inside world-readable JSON files.
		// Tighten existing file permissions before reading any stored metadata.
		if err := os.Chmod(path, 0600); err != nil {
			return nil, fmt.Errorf("secure managed certificate file %q: %w", entry.Name(), err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var meta map[string]interface{}
		if err := json.Unmarshal(data, &meta); err == nil {
			// Private keys are never returned by the certificate inventory API,
			// including records created by older Iket versions.
			delete(meta, "key_pem")
			out = append(out, meta)
		}
	}
	return out, nil
}

func saveManagedCertificate(name, certType, certPEM, keyPEM string) (map[string]interface{}, error) {
	if name == "" || certPEM == "" {
		return nil, fmt.Errorf("name and cert_pem are required")
	}
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return nil, fmt.Errorf("invalid cert_pem")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("invalid certificate: %w", err)
	}
	if err := os.MkdirAll(certificatesDir(), 0700); err != nil {
		return nil, err
	}
	if err := os.Chmod(certificatesDir(), 0700); err != nil {
		return nil, err
	}
	sum := sha1.Sum([]byte(name + cert.Subject.String() + time.Now().String()))
	id := fmt.Sprintf("%x", sum[:6])
	meta := map[string]interface{}{
		"id":          id,
		"name":        name,
		"type":        certType,
		"subject":     cert.Subject.String(),
		"issuer":      cert.Issuer.String(),
		"valid_from":  cert.NotBefore,
		"valid_until": cert.NotAfter,
		"status":      "valid",
		"cert_pem":    certPEM,
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return nil, err
	}
	// Store private key material separately with owner-only permissions. The
	// public certificate metadata remains independent of the private key.
	if keyPEM != "" {
		if err := writeSnapshotFile(filepath.Join(certificatesDir(), id+".key"), []byte(keyPEM)); err != nil {
			return nil, err
		}
	}
	if err := writeSnapshotFile(filepath.Join(certificatesDir(), id+".json"), data); err != nil {
		_ = os.Remove(filepath.Join(certificatesDir(), id+".key"))
		return nil, err
	}
	return meta, nil
}

func deleteManagedCertificate(id string) error {
	path := filepath.Join(certificatesDir(), id+".json")
	if _, err := os.Stat(path); err != nil {
		return coreerrors.New(coreerrors.CodeCertificateNotFound, "Certificate not found")
	}
	keyPath := filepath.Join(certificatesDir(), id+".key")
	if err := os.Remove(keyPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	return nil
}

func enrollmentTokenRecordPath(dir string, record enrollmentTokenRecord) string {
	suffix := ".json"
	if !record.UsedAt.IsZero() {
		suffix = ".used.json"
	}
	return filepath.Join(dir, record.ID+suffix)
}

func saveEnrollmentTokenRecord(record enrollmentTokenRecord) error {
	dir := enrollmentTokensDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(enrollmentTokenRecordPath(dir, record), data, 0600)
}

func loadEnrollmentTokenRecord(id string) (*enrollmentTokenRecord, error) {
	dir := enrollmentTokensDir()
	path := filepath.Join(dir, id+".json")
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		path = filepath.Join(dir, id+".used.json")
		data, err = os.ReadFile(path)
	}
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, coreerrors.New(coreerrors.CodeEnrollmentTokenNotFound, "Enrollment token not found")
		}
		return nil, err
	}
	var record enrollmentTokenRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}
	if strings.HasSuffix(path, ".used.json") && record.UsedAt.IsZero() {
		if info, statErr := os.Stat(path); statErr == nil {
			record.UsedAt = info.ModTime().UTC()
		}
	}
	return &record, nil
}

func listEnrollmentTokenRecords() ([]enrollmentTokenRecord, error) {
	dir := enrollmentTokensDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]enrollmentTokenRecord, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			continue
		}
		var record enrollmentTokenRecord
		if err := json.Unmarshal(data, &record); err != nil {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".used.json") && record.UsedAt.IsZero() {
			if info, statErr := entry.Info(); statErr == nil {
				record.UsedAt = info.ModTime().UTC()
			}
		}
		out = append(out, record)
	}
	return out, nil
}

func deleteEnrollmentTokenRecord(id string) error {
	dir := enrollmentTokensDir()
	activePath := filepath.Join(dir, id+".json")
	usedPath := filepath.Join(dir, id+".used.json")
	removed := false
	for _, path := range []string{activePath, usedPath} {
		if err := os.Remove(path); err == nil {
			removed = true
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if !removed {
		return coreerrors.New(coreerrors.CodeEnrollmentTokenNotFound, "Enrollment token not found")
	}
	return nil
}

func isActiveEnrollmentToken(record enrollmentTokenRecord, now time.Time) bool {
	return record.UsedAt.IsZero() && now.Before(record.ExpiresAt)
}
