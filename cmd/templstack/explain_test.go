package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/templgen"
)

// inMemory generates the trees under roots, relative to the repository's
// root, in memory, as templstack generate does before it writes, and
// returns the command, whose generator holds the page check's verdicts,
// the directories and the files generated for each. It writes nothing. The
// stylesheet files are left out (noStyles).
func inMemory(roots ...string) (c *command, dirs []string, results map[string]map[string][]byte, failure string) {
	wd, err := filepath.EvalSymlinks(filepath.Join("..", ".."))
	if err == nil {
		wd, err = filepath.Abs(wd)
	}
	if err != nil {
		return nil, nil, nil, err.Error()
	}
	var stderr bytes.Buffer
	c = &command{wd: wd, stderr: &stderr, gen: templgen.NewRun(), noStyles: true}
	dirs = c.packageDirs(roots)
	links, linkImports := c.treeLinks(dirs)
	for dir := range links {
		if !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	slices.Sort(dirs)
	g, err := newGraph(dirs, linkImports)
	if err != nil {
		return nil, nil, nil, err.Error()
	}
	results, failed := c.generate(context.Background(), g, links)
	if c.failed || len(failed) > 0 {
		return nil, nil, nil, "generation failed:\n" + stderr.String()
	}
	return c, dirs, results, ""
}

// repo is the in-memory run over the repository's trees, made once for
// the tests that read it.
var repo struct {
	once    sync.Once
	c       *command
	dirs    []string
	results map[string]map[string][]byte
	failure string
}

// repository returns the in-memory run over internal/integration and
// examples.
func repository(t *testing.T) (*command, []string, map[string]map[string][]byte) {
	t.Helper()
	repo.once.Do(func() {
		repo.c, repo.dirs, repo.results, repo.failure = inMemory("internal/integration", "examples")
	})
	if repo.failure != "" {
		t.Fatal(repo.failure)
	}
	return repo.c, repo.dirs, repo.results
}

// checkGolden compares got with the file golden; UPDATE_GOLDEN=1 writes it.
func checkGolden(t *testing.T, golden string, got []byte) {
	t.Helper()
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(golden, got, 0o666); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("got\n%s\nwant (%s)\n%s", got, golden, want)
	}
}

// templstack generate -explain prints the verdict of each page of a tree
// with a page per verdict: testdata/explain.golden.
func TestExplain(t *testing.T) {
	c, _, _, failure := inMemory("internal/templgen/testdata/pageviews")
	if failure != "" {
		t.Fatal(failure)
	}
	var out bytes.Buffer
	c.explain(&out)
	checkGolden(t, "testdata/explain.golden", out.Bytes())
}

// The pages of the examples that have a view, whether each navigates in
// the browser or why not, and how many of all: a page that silently stops
// qualifying, or starts to, changes testdata/examples_views.golden.
func TestExamplesPageViews(t *testing.T) {
	c, _, _ := repository(t)
	verdicts := c.gen.Verdicts()
	examples := filepath.Join(c.wd, "examples") + string(filepath.Separator)
	var out bytes.Buffer
	views, navigable, pages := 0, 0, 0
	for _, tree := range c.gen.Trees() {
		if !strings.HasPrefix(tree.Root+string(filepath.Separator), examples) {
			continue
		}
		for _, p := range tree.Pages {
			pages++
			verdict, ok := strings.CutPrefix(pageVerdict(p, verdicts), "view; ")
			if !ok {
				continue
			}
			views++
			if verdict == "navigable" {
				navigable++
			}
			out.WriteString(c.rel(tree.Root) + "  " + p.Pattern + "  " + p.Component + "  " + verdict + "\n")
		}
	}
	fmt.Fprintf(&out, "pages with a view: %d of %d, navigable: %d\n", views, pages, navigable)
	checkGolden(t, "testdata/examples_views.golden", out.Bytes())
}
