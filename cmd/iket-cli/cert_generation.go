package main

import (
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// stageManagedContextCerts writes a new immutable certificate generation,
// validates the complete local client identity, then atomically publishes the
// generation directory. Existing generations are never overwritten.
func stageManagedContextCerts(name, caPEM, certPEM, keyPEM string) (Context, error) {
	baseDir, err := managedCertDirForContext(name)
	if err != nil {
		return Context{}, err
	}
	if err := os.MkdirAll(baseDir, 0700); err != nil {
		return Context{}, err
	}
	if err := os.Chmod(baseDir, 0700); err != nil {
		return Context{}, fmt.Errorf("restrict managed certificate directory permissions: %w", err)
	}

	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return Context{}, fmt.Errorf("generate certificate generation ID: %w", err)
	}
	generation := "v-" + hex.EncodeToString(id[:])
	stagingDir, err := os.MkdirTemp(baseDir, ".staging-")
	if err != nil {
		return Context{}, err
	}
	published := false
	defer func() {
		if !published {
			_ = os.RemoveAll(stagingDir)
		}
	}()

	if err := os.Chmod(stagingDir, 0700); err != nil {
		return Context{}, err
	}
	ctx := Context{
		CAFile: filepath.Join(stagingDir, "ca.crt"),
		CertFile: filepath.Join(stagingDir, "client.crt"),
		KeyFile: filepath.Join(stagingDir, "client.key"),
	}
	for _, item := range []struct {
		path string
		data string
		mode os.FileMode
	}{
		{ctx.CAFile, caPEM, 0644},
		{ctx.CertFile, certPEM, 0644},
		{ctx.KeyFile, keyPEM, 0600},
	} {
		if strings.TrimSpace(item.data) == "" {
			return Context{}, fmt.Errorf("certificate generation contains an empty file: %s", filepath.Base(item.path))
		}
		if err := writeManagedFile(item.path, []byte(item.data), item.mode); err != nil {
			return Context{}, fmt.Errorf("write staged %s: %w", filepath.Base(item.path), err)
		}
	}

	if err := validateManagedClientIdentity(ctx, time.Now()); err != nil {
		return Context{}, fmt.Errorf("staged client identity is invalid: %w", err)
	}

	finalDir := filepath.Join(baseDir, generation)
	if err := os.Rename(stagingDir, finalDir); err != nil {
		return Context{}, fmt.Errorf("publish certificate generation: %w", err)
	}
	published = true
	ctx.CAFile = filepath.Join(finalDir, "ca.crt")
	ctx.CertFile = filepath.Join(finalDir, "client.crt")
	ctx.KeyFile = filepath.Join(finalDir, "client.key")
	return ctx, nil
}

func validateManagedClientIdentity(ctx Context, now time.Time) error {
	ca, err := readCertificateFile(ctx.CAFile)
	if err != nil {
		return fmt.Errorf("read CA certificate: %w", err)
	}
	clientCert, err := readCertificateFile(ctx.CertFile)
	if err != nil {
		return fmt.Errorf("read client certificate: %w", err)
	}
	if _, err := tls.LoadX509KeyPair(ctx.CertFile, ctx.KeyFile); err != nil {
		return fmt.Errorf("client certificate/private key mismatch: %w", err)
	}
	if now.Before(ca.NotBefore) || !now.Before(ca.NotAfter) {
		return fmt.Errorf("configured CA certificate is not currently valid")
	}
	if now.Before(clientCert.NotBefore) || !now.Before(clientCert.NotAfter) {
		return fmt.Errorf("client certificate is not currently valid")
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	if _, err := clientCert.Verify(x509.VerifyOptions{
		Roots: roots,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		CurrentTime: now,
	}); err != nil {
		return fmt.Errorf("client certificate does not chain to configured CA for client authentication: %w", err)
	}
	return nil
}

// discardStagedManagedContextCerts removes only a generated version directory
// beneath this context's managed certificate root.
func discardStagedManagedContextCerts(name string, ctx Context) {
	baseDir, err := managedCertDirForContext(name)
	if err != nil {
		return
	}
	certDir := filepath.Dir(ctx.CertFile)
	rel, err := filepath.Rel(baseDir, certDir)
	if err != nil || rel == "." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == ".." || !strings.HasPrefix(filepath.Base(certDir), "v-") {
		return
	}
	_ = os.RemoveAll(certDir)
}

// Keep the compile-time reference to the PEM decoder close to the staging
// boundary: malformed or non-certificate PEM must fail before publication.
func validateCertificatePEM(data string) error {
	block, _ := pem.Decode([]byte(data))
	if block == nil || block.Type != "CERTIFICATE" {
		return fmt.Errorf("no CERTIFICATE PEM block found")
	}
	_, err := x509.ParseCertificate(block.Bytes)
	return err
}
