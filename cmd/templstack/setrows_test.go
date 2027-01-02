package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/templgen"
)

// setRow is a row of a table about sets: packages of its own, a kit among
// them (kitFiles), and what the run says of them.
type setRow struct {
	name  string
	files map[string]string
	dirs  []string // the packages the run is given
	want  []string // the row's setLines; its packages fail when one is an error
	says  string   // what its output holds too
}

// checkSetRows checks each of rows as checkSets does a tree of its own, with
// one run for all that generate and one for all that fail: a run type-checks
// the packages of this module that they import again, which takes seconds,
// and a package that fails keeps the warnings of the whole run back. Each row
// has a directory of its own, so no call counts for the kit of another. Keys
// of stored state are shared all the same: the generator compares them across
// the module, so a row that reuses a key of another with another type or
// initial value gets an error more when a handle declares either.
func checkSetRows(t *testing.T, rows []setRow) {
	t.Helper()
	tree := scratch(t)
	dirOf := func(i int) string { return fmt.Sprintf("c%02d", i) }
	args := map[bool][]string{}
	for i, row := range rows {
		dir := filepath.Join(tree, dirOf(i))
		writeFiles(t, dir, kitFiles(importPathOf(t, dir), row.files))
		for _, name := range row.dirs {
			args[fails(row.want)] = append(args[fails(row.want)], dirOf(i)+"/"+name)
		}
	}
	said := map[string]string{} // the lines about each row, without its directory
	for failing, dirs := range args {
		status, stderr := runIn(t, tree, append([]string{"generate"}, dirs...)...)
		if (status != 0) != failing || status > 1 {
			// The row at fault first: without the warnings held back, others fail too.
			var unwritten []string
			for i, row := range rows {
				if fails(row.want) == failing && len(unwrittenIn(t, filepath.Join(tree, dirOf(i)), row.dirs)) > 0 {
					unwritten = append(unwritten, row.name)
				}
			}
			t.Errorf("rows not generated: %q; status %d of the run over the rows that fail (%t), standard error\n%s", unwritten, status, failing, stderr)
		}
		for line := range strings.Lines(stderr) {
			dir, rest, _ := strings.Cut(line, "/")
			if !slices.ContainsFunc(dirs, func(d string) bool { return strings.HasPrefix(d, dir+"/") }) {
				if len(setLines(line)) > 0 {
					t.Errorf("a set of no row: %s", line)
				}
				continue
			}
			said[dir] += rest
		}
	}
	for i, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			output := said[dirOf(i)]
			got, want := strings.Join(setLines(output), "\n"), strings.Join(row.want, "\n")
			failed := unwrittenIn(t, filepath.Join(tree, dirOf(i)), row.dirs)
			if (len(failed) > 0) != fails(row.want) || got != want {
				t.Errorf("not generated %q, sets\n%s\nwant\n%s\nstandard error\n%s", failed, got, want, output)
			}
			if !strings.Contains(output, row.says) {
				t.Errorf("the output does not say %q:\n%s", row.says, output)
			}
		})
	}
}

// fails reports whether a line of want, lines of setLines, is an error.
func fails(want []string) bool {
	return slices.ContainsFunc(want, func(line string) bool { return !strings.Contains(line, "warning: ") })
}

// unwrittenIn returns the packages dirs of tree with a template that has no
// generated file: those that failed in the one run over the fresh tree.
func unwrittenIn(t *testing.T, tree string, dirs []string) []string {
	t.Helper()
	var failed []string
	for _, dir := range dirs {
		templates, err := filepath.Glob(filepath.Join(tree, dir, "*"+templgen.TemplateExt))
		if err != nil || len(templates) == 0 {
			t.Fatalf("%s: no template (%v)", dir, err)
		}
		if slices.ContainsFunc(templates, func(path string) bool {
			_, err := os.Stat(strings.TrimSuffix(path, templgen.TemplateExt) + templgen.OutputSuffix)
			return errors.Is(err, fs.ErrNotExist)
		}) {
			failed = append(failed, dir)
		}
	}
	return failed
}
