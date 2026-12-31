package webtls

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestWildcardAndURLHelpers(t *testing.T) {
	for _, wild := range []string{"0.0.0.0:7420", "[::]:7420", ":7420", "0.0.0.0", "::", ""} {
		if !IsWildcardAddr(wild) {
			t.Errorf("IsWildcardAddr(%q) = false, want true", wild)
		}
	}
	for _, specific := range []string{"127.0.0.1:7420", "[::1]:7420", "192.168.1.42:7420", "localhost:7420"} {
		if IsWildcardAddr(specific) {
			t.Errorf("IsWildcardAddr(%q) = true, want false", specific)
		}
	}

	if got := LoopbackURL("https://0.0.0.0:8443"); got != "https://127.0.0.1:8443" {
		t.Fatalf("LoopbackURL = %q", got)
	}
	if got := LoopbackURL("http://127.0.0.1:7420"); got != "http://127.0.0.1:7420" {
		t.Fatalf("LoopbackURL loopback = %q", got)
	}
	if got := LANURL("http://127.0.0.1:7420"); got != "" {
		t.Fatalf("LANURL loopback = %q, want empty", got)
	}
	if got := LANURL("https://192.168.1.42:7420"); got != "https://192.168.1.42:7420" {
		t.Fatalf("LANURL explicit LAN = %q", got)
	}
	if lanRank("192.168.1.5") >= lanRank("10.0.0.5") || lanRank("10.0.0.5") >= lanRank("172.16.0.5") || lanRank("172.16.0.5") >= lanRank("100.64.0.5") {
		t.Fatal("unexpected LAN IPv4 ranking order")
	}
}

func TestEnsureSelfSignedCertAndReuse(t *testing.T) {
	dir := t.TempDir()
	certPath, keyPath, err := EnsureSelfSignedCert(dir)
	if err != nil {
		t.Fatalf("EnsureSelfSignedCert: %v", err)
	}
	if filepath.Base(certPath) != DefaultCertFileName || filepath.Base(keyPath) != DefaultKeyFileName {
		t.Fatalf("unexpected filenames: %q %q", certPath, keyPath)
	}
	for _, p := range []string{certPath, keyPath} {
		fi, err := os.Stat(p)
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("%s perms=%v err=%v, want 0600", p, fi, err)
		}
	}

	firstCertRaw, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatal(err)
	}
	blk, _ := pem.Decode(firstCertRaw)
	if blk == nil {
		t.Fatal("failed to decode cert PEM")
	}
	leaf, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		t.Fatalf("ParseCertificate: %v", err)
	}
	if leaf.Subject.CommonName != DefaultCommonName {
		t.Fatalf("CommonName = %q, want %q", leaf.Subject.CommonName, DefaultCommonName)
	}
	if !slices.Contains(leaf.DNSNames, "localhost") {
		t.Fatalf("DNSNames missing localhost: %v", leaf.DNSNames)
	}

	// Second call reuses existing valid certificate without regenerating.
	certPath2, keyPath2, err := EnsureSelfSignedCert(dir)
	if err != nil || certPath2 != certPath || keyPath2 != keyPath {
		t.Fatalf("second EnsureSelfSignedCert = (%q, %q, %v)", certPath2, keyPath2, err)
	}
	secondCertRaw, err := os.ReadFile(certPath2)
	if err != nil {
		t.Fatal(err)
	}
	if string(secondCertRaw) != string(firstCertRaw) {
		t.Fatal("expected valid cert to be reused, but it was regenerated")
	}
}

func TestLoadTLSConfigWithOptionsAndEphemeral(t *testing.T) {
	opts := CertOptions{
		CommonName:    "Mabuchii Local Web UI",
		Organization:  "Mabuchii Local",
		CertFileName:  "custom.crt",
		KeyFileName:   "custom.key",
		ExtraDNSNames: []string{"mabu.local"},
		ExtraIPs:      []string{"192.168.55.10"},
		Validity:      30 * 24 * time.Hour,
		RenewBefore:   24 * time.Hour,
	}

	// Ephemeral in-memory config when dataDir is empty.
	ephCfg, err := LoadTLSConfigWithOptions("", opts)
	if err != nil {
		t.Fatalf("ephemeral LoadTLSConfigWithOptions: %v", err)
	}
	if ephCfg.MinVersion != tls.VersionTLS12 || len(ephCfg.Certificates) != 1 {
		t.Fatalf("unexpected ephemeral tls.Config: min=%d certs=%d", ephCfg.MinVersion, len(ephCfg.Certificates))
	}
	ephLeaf, err := x509.ParseCertificate(ephCfg.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatalf("parse ephemeral leaf: %v", err)
	}
	if ephLeaf.Subject.CommonName != opts.CommonName || !slices.Contains(ephLeaf.Subject.Organization, opts.Organization) {
		t.Fatalf("unexpected subject: %+v", ephLeaf.Subject)
	}
	if !slices.Contains(ephLeaf.DNSNames, "mabu.local") {
		t.Fatalf("missing extra DNS SAN: %v", ephLeaf.DNSNames)
	}
	wantIP := net.ParseIP("192.168.55.10")
	foundIP := false
	for _, ip := range ephLeaf.IPAddresses {
		if ip.Equal(wantIP) {
			foundIP = true
			break
		}
	}
	if !foundIP {
		t.Fatalf("missing extra IP SAN 192.168.55.10 in %v", ephLeaf.IPAddresses)
	}

	// Persisted config with custom filenames.
	dir := t.TempDir()
	persistedCfg, err := LoadTLSConfigWithOptions(dir, opts)
	if err != nil {
		t.Fatalf("persisted LoadTLSConfigWithOptions: %v", err)
	}
	if len(persistedCfg.Certificates) != 1 {
		t.Fatalf("expected 1 cert, got %d", len(persistedCfg.Certificates))
	}
	if _, err := os.Stat(filepath.Join(dir, "custom.crt")); err != nil {
		t.Fatalf("custom.crt missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "custom.key")); err != nil {
		t.Fatalf("custom.key missing: %v", err)
	}

	if _, _, err := EnsureSelfSignedCert(""); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("expected error for empty dataDir, got %v", err)
	}
}
