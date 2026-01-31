package rules

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleRules = `
- id: SSH_FAILED_PASSWORD
  description: "SSH failed password attempts"
  severity: HIGH
  files: ["/var/log/auth.log", "auth.log"]
  pattern: "(?i)Failed password for .* from (?P<ip>[0-9\\.]+)"
  action: ["alert_console", "record_csv"]
`

func TestLoadAndMatch(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "rules.yml")
	if err := os.WriteFile(p, []byte(sampleRules), 0o644); err != nil {
		t.Fatalf("write rules: %v", err)
	}
	rs, err := LoadRules(p)
	if err != nil {
		t.Fatalf("load rules: %v", err)
	}
	line := "Failed password for root from 192.0.2.1 port 22 ssh2"
	m := rs.MatchLine(line, "/var/log/auth.log", 1)
	if len(m) != 1 {
		t.Fatalf("expected 1 match, got %d", len(m))
	}
	if got := m[0].Extracted["ip"]; got != "192.0.2.1" {
		t.Fatalf("expected ip=192.0.2.1, got %q", got)
	}
}

func TestFileFilter(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "rules.yml")
	if err := os.WriteFile(p, []byte(sampleRules), 0o644); err != nil {
		t.Fatalf("write rules: %v", err)
	}
	rs, err := LoadRules(p)
	if err != nil {
		t.Fatalf("load rules: %v", err)
	}
	line := "Failed password for root from 192.0.2.1 port 22 ssh2"
	m := rs.MatchLine(line, "nginx/access.log", 1)
	if len(m) != 0 {
		t.Fatalf("expected 0 match for nginx, got %d", len(m))
	}
}
