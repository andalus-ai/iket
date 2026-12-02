package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// configActivationAuditEvent records lifecycle transitions without embedding
// configuration values, credentials, request bodies, or arbitrary summaries.
type configActivationAuditEvent struct {
	RevisionID string    `json:"revision_id"`
	Action     string    `json:"action"`
	Actor      string    `json:"actor"`
	Status     string    `json:"status"`
	BeforeHash string    `json:"before_hash"`
	AfterHash  string    `json:"after_hash"`
	Label      string    `json:"label,omitempty"`
	ChangeRef  string    `json:"change_ref,omitempty"`
	Error      string    `json:"error,omitempty"`
	OccurredAt time.Time `json:"occurred_at"`
}

func configActivationAuditPath() string {
	return filepath.Join(adminDataDir(), "configuration-audit.jsonl")
}

// appendConfigActivationAudit durably appends one lifecycle event. The file
// and its parent directory are restricted because operational metadata can
// still be sensitive even though configuration values are deliberately absent.
func appendConfigActivationAudit(event configActivationAuditEvent) error {
	switch event.Status {
	case "pending", "active", "failed", "rolled_back":
	default:
		return fmt.Errorf("unsupported configuration audit status %q", event.Status)
	}
	if strings.TrimSpace(event.RevisionID) == "" || strings.TrimSpace(event.Action) == "" {
		return fmt.Errorf("configuration audit event requires revision_id and action")
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}
	dir := adminDataDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create admin data directory: %w", err)
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return fmt.Errorf("restrict admin data directory permissions: %w", err)
	}
	file, err := os.OpenFile(configActivationAuditPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("open configuration audit log: %w", err)
	}
	defer file.Close()
	if err := file.Chmod(0600); err != nil {
		return fmt.Errorf("restrict configuration audit log permissions: %w", err)
	}
	encoded, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode configuration audit event: %w", err)
	}
	encoded = append(encoded, '\n')
	if _, err := file.Write(encoded); err != nil {
		return fmt.Errorf("append configuration audit event: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync configuration audit log: %w", err)
	}
	return nil
}


// configFingerprint returns the SHA-256 hex digest used by revision snapshots.
func configFingerprint(cfg interface{}) (string, error) {
	if cfg == nil {
		return "", fmt.Errorf("configuration is nil")
	}
	payload, err := json.Marshal(cfg)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]), nil
}
