package reporter

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"cli-log-tool/internal/rules"
)

type Reporter struct {
	mu          sync.Mutex
	w           *csv.Writer
	f           *os.File
	wroteHeader bool
	out         *bufio.Writer
}

func NewCSVReporter(path string) (*Reporter, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("mkdir output: %w", err)
	}
	var existed bool
	if st, err := os.Stat(path); err == nil {
		existed = st.Size() > 0
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open csv: %w", err)
	}
	cw := csv.NewWriter(f)
	return &Reporter{w: cw, f: f, wroteHeader: existed, out: bufio.NewWriter(os.Stdout)}, nil
}

func (r *Reporter) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.w != nil {
		r.w.Flush()
	}
	if r.out != nil {
		r.out.Flush()
	}
	if r.f != nil {
		return r.f.Close()
	}
	return nil
}

func (r *Reporter) writeHeader() error {
	if r.wroteHeader {
		return nil
	}
	if r.w == nil {
		return errors.New("csv writer not initialized")
	}
	if err := r.w.Write([]string{"timestamp", "source_file", "line_number", "matched_rule_id", "severity", "extracted_fields", "raw_line"}); err != nil {
		return err
	}
	r.w.Flush()
	r.wroteHeader = true
	return r.w.Error()
}

func (r *Reporter) RecordCSV(m rules.Match) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.w == nil {
		return errors.New("csv writer is nil")
	}
	if err := r.writeHeader(); err != nil {
		return err
	}
	b, _ := json.Marshal(m.Extracted)
	row := []string{
		m.TimestampUTC.Format(time.RFC3339),
		m.SourceFile,
		strconv.Itoa(m.LineNumber),
		m.RuleID,
		m.Severity,
		string(b),
		m.RawLine,
	}
	if err := r.w.Write(row); err != nil {
		return err
	}
	r.w.Flush()
	return r.w.Error()
}

func (r *Reporter) AlertConsole(m rules.Match) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.out == nil {
		return
	}
	b, _ := json.Marshal(m.Extracted)
	fmt.Fprintf(r.out, "%s [%s] %s:%d %s %s %s\n",
		m.TimestampUTC.Format(time.RFC3339),
		m.Severity,
		m.SourceFile,
		m.LineNumber,
		m.RuleID,
		m.Description,
		strings.TrimSpace(string(b)),
	)
	r.out.Flush()
}

func (r *Reporter) ApplyActions(m rules.Match, dry bool) {
	for _, a := range m.Actions {
		switch strings.ToLower(a) {
		case "alert_console":
			r.AlertConsole(m)
		case "record_csv":
			if !dry {
				_ = r.RecordCSV(m)
			}
		}
	}
}
