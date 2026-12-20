package api

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bhangun/iket/pkg/config"
)

func writeEnrollmentCAFixture(t *testing.T, dir string, certKey, storedKey *rsa.PrivateKey) string {
	t.Helper()
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Iket test CA"},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &certKey.PublicKey, certKey)
	if err != nil {
		t.Fatal(err)
	}
	certPath := filepath.Join(dir, "ca.pem")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(certPath, certPEM, 0644); err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(dir, "ca.key")
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(storedKey)})
	if err := os.WriteFile(keyPath, keyPEM, 0644); err != nil {
		t.Fatal(err)
	}
	return certPath
}

func TestLoadEnrollmentCAProtectsAndValidatesPrivateKey(t *testing.T) {
	dir := t.TempDir()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	certPath := writeEnrollmentCAFixture(t, dir, key, key)

	loadedKey, _, _, err := loadEnrollmentCA(config.TLSConfig{ClientCAFile: certPath})
	if err != nil {
		t.Fatal(err)
	}
	if loadedKey.N.Cmp(key.N) != 0 {
		t.Fatal("loaded CA private key does not match fixture")
	}
	info, err := os.Stat(filepath.Join(dir, "ca.key"))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0600 {
		t.Fatalf("CA private key permissions = %04o, want 0600", got)
	}
}

func TestLoadEnrollmentCARejectsMismatchedPrivateKey(t *testing.T) {
	dir := t.TempDir()
	certKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	certPath := writeEnrollmentCAFixture(t, dir, certKey, otherKey)
	if _, _, _, err := loadEnrollmentCA(config.TLSConfig{ClientCAFile: certPath}); err == nil {
		t.Fatal("expected mismatched CA private key to be rejected")
	}
}

func TestLoadEnrollmentCARejectsSymlinkPrivateKey(t *testing.T) {
	dir := t.TempDir()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	certPath := writeEnrollmentCAFixture(t, dir, key, key)
	keyPath := filepath.Join(dir, "ca.key")
	outside := filepath.Join(t.TempDir(), "outside.key")
	if err := os.Rename(keyPath, outside); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, keyPath); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	if _, _, _, err := loadEnrollmentCA(config.TLSConfig{ClientCAFile: certPath}); err == nil {
		t.Fatal("expected symlink CA private key to be rejected")
	}
}
