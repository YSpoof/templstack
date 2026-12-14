package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

// TestCommittedCodeIsCurrent generates the trees of the repository in
// memory, as templstack generate does before it writes, and fails when a
// committed generated file differs from what the run gives, is missing, or
// would be removed. It writes nothing. The stylesheet files are left out
// (noStyles): building them needs the Tailwind compiler; the integration
// application's TestStyles checks the stylesheet's rules. The fix for a
// failure is the generator run, for example
//
//	scripts/capped.sh go run ./cmd/templstack generate internal/integration
func TestCommittedCodeIsCurrent(t *testing.T) {
	wd, err := filepath.EvalSymlinks(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if wd, err = filepath.Abs(wd); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	c := &command{wd: wd, stderr: &stderr, gen: templgen.NewRun(), noStyles: true}
	dirs := c.packageDirs([]string{"internal/integration", "examples"})
	links, linkImports := c.treeLinks(dirs)
	for dir := range links {
		if !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	slices.Sort(dirs)
	g, err := newGraph(dirs, linkImports)
	if err != nil {
		t.Fatal(err)
	}
	results, failed := c.generate(context.Background(), g, links)
	if c.failed || len(failed) > 0 {
		t.Fatalf("generation failed:\n%s", stderr.String())
	}

	for _, dir := range dirs {
		for name, want := range results[dir] {
			got, err := os.ReadFile(filepath.Join(dir, name))
			switch {
			case err != nil:
				t.Errorf("%s: %v", c.rel(filepath.Join(dir, name)), err)
			case !bytes.Equal(got, want):
				t.Errorf("%s: not what templstack generate writes now", c.rel(filepath.Join(dir, name)))
			}
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			path := filepath.Join(dir, entry.Name())
			if results[dir][entry.Name()] == nil && wouldRemove(t, path) {
				t.Errorf("%s: templstack generate would remove it", c.rel(path))
			}
		}
	}
}

// wouldRemove reports whether path is a generated file, other than a
// stylesheet file, that a run which did not generate it removes: the
// output of a template that is gone, or a route or links file.
func wouldRemove(t *testing.T, path string) bool {
	t.Helper()
	name := filepath.Base(path)
	if templgen.IsOutput(name) {
		stale, err := templgen.Stale(path)
		if err != nil {
			t.Fatal(err)
		}
		return stale
	}
	if name != routes.FileName && name != routes.LinksFileName {
		return false
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.HasPrefix(string(content), routes.Header)
}
