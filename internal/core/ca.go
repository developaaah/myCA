package core

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"time"

	"gitlab.com/developaaah/myca/internal/config"
	"gitlab.com/developaaah/myca/internal/helper"
	"gitlab.com/developaaah/myca/internal/usage"
)

func RunCA(args []string) {
	fs := flag.NewFlagSet("ca", flag.ExitOnError)

	caDir := fs.String("dir", config.Paths["ca"], usage.Message["ca_dir"])
	caCN := fs.String("cn", "Internal Root CA", usage.Message["ca_cn"])
	caOrg := fs.String("org", "Internal PKI", usage.Message["ca_org"])
	caDays := fs.Int("days", 3650, usage.Message["ca_days"])
	caForce := fs.Bool("force", false, usage.Message["ca_force"])

	err := fs.Parse(args)
	if err != nil {
		log.Fatalf("internal error: %v", err)
		return
	}

	if err := os.MkdirAll(*caDir, 0o700); err != nil {
		log.Fatalf("failed to create CA dir: %v", err)
	}

	caKeyPath := filepath.Join(*caDir, "ca-key.pem")
	caCertPath := filepath.Join(*caDir, "ca-cert.pem")

	if helper.FileExists(caKeyPath) || helper.FileExists(caCertPath) {
		if !*caForce {
			log.Fatalf("CA already exists in %q", *caDir)
			return
		}
		log.Printf("Warning: recreating CA in %s, existing core-key.pem/core-cert.pem will be overwritten", *caDir)
	}

	_, _, err = createCA(caCertPath, caKeyPath, *caCN, *caOrg, *caDays)
	if err != nil {
		log.Fatalf("failed to create CA: %v", err)
	}

	log.Printf("CA created in %s", *caDir)
}

func createCA(certPath string, keyPath string, cn string, org string, validDays int) (*x509.Certificate, *rsa.PrivateKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 4069)
	if err != nil {
		return nil, nil, fmt.Errorf("RSA key generation failed: %w", err)
	}

	now := time.Now()
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate serial number: %w", err)
	}

	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   cn,
			Organization: []string{org},
		},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(time.Duration(validDays) * time.Hour * 24),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return nil, nil, fmt.Errorf("CreateCertificate failed: %w", err)
	}

	if err := helper.WritePEMFile(certPath, "CERTIFICATE", derBytes, 0o644); err != nil {
		return nil, nil, fmt.Errorf("failed to write CA cert: %w", err)
	}
	if err := helper.WritePEMFile(keyPath, "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(privateKey), 0o600); err != nil {
		return nil, nil, fmt.Errorf("failed to write CA key: %w", err)
	}

	cert, err := x509.ParseCertificate(derBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse created CA cert: %w", err)
	}
	return cert, privateKey, nil
}

func LoadOrCreateCA(caDir string, validDays int) (*x509.Certificate, *rsa.PrivateKey, error) {
	caKeyPath := filepath.Join(caDir, "ca-key.pem")
	caCertPath := filepath.Join(caDir, "ca-cert.pem")

	if helper.FileExists(caKeyPath) && helper.FileExists(caCertPath) {
		log.Printf("Using existing CA at %s", caDir)
		cert, key, err := LoadCA(caCertPath, caKeyPath)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to load existing CA: %w", err)
		}
		return cert, key, nil
	}

	log.Printf("No CA found in %s, generating new CA", caDir)
	return createCA(caCertPath, caKeyPath, "Internal Root CA", "Internal PKI", validDays)
}

func LoadCA(certPath, keyPath string) (*x509.Certificate, *rsa.PrivateKey, error) {
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return nil, nil, err
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, nil, err
	}

	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil || certBlock.Type != "CERTIFICATE" {
		return nil, nil, fmt.Errorf("failed to decode CA certificate PEM")
	}
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, nil, err
	}

	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil || keyBlock.Type != "RSA PRIVATE KEY" {
		return nil, nil, fmt.Errorf("failed to decode CA key PEM")
	}
	key, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, nil, err
	}

	return cert, key, nil
}
