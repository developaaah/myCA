package core

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gitlab.com/developaaah/myca/internal/config"
	"gitlab.com/developaaah/myca/internal/helper"
	"gitlab.com/developaaah/myca/internal/usage"
	"software.sslmate.com/src/go-pkcs12"
)

func RunCert(args []string) {
	fs := flag.NewFlagSet("cert", flag.ExitOnError)

	caDir := fs.String("ca-dir", config.Paths["ca"], usage.Message["cert_ca_dir"])
	cn := fs.String("cn", "", usage.Message["cert_cn"])
	dns := fs.String("dns", "", usage.Message["cert_dns"])
	ip := fs.String("ip", "", usage.Message["cert_ip"])
	dir := fs.String("dir", config.Paths["certs"], usage.Message["cert_dir"])
	certOut := fs.String("cert-out", "", usage.Message["cert_cert_out"])
	keyOut := fs.String("key-out", "", usage.Message["cert_key_out"])
	days := fs.Int("days", 365, usage.Message["cert_days"])
	renewBefore := fs.Int("renew-before", 30, usage.Message["cert_renew_before"])
	p12 := fs.Bool("p12", false, usage.Message["cert_p12"])
	p12Pass := fs.String("p12-pass", "", usage.Message["cert_p12_pass"])

	err := fs.Parse(args)
	if err != nil {
		log.Fatalf("internal error: %v", err)
		return
	}

	if *cn == "" {
		log.Fatal("missing required flag: -cn")
	}

	if (*certOut == "" || *keyOut == "") && *dir != "" {
		base := helper.SanitizeFilename(*cn)

		if base == "" {
			log.Fatal("could not derive filename from CN; please specify -cert-out and -key-out explicitly")
		}
		if *certOut == "" {
			*certOut = filepath.Join(*dir, base+".crt")
		}
		if *keyOut == "" {
			*keyOut = filepath.Join(*dir, base+".key")
		}
	}

	if *certOut == "" || *keyOut == "" {
		log.Fatal("missing required flag: -cert-out or -key-out; or provide -dir")
	}

	dnsNames := helper.SplitAndTrim(*dns)
	ipAddresses, err := helper.ParseIPList(*ip)
	if err != nil {
		log.Fatalf("invalid IP List in -ip: %v", err)
	}

	if err := os.MkdirAll(*caDir, 0o700); err != nil {
		log.Fatalf("failed to create CA dir: %v", err)
	}

	if err := helper.EnsureDirForFile(*certOut); err != nil {
		log.Fatalf("failed to create cert-out dir: %v", err)
	}

	if err := helper.EnsureDirForFile(*keyOut); err != nil {
		log.Fatalf("failed to create key-out dir: %v", err)
	}

	p12Path := ""
	if *p12 {
		base := strings.TrimSuffix(*certOut, filepath.Ext(*certOut))
		p12Path = base + ".p12"
		if err := helper.EnsureDirForFile(p12Path); err != nil {
			log.Fatalf("failed to create p12-out dir: %v", err)
		}
	}

	caCert, caKey, err := LoadOrCreateCA(*caDir, *days*10)
	if err != nil {
		log.Fatalf("failed to load or create CA: %v", err)
	}

	if err := issueOrRenewCert(*certOut, *keyOut, caCert, caKey, *cn, dnsNames, ipAddresses, *days, *renewBefore, p12Path, *p12Pass); err != nil {
		log.Fatalf("failed to issue or renew cert: %v", err)
	}
}

func issueOrRenewCert(
	certPath, keyPath string,
	caCert *x509.Certificate,
	caKey *rsa.PrivateKey,
	cn string,
	dnsNames []string,
	ipAddrs []net.IP,
	validDays int,
	renewBeforeDays int,
	p12Path string,
	p12Password string,
) error {
	if helper.FileExists(certPath) {
		ok, err := certStillValid(certPath, renewBeforeDays)
		if err != nil {
			log.Printf("warning: failed to check existing cert validity (%v), issuing new", err)
		} else if ok {
			if p12Path != "" && !helper.FileExists(p12Path) {
				if err := createP12FromFiles(certPath, keyPath, caCert, p12Path, p12Password); err != nil {
					return fmt.Errorf("failed to create p12 bundle: %w", err)
				}
				log.Printf("Existing certificate is valid; created PKCS#12 bundle: %s", p12Path)
			} else {
				log.Printf("Existing certificate %s is still valid for more than %d days, nothing to do", certPath, renewBeforeDays)
			}
			return nil
		}
		log.Printf("Existing certificate %s is expiring soon or invalid, issuing new one", certPath)
	}

	// create new Key
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate key: %w", err)
	}

	now := time.Now()
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return fmt.Errorf("serial generation failed: %w", err)
	}

	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName: cn,
		},
		NotBefore: now.Add(-time.Hour),
		NotAfter:  now.Add(time.Duration(validDays) * 24 * time.Hour),

		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		DNSNames:              dnsNames,
		IPAddresses:           ipAddrs,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, template, caCert, &key.PublicKey, caKey)
	if err != nil {
		return fmt.Errorf("CreateCertificate failed: %w", err)
	}

	if err := helper.WritePEMFile(certPath, "CERTIFICATE", derBytes, 0o644); err != nil {
		return fmt.Errorf("failed to write cert: %w", err)
	}
	if err := helper.WritePEMFile(keyPath, "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(key), 0o600); err != nil {
		return fmt.Errorf("failed to write key: %w", err)
	}

	log.Printf("Issued certificate: cert=%s key=%s CN=%s", certPath, keyPath, cn)

	if p12Path != "" {
		if err := createP12FromFiles(certPath, keyPath, caCert, p12Path, p12Password); err != nil {
			return fmt.Errorf("failed to create p12 bundle: %w", err)
		}
		log.Printf("Created PKCS#12 bundle: %s", p12Path)
	}

	return nil
}

func certStillValid(certPath string, renewBeforeDays int) (bool, error) {
	f, err := os.Open(certPath)
	if err != nil {
		return false, err
	}

	defer func(f *os.File) {
		err := f.Close()
		if err != nil {
			log.Fatalf("internal error: %v", err)
		}
	}(f)

	data, err := io.ReadAll(f)
	if err != nil {
		return false, err
	}
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE" {
		return false, fmt.Errorf("not a valid certificate PEM")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return false, err
	}

	remaining := time.Until(cert.NotAfter)
	threshold := time.Duration(renewBeforeDays) * 24 * time.Hour
	return remaining > threshold, nil
}

func createP12FromFiles(certPath, keyPath string, caCert *x509.Certificate, p12Path, password string) error {
	certPEM, err := os.ReadFile(certPath)
	if err != nil {
		return fmt.Errorf("read cert: %w", err)
	}
	keyPEM, err := os.ReadFile(keyPath)
	if err != nil {
		return fmt.Errorf("read key: %w", err)
	}

	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil || certBlock.Type != "CERTIFICATE" {
		return fmt.Errorf("failed to decode cert PEM")
	}
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return fmt.Errorf("parse cert: %w", err)
	}

	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil || keyBlock.Type != "RSA PRIVATE KEY" {
		return fmt.Errorf("failed to decode key PEM")
	}
	privKey, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		return fmt.Errorf("parse key: %w", err)
	}

	pfxBytes, err := pkcs12.Encode(rand.Reader, privKey, cert, []*x509.Certificate{caCert}, password)
	if err != nil {
		return fmt.Errorf("pkcs12 encode: %w", err)
	}

	if err := os.WriteFile(p12Path, pfxBytes, 0o600); err != nil {
		return fmt.Errorf("write p12: %w", err)
	}

	return nil
}
