package helper

import (
	"encoding/pem"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
)

func WritePEMFile(path, typ string, derBytes []byte, mode os.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}

	defer func(f *os.File) {
		err := f.Close()
		if err != nil {
			log.Fatalf("internal error: %v", err)
		}
	}(f)

	block := &pem.Block{
		Type:  typ,
		Bytes: derBytes,
	}
	return pem.Encode(f, block)
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func SanitizeFilename(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}

func SplitAndTrim(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func ParseIPList(s string) ([]net.IP, error) {
	if s == "" {
		return nil, nil
	}
	parts := SplitAndTrim(s)
	out := make([]net.IP, 0, len(parts))
	for _, p := range parts {
		ip := net.ParseIP(p)
		if ip == nil {
			return nil, fmt.Errorf("invalid IP: %s", p)
		}
		out = append(out, ip)
	}
	return out, nil
}

func EnsureDirForFile(path string) error {
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0o700)
}
