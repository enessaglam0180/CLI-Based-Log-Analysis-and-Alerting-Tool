package tests

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cli-log-tool/internal/analyzer"
	"cli-log-tool/internal/reporter"
	"cli-log-tool/internal/rules"
)

func TestIntegrationAnalyzeSampleLogs(t *testing.T) {
	rs, err := rules.LoadRules(filepath.FromSlash("../configs/rules.yml"))
	if err != nil {
		t.Fatalf("load rules: %v", err)
	}
	out := filepath.Join(t.TempDir(), "alerts.csv")
	rep, err := reporter.NewCSVReporter(out)
	if err != nil {
		t.Fatalf("reporter: %v", err)
	}
	defer rep.Close()
	files := []string{filepath.FromSlash("../sample_logs/auth.log"), filepath.FromSlash("../sample_logs/nginx_access.log")}
	if err := analyzer.AnalyzeFiles(rs, files, rep, false); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatalf("open csv: %v", err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	count := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		count++
	}
	if count < 5 { // 1 header + 4 rows expected from sample logs
		t.Fatalf("expected at least 5 lines (1 header + 4 rows), got %d", count)
	}
}
