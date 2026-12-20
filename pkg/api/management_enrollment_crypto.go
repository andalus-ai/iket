package api

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bhangun/iket/pkg/config"
	coreerrors "github.com/bhangun/iket/pkg/core/errors"
)

const (
	enrollmentCertificateLifetime = 365 * 24 * time.Hour
	enrollmentClockSkew            = 5 * time.Minute
)

func parseEnrollmentToken(token string) (string, string, error) {
	parts := strings.SplitN(strings.TrimSpace(token), ".", 2)
	if len(parts) != 2 || !validEnrollmentTokenID(parts[0]) || parts[1] == "" {
		return "", "", coreerrors.New(coreerrors.CodeEnrollmentTokenInvalid, "Invalid enrollment token")
	}
	return parts[0], parts[1], nil
}

func hashEnrollmentSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func loadEnrollmentCA(tlsCfg config.TLSConfig) (*rsa.PrivateKey, *x509.Certificate, []byte, error) {
	if tlsCfg.ClientCAFile == "" {
		return nil, nil, nil, fmt.Errorf("client CA is not configured")
	}
	caPEM, err := os.ReadFile(tlsCfg.ClientCAFile)
	if err != nil {
		return nil, nil, nil, err
	}
	caBlock, _ := pem.Decode(caPEM)
	if caBlock == nil {
		return nil, nil, nil, fmt.Errorf("invalid client CA certificate")
	}
	caCert, err := x509.ParseCertificate(caBlock.Bytes)
	if err != nil {
		return nil, nil, nil, err
	}

	if !caCert.IsCA {
		return nil, nil, nil, fmt.Errorf("configured client CA certificate is not a CA")
	}
	if caCert.KeyUsage != 0 && caCert.KeyUsage&x509.KeyUsageCertSign == 0 {
		return nil, nil, nil, fmt.Errorf("configured client CA certificate is not permitted to sign certificates")
	}
	now := time.Now()
	if now.Before(caCert.NotBefore) || !now.Before(caCert.NotAfter) {
		return nil, nil, nil, fmt.Errorf("configured client CA certificate is not currently valid")
	}

	caKeyPath := filepath.Join(filepath.Dir(tlsCfg.ClientCAFile), "ca.key")
	if err := secureSnapshotFile(caKeyPath); err != nil {
		return nil, nil, nil, fmt.Errorf("secure enrollment CA private key: %w", err)
	}
	caKeyPEM, err := os.ReadFile(caKeyPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil, nil, fmt.Errorf("ca.key not found next to %s; enrollment requires a locally managed CA", tlsCfg.ClientCAFile)
		}
		return nil, nil, nil, err
	}
	keyBlock, _ := pem.Decode(caKeyPEM)
	if keyBlock == nil {
		return nil, nil, nil, fmt.Errorf("invalid ca private key")
	}
	if keyBlock.Type != "RSA PRIVATE KEY" {
		return nil, nil, nil, fmt.Errorf("unsupported enrollment CA private key type %q", keyBlock.Type)
	}
	caKey, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, nil, nil, err
	}
	caPublicKey, ok := caCert.PublicKey.(*rsa.PublicKey)
	if !ok || caPublicKey.N.Cmp(caKey.N) != 0 || caPublicKey.E != caKey.E {
		return nil, nil, nil, fmt.Errorf("enrollment CA certificate does not match ca.key")
	}
	return caKey, caCert, caPEM, nil
}

// validateEnrollmentCSRPublicKey restricts issued client identities to key
// types and sizes supported by Iket's TLS client-certificate profile.
func validateEnrollmentCSRPublicKey(publicKey any) (x509.KeyUsage, error) {
	switch key := publicKey.(type) {
	case *rsa.PublicKey:
		if key.N == nil || key.N.BitLen() < 2048 || key.N.BitLen() > 8192 || key.E < 3 || key.E%2 == 0 {
			return 0, fmt.Errorf("CSR RSA public key must be 2048-8192 bits with a valid exponent")
		}
		return x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment, nil
	case *ecdsa.PublicKey:
		if key.Curve == nil || (key.Curve.Params().Name != elliptic.P256().Params().Name && key.Curve.Params().Name != elliptic.P384().Params().Name) {
			return 0, fmt.Errorf("CSR ECDSA public key must use P-256 or P-384")
		}
		return x509.KeyUsageDigitalSignature, nil
	default:
		return 0, fmt.Errorf("unsupported CSR public key type %T; use RSA or ECDSA", publicKey)
	}
}

func signEnrollmentCSR(csrPEM []byte, commonName string, caKey *rsa.PrivateKey, caCert *x509.Certificate) ([]byte, *x509.Certificate, error) {
	block, _ := pem.Decode(csrPEM)
	if block == nil || block.Type != "CERTIFICATE REQUEST" {
		return nil, nil, fmt.Errorf("invalid csr_pem")
	}
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		return nil, nil, err
	}
	if err := csr.CheckSignature(); err != nil {
		return nil, nil, err
	}
	if caKey == nil || caCert == nil {
		return nil, nil, fmt.Errorf("enrollment CA is not available")
	}
	if strings.TrimSpace(commonName) == "" || len(commonName) > 64 {
		return nil, nil, fmt.Errorf("enrollment common name must contain 1-64 characters")
	}
	keyUsage, err := validateEnrollmentCSRPublicKey(csr.PublicKey)
	if err != nil {
		return nil, nil, err
	}

	now := time.Now().UTC()
	notBefore := now.Add(-enrollmentClockSkew)
	if notBefore.Before(caCert.NotBefore) {
		notBefore = caCert.NotBefore
	}
	notAfter := now.Add(enrollmentCertificateLifetime)
	if notAfter.After(caCert.NotAfter) {
		notAfter = caCert.NotAfter
	}
	if !notAfter.After(notBefore) {
		return nil, nil, fmt.Errorf("enrollment CA has insufficient remaining validity")
	}

	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, err
	}
	// Deliberately construct the subject and extensions on the server. CSR
	// subject/SAN and requested extensions are not copied into the certificate.
	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   commonName,
			Organization: []string{"Iket"},
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              keyUsage,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		IsCA:                  false,
	}
	certDER, err := x509.CreateCertificate(rand.Reader, template, caCert, csr.PublicKey, caKey)
	if err != nil {
		return nil, nil, err
	}
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER}), cert, nil
}
