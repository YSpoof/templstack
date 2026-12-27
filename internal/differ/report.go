package differ

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"text/tabwriter"
	"time"
)

// mark is "=" for an equal comparison, "≠" for a difference.
func mark(difference string) string {
	if difference == "" {
		return "="
	}
	return "≠"
}

// line returns the row's cells of the report table.
func (r row) line(tree string) string {
	cells := []string{tree, r.page}
	switch {
	case r.skip != "" && r.listed == "":
		return strings.Join(append(cells, "NOT COMPARED, no Skip in the list: "+r.skip), "\t")
	case r.skip != "":
		return strings.Join(append(cells, "skipped ("+r.listed+"): "+r.skip), "\t")
	}
	how := "link"
	if !r.linked {
		how = "added link"
	}
	after := "-"
	if r.a.acted != "" || r.b.acted != "" {
		after = mark(r.cmp.after)
	}
	verdict := "equal"
	switch {
	case len(r.beyond) > 0:
		verdict = "DIFFERENT beyond its known entry"
	case len(r.defects()) > 0 && r.known != "":
		verdict = "known difference"
	case len(r.defects()) > 0:
		verdict = "DIFFERENT"
	case r.known != "" && r.sometimes:
		verdict = "equal (time-driven known entry)"
	case r.known != "":
		verdict = "EQUAL: remove its known entry"
	case r.listed != "":
		verdict = "COMPARED: remove its Skip"
	}
	return strings.Join(append(cells, r.target, r.start+" ("+how+")",
		r.a.render()+"/"+r.a.nav.Swap, r.b.render()+"/"+r.b.nav.Swap,
		mark(r.cmp.markup), mark(r.cmp.ids), mark(r.cmp.title), after, verdict), "\t")
}

// report logs the tree's table and the details of every difference, and
// writes them to .templstack/differ/TREE.txt (TREE as fileName writes it)
// at the module's root, then .templstack/differ-report.txt as every
// tree's file, in name order.
func report(t *testing.T, tree string, rows []row, took time.Duration) {
	t.Helper()
	var out bytes.Buffer
	fmt.Fprintf(&out, "== %s (%s, %s)\n", tree, time.Now().Format(time.DateTime), took.Round(time.Second))
	w := tabwriter.NewWriter(&out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "tree\tpage\turl\tstart\tA render/swap\tB render/swap\tmarkup\tids\ttitle\tafter interaction\tverdict")
	for _, r := range rows {
		fmt.Fprintln(w, r.line(tree))
	}
	w.Flush()
	for _, r := range rows {
		defects := r.defects()
		if len(defects) == 0 && r.a.acted == "" && len(r.b.errors) == 0 && !r.sometimes {
			continue
		}
		fmt.Fprintf(&out, "-- %s %s (%s -> %s)\n", tree, r.page, r.start, r.target)
		if r.a.acted != "" {
			fmt.Fprintf(&out, "   interaction: %s\n", r.a.acted)
		}
		for _, d := range defects {
			fmt.Fprintf(&out, "   %s\n", d)
		}
		if r.known != "" {
			fmt.Fprintf(&out, "   known: %s\n", r.known)
		}
		for _, d := range r.beyond {
			fmt.Fprintf(&out, "   beyond the known entry: %s\n", d)
		}
		if len(defects) > 0 {
			fmt.Fprintf(&out, "   requests: server run [%s], browser run [%s]\n", r.a.requests, r.b.requests)
			fmt.Fprintf(&out, "   warm-up: server run %s; browser run %s\n", strings.Join(r.a.steps, ", "), strings.Join(r.b.steps, ", "))
		}
		if len(r.a.errors) > 0 {
			fmt.Fprintf(&out, "   server run errors: %s\n", shortErrors(r.a.errors))
		}
		if len(r.b.errors) > 0 {
			fmt.Fprintf(&out, "   browser run errors: %s\n", shortErrors(r.b.errors))
		}
	}
	t.Logf("\n%s", out.String())
	root, err := moduleRoot()
	if err != nil {
		t.Logf("no report file: %v", err)
		return
	}
	dir := filepath.Join(root, ".templstack", "differ")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Logf("no report file: %v", err)
		return
	}
	dump(t, filepath.Join(dir, "regions"), tree, rows)
	if err := writeReport(filepath.Dir(dir), tree, out.Bytes()); err != nil {
		t.Logf("no report file: %v", err)
	}
}

// reportWait is how long a writer of the report waits for another's lock
// file before it takes the lock for one that a killed run left.
const reportWait = 10 * time.Second

// writeReport writes data as tree's file dir/differ/TREE.txt and every
// tree's file, in name order, as dir/differ-report.txt. Packages that run at
// once (E2E_P, scripts/e2e.sh) write it too: a lock file orders the writers,
// and the report is renamed into place, so no reader sees half of it.
func writeReport(dir, tree string, data []byte) error {
	defer lockFile(filepath.Join(dir, "differ-report.lock"), reportWait)()
	trees := filepath.Join(dir, "differ")
	if err := os.WriteFile(filepath.Join(trees, fileName.Replace(tree)+".txt"), data, 0o644); err != nil {
		return err
	}
	names, _ := filepath.Glob(filepath.Join(trees, "*.txt"))
	slices.Sort(names)
	var all bytes.Buffer
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err == nil {
			all.Write(data)
			all.WriteString("\n")
		}
	}
	temp, err := os.CreateTemp(dir, "differ-report-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name()) // gone already once renamed
	_, err = temp.Write(all.Bytes())
	if err := errors.Join(err, temp.Chmod(0o644), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), filepath.Join(dir, "differ-report.txt"))
}

// lockFile creates the file path, waiting while another holds it, and returns
// what removes it. After wait it gives up waiting and the caller goes on:
// a stale lock never fails a test, and goes with the caller's.
func lockFile(path string, wait time.Duration) (unlock func()) {
	for start := time.Now(); time.Since(start) < wait; time.Sleep(10 * time.Millisecond) {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			file.Close()
			break
		}
	}
	return func() { os.Remove(path) }
}

// moduleRoot returns the directory of go.mod above the working directory.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod above the working directory")
		}
		dir = parent
	}
}

// fileName writes a tree's directory or a page's pattern in a file name,
// one name per path: its slashes made underscores, an underscore and a
// percent sign escaped as in a URL, every other character, a wildcard's
// braces included, kept.
var fileName = strings.NewReplacer("%", "%25", "_", "%5F", "/", "_")

// dump writes each run's regions, raw and in the check's markup, with the
// kept nodes and the head region's elements, to
// dir/TREE/PAGE.MODE.txt (TREE and PAGE as fileName writes them; a
// directory per tree, so that no tree's and page's names make another's),
// for reading a difference.
func dump(t *testing.T, dir, tree string, rows []row) {
	t.Helper()
	dir = filepath.Join(dir, fileName.Replace(tree))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Logf("no regions: %v", err)
		return
	}
	for _, r := range rows {
		for mode, o := range map[string]outcome{"server": r.a, "browser": r.b} {
			var out strings.Builder
			for _, s := range []struct {
				name string
				snap *snap
			}{{"before", o.before}, {"after " + o.acted, o.after}} {
				if s.snap == nil {
					continue
				}
				markup := "unavailable"
				if s.snap.Markup != nil {
					markup = *s.snap.Markup
				}
				fmt.Fprintf(&out, "== %s %q at %s\n-- raw\n%s\n-- markup\n%s\n-- kept nodes\n%v\n-- head region\n%s\n", s.name, s.snap.Title, s.snap.Path, s.snap.Raw, markup, s.snap.Kept, s.snap.Head)
			}
			os.WriteFile(filepath.Join(dir, fileName.Replace(r.page)+"."+mode+".txt"), []byte(out.String()), 0o644)
		}
	}
}
