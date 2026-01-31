package analyzer

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"cli-log-tool/internal/reporter"
	"cli-log-tool/internal/rules"
	"cli-log-tool/internal/tailer"
)

func AnalyzeFiles(rs *rules.RuleSet, files []string, rep *reporter.Reporter, dry bool) error {
	for _, file := range files {
		if strings.TrimSpace(file) == "" {
			continue
		}
		f, err := os.Open(file)
		if err != nil {
			return fmt.Errorf("open %s: %w", file, err)
		}
		scanner := bufio.NewScanner(f)
		lineNo := 0
		for scanner.Scan() {
			lineNo++
			line := scanner.Text()
			for _, m := range rs.MatchLine(line, file, lineNo) {
				rep.ApplyActions(m, dry)
			}
		}
		if err := scanner.Err(); err != nil {
			_ = f.Close()
			return fmt.Errorf("scan %s: %w", file, err)
		}
		_ = f.Close()
	}
	return nil
}

func TailFiles(ctx context.Context, rs *rules.RuleSet, files []string, rep *reporter.Reporter, dry bool) error {
	out := make(chan tailer.TailEvent, 1024)
	var wg sync.WaitGroup
	for _, file := range files {
		ff := strings.TrimSpace(file)
		if ff == "" {
			continue
		}
		wg.Add(1)
		go func(p string) {
			defer wg.Done()
			t := tailer.New(500 * time.Millisecond) // 500ms
			_ = t.Tail(ctx, p, true, out)
		}(ff)
	}
	// close out when all tailers exit
	go func() {
		wg.Wait()
		close(out)
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-out:
			if !ok {
				return nil
			}
			for _, m := range rs.MatchLine(ev.Line, ev.File, ev.LineNo) {
				rep.ApplyActions(m, dry)
			}
		}
	}
}
