package differ

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// The packages of one run end at once and each writes its tree's report: the
// combined report holds every tree, and no reader sees half of one.
func TestDifferReportsWrittenAtOnce(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "differ"), 0o755); err != nil {
		t.Fatal(err)
	}
	const trees = 8
	section := func(i int) string {
		return fmt.Sprintf("== tree%d\n%s== end%d\n", i, strings.Repeat(fmt.Sprintf("row of tree%d\n", i), 4000), i)
	}
	// whole reports whether report is sections alone, each complete.
	whole := func(report string) bool {
		for i := range trees {
			report = strings.Replace(report, section(i)+"\n", "", 1)
		}
		return report == ""
	}
	for round := range 10 {
		var writers, reader sync.WaitGroup
		done := make(chan struct{})
		reader.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				if data, err := os.ReadFile(filepath.Join(dir, "differ-report.txt")); err == nil && !whole(string(data)) {
					t.Errorf("round %d: a torn report of %d bytes", round, len(data))
					return
				}
			}
		})
		for i := range trees {
			writers.Go(func() {
				if err := writeReport(dir, fmt.Sprint("tree", i), []byte(section(i))); err != nil {
					t.Error(err)
				}
			})
		}
		writers.Wait()
		close(done)
		reader.Wait()
		data, err := os.ReadFile(filepath.Join(dir, "differ-report.txt"))
		if err != nil {
			t.Fatal(err)
		}
		for i := range trees {
			if !strings.Contains(string(data), section(i)) {
				t.Errorf("round %d: the report lacks tree%d", round, i)
			}
		}
		if t.Failed() {
			return
		}
		// The next round starts without any tree's file.
		if err := os.RemoveAll(filepath.Join(dir, "differ")); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dir, "differ-report.txt")); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, "differ"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// A lock file left by a killed run delays a writer and no more, and is gone
// once the writer is done.
func TestDifferReportStaleLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	lockFile(path, 50*time.Millisecond)()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the stale lock stays: %v", err)
	}
}
