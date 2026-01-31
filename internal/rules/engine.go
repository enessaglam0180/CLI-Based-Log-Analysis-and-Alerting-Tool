package rules

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Rule describes a single detection rule loaded from YAML.
type Rule struct {
	ID          string   `yaml:"id"`
	Description string   `yaml:"description"`
	Severity    string   `yaml:"severity"`
	Files       []string `yaml:"files"`
	Pattern     string   `yaml:"pattern"`
	Action      []string `yaml:"action"`
}

// CompiledRule represents a rule with its compiled regexp.
type CompiledRule struct {
	Rule          Rule
	Regex         *regexp.Regexp
	Names         []string
	FilesNorm     []string
	SeverityUpper string
}

// RuleSet holds all compiled rules.
type RuleSet struct {
	Rules []CompiledRule
}

// Match contains the result of a rule match on a log line.
type Match struct {
	RuleID       string
	Description  string
	Severity     string
	Actions      []string
	Extracted    map[string]string
	RawLine      string
	SourceFile   string
	LineNumber   int
	TimestampUTC time.Time
}

// LoadRules reads YAML rules from the provided path and compiles regex patterns.
func LoadRules(path string) (*RuleSet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read rules file: %w", err)
	}
	var rs []Rule
	if err := yaml.Unmarshal(data, &rs); err != nil {
		return nil, fmt.Errorf("failed to parse rules: %w", err)
	}
	if len(rs) == 0 {
		return nil, errors.New("no rules found in YAML")
	}
	set := &RuleSet{Rules: make([]CompiledRule, 0, len(rs))}
	for _, r := range rs {
		if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.Pattern) == "" {
			return nil, fmt.Errorf("invalid rule: id and pattern are required (id=%q)", r.ID)
		}
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid regex for rule %s: %w", r.ID, err)
		}
		// Precompute for faster matching
		names := re.SubexpNames()
		filesNorm := make([]string, 0, len(r.Files))
		for _, f := range r.Files {
			filesNorm = append(filesNorm, filepath.ToSlash(f))
		}
		sev := strings.ToUpper(r.Severity)
		set.Rules = append(set.Rules, CompiledRule{Rule: r, Regex: re, Names: names, FilesNorm: filesNorm, SeverityUpper: sev})
	}
	return set, nil
}

// fileAllowed returns true if the rule applies to sourceFile, considering rule.Files.
func fileAllowed(sourceFile string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	source := filepath.ToSlash(sourceFile)
	for _, ff := range allowed {
		// direct match, suffix match, or substring match to be tolerant of absolute vs relative differences
		if source == ff || strings.HasSuffix(source, ff) || strings.Contains(source, ff) {
			return true
		}
	}
	return false
}

// MatchLine applies all rules to a single line and returns all matches.
func (rs *RuleSet) MatchLine(line string, sourceFile string, lineNo int) []Match {
	matches := make([]Match, 0, 2)
	var ts time.Time
	for _, cr := range rs.Rules {
		if !fileAllowed(sourceFile, cr.FilesNorm) {
			continue
		}
		loc := cr.Regex.FindStringSubmatch(line)
		if loc == nil {
			continue
		}
		// Build extracted map using subexp names
		names := cr.Names
		fields := make(map[string]string, len(loc)-1)
		for i, val := range loc {
			name := names[i]
			if i == 0 {
				continue // whole match
			}
			if name == "" {
				name = "$" + strconv.Itoa(i)
			}
			fields[name] = val
		}
		if ts.IsZero() {
			ts = time.Now().UTC()
		}
		matches = append(matches, Match{
			RuleID:       cr.Rule.ID,
			Description:  cr.Rule.Description,
			Severity:     cr.SeverityUpper,
			Actions:      append([]string(nil), cr.Rule.Action...),
			Extracted:    fields,
			RawLine:      line,
			SourceFile:   sourceFile,
			LineNumber:   lineNo,
			TimestampUTC: ts,
		})
	}
	return matches
}
