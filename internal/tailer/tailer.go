package tailer

import (
	"bufio"
	"context"
	"io"
	"os"
	"strings"
	"time"
)

type TailEvent struct {
	Line   string
	File   string
	LineNo int
}

type Tailer struct {
	PollInterval time.Duration
}

func New(poll time.Duration) *Tailer {
	if poll <= 0 {
		poll = 500 * time.Millisecond
	}
	return &Tailer{PollInterval: poll}
}

// Tail streams appended lines of a file. If fromEnd is true, start at current end.
func (t *Tailer) Tail(ctx context.Context, path string, fromEnd bool, out chan<- TailEvent) error {
	var f *os.File
	var err error
	reopen := func() error {
		if f != nil {
			_ = f.Close()
		}
		f, err = os.Open(path)
		if err != nil {
			return err
		}
		if fromEnd {
			if _, err := f.Seek(0, io.SeekEnd); err != nil {
				return err
			}
		}
		return nil
	}
	if err := reopen(); err != nil {
		return err
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	var lastSize int64
	if st, err := f.Stat(); err == nil {
		lastSize = st.Size()
	}
	lineNo := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		line, err := reader.ReadString('\n')
		if err == nil {
			lineNo++
			out <- TailEvent{Line: strings.TrimRight(line, "\r\n"), File: path, LineNo: lineNo}
			continue
		}
		if err == io.EOF {
			time.Sleep(t.PollInterval)
			// check rotation/truncate
			if st, statErr := os.Stat(path); statErr == nil {
				if st.Size() < lastSize { // truncated
					_ = reopen()
					reader = bufio.NewReader(f)
				}
				lastSize = st.Size()
			}
			continue
		}
		// other errors: reopen and continue
		_ = reopen()
		reader = bufio.NewReader(f)
	}
}
