package security

import (
	"regexp"
	"testing"
)

func TestScannerDetectsPrivateKey(t *testing.T) {
	scanner := NewScanner()
	data := []byte("-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----\n")
	if _, ok := scanner.Suspicious(data); !ok {
		t.Fatal("expected private key to be suspicious")
	}
}

func TestScannerDetectsTokenAssignments(t *testing.T) {
	scanner := NewScanner()
	data := []byte(`api_key = "abcdefghijklmnopqrstuvwxyz123456"`)
	if _, ok := scanner.Suspicious(data); !ok {
		t.Fatal("expected api key assignment to be suspicious")
	}
}

func TestRedactorRedactsSensitiveValues(t *testing.T) {
	redactor := NewRedactor()
	data := []byte(`
DATABASE_URL=postgres://user:pass@localhost:5432/app
password = "super-secret-value"
email: admin@example.com
project_id = "trendpulse-prod-123"
`)

	redacted, count := redactor.Redact(data)
	text := string(redacted)
	if count != 4 {
		t.Fatalf("expected 4 redactions, got %d: %s", count, text)
	}
	for _, raw := range []string{"user:pass", "super-secret-value", "admin@example.com", "trendpulse-prod-123"} {
		if regexp.MustCompile(regexp.QuoteMeta(raw)).MatchString(text) {
			t.Fatalf("expected %q to be redacted from %s", raw, text)
		}
	}
}

func TestScannerAllowsNormalText(t *testing.T) {
	scanner := NewScanner()
	data := []byte("package main\n\nfunc main() {}\n")
	if pattern, ok := scanner.Suspicious(data); ok {
		t.Fatalf("did not expect normal text to match %q", pattern)
	}
}
