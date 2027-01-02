package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/templgen"
)

// fixtureRoots are the directories with generated code that the repository
// holds besides examples and internal/integration (repository) and the
// generator's fixtures (internal/templgen/testdata), and those of this
// command's tests. TestFixtureRootsComplete fails for one that is missing.
var fixtureRoots = []string{
	"ui/uitest/internal/fixture", "ui/uitest/internal/other", "ui/uitest/internal/gated", "browser/e2e",
	"internal/perf", "internal/coherence", "internal/gate", "cmd/templstack/testdata/tree", "cmd/templstack/testdata/routetree",
	"ui/uitest/internal/markform/plain", "ui/uitest/internal/markform/marked", "ui/uitest/internal/shardheld", "internal/differ/testdata/landing",
	"internal/differ/testdata/drift", "internal/browsercases", "internal/routes/handlertest/testdata/csrlayout", "internal/templgen/pagetest",
	"ui/uitest/internal/slashed", "ui/uitest/internal/args", "ui/uitest/internal/owned", "ui/uitest/internal/slasherr", "ui/uitest/internal/ownedup", "ui/uitest/internal/hidden",
	"ui/uitest/internal/refresh",
}

// Every directory of the repository with committed generated code (each
// generated package has its templgen.FormsFile) lies under a root that
// TestRepositoryUniversal and TestCollectingChangesNothing read, so a new
// fixture cannot stay out of them unnoticed.
func TestFixtureRootsComplete(t *testing.T) {
	out, err := exec.Command("git", "-C", "../..", "ls-files", "--", "*"+templgen.FormsFile).Output()
	if err != nil {
		t.Skipf("the committed files are not known: %v", err)
	}
	roots := append([]string{"examples", "internal/integration", "internal/templgen/testdata"}, fixtureRoots...)
	for _, file := range strings.Fields(string(out)) {
		dir := path.Dir(file)
		if !slices.ContainsFunc(roots, func(root string) bool { return dir == root || strings.HasPrefix(dir, root+"/") }) {
			t.Errorf("%s holds generated code and is under no root of fixtureRoots", dir)
		}
	}
}

// rootRun is what the tests read of the in-memory run over one root: the
// pages that break the universal rule, each as its file and classes, the
// generated files, the render keys by component
// (templgen.Generator.RenderKeys), and the failure, which is a panic's when
// panicked. It keeps no command: a command holds its generator, with every
// package it loaded. A run that collects stops keeps the differences of its
// files from those of the run that does not, and neither files nor keys.
type rootRun struct {
	violations  []string
	results     map[string]map[string][]byte
	renderKeys  map[string][]templgen.RenderKey
	failure     string
	panicked    bool
	differences []string
}

// runOver returns the run over root with the generator gen.
func runOver(gen *templgen.Generator, root string) rootRun {
	c, _, results, failure := inMemoryWith(gen, root)
	run := rootRun{results: results, failure: failure}
	if c != nil {
		run.violations, run.renderKeys = violationLines(c), c.gen.RenderKeys()
	}
	return run
}

// violationLines returns the pages of c that break the universal rule.
func violationLines(c *command) []string {
	var lines []string
	for _, v := range c.violations {
		lines = append(lines, c.rel(v.File)+"  "+strings.Join(pageClasses(v), ", "))
	}
	return lines
}

// fillers is the number of runs a runCache makes at once: two, since the
// tests have two cores (scripts/capped.sh) and every run type-checks the
// module's packages itself, in a memory cap of 1 GiB that this package
// shares with the three that are tested beside it (scripts/test.sh).
const fillers = 2

// runCache holds the run over each root, made once.
type runCache struct {
	mu   sync.Mutex
	runs map[string]rootRun
}

// fixtureRuns are the runs that collect no stops, for the tests that read
// them (a run type-checks the root's packages).
var fixtureRuns runCache

// fill makes the runs over those of roots that have none yet with run,
// which it calls on several goroutines, once for each root.
func (c *runCache) fill(roots []string, run func(root string) rootRun) {
	missing := make(chan string, len(roots))
	c.mu.Lock()
	if c.runs == nil {
		c.runs = map[string]rootRun{}
	}
	for i, root := range roots {
		if _, made := c.runs[root]; !made && !slices.Contains(roots[:i], root) {
			missing <- root
		}
	}
	c.mu.Unlock()
	close(missing)
	var wg sync.WaitGroup
	for range fillers {
		wg.Go(func() {
			for root := range missing {
				made := recovered(root, run)
				c.mu.Lock()
				c.runs[root] = made
				c.mu.Unlock()
			}
		})
	}
	wg.Wait()
}

// recovered returns run(root), or a panic in it as the root's failure: one
// outside the test's goroutine would end the test binary.
func recovered(root string, run func(root string) rootRun) (made rootRun) {
	defer func() {
		if p := recover(); p != nil {
			made = rootRun{failure: fmt.Sprintf("%s: panic: %v\n%s", root, p, debug.Stack()), panicked: true}
		}
	}()
	return run(root)
}

// of fills c for roots and returns their runs in the order of roots. A run
// that panicked fails the test here, so callers pass over it.
func (c *runCache) of(t testing.TB, roots []string, run func(root string) rootRun) []rootRun {
	t.Helper()
	c.fill(roots, run)
	c.mu.Lock()
	defer c.mu.Unlock()
	runs := make([]rootRun, len(roots))
	for i, root := range roots {
		if runs[i] = c.runs[root]; runs[i].panicked {
			t.Error(runs[i].failure)
		}
	}
	return runs
}

// plainRuns returns the runs over roots that collect no stops, in the order
// of roots, each made once for all tests.
func plainRuns(t *testing.T, roots []string) []rootRun {
	t.Helper()
	return fixtureRuns.of(t, roots, func(root string) rootRun { return runOver(templgen.NewRun(), root) })
}

// fixtureAndGeneratorRoots returns fixtureRoots and the generator's
// fixtures (internal/templgen/testdata/*). It leaves out the trees named
// tmp*: the generator's tests, which run at the same time, make and remove
// them, and one of them may be half written or gone when it is read.
func fixtureAndGeneratorRoots(t *testing.T) []string {
	fixtures, err := filepath.Glob("../../internal/templgen/testdata/*")
	if err != nil {
		t.Fatal(err)
	}
	roots := slices.Clone(fixtureRoots)
	for _, f := range fixtures {
		if strings.HasPrefix(filepath.Base(f), "tmp") {
			continue
		}
		roots = append(roots, strings.TrimPrefix(filepath.ToSlash(f), "../../"))
	}
	return roots
}

// TestRepositoryUniversal fails for every page of the repository's route
// trees that breaks the universal rule: rewrite the page, or mark it
// //templstack:server with its reason. (With the rule's switch off the
// pages are only logged.)
func TestRepositoryUniversal(t *testing.T) {
	c, _, _ := repository(t)
	lines := violationLines(c)
	for i, run := range plainRuns(t, fixtureRoots) {
		if run.panicked {
			continue
		}
		if run.failure != "" {
			t.Fatalf("%s: %s", fixtureRoots[i], run.failure)
		}
		lines = append(lines, run.violations...)
	}
	report := t.Errorf
	if !universalRule {
		report = t.Logf
	}
	for _, line := range lines {
		report("%s", line)
	}
	t.Logf("%d pages are not universal", len(lines))
}

// Collecting every stop of every template (-explain=all, and the stopped
// and marked pages' that the universal rule reads) changes no generated
// byte: each tree of the repository and each fixture of the generator
// generates the same files, or fails the same way, with and without it.
func TestCollectingChangesNothing(t *testing.T) {
	_, _, results := repository(t)
	gen := templgen.NewRun()
	gen.CollectStops()
	_, _, collected, failure := inMemoryWith(gen, "internal/integration", "examples")
	if failure != "" {
		t.Fatal(failure)
	}
	sameResults(t, "examples, internal/integration", collected, results)
	roots := fixtureAndGeneratorRoots(t)
	plain := plainRuns(t, roots)
	collecting := new(runCache).of(t, roots, func(root string) rootRun {
		gen := templgen.NewRun()
		gen.CollectStops()
		_, _, collected, failure := inMemoryWith(gen, root)
		want := plain[slices.Index(roots, root)].results
		return rootRun{failure: failure, differences: differences(root, collected, want)}
	})
	for i, run := range collecting {
		if run.panicked || plain[i].panicked {
			continue
		}
		if run.failure != plain[i].failure {
			t.Errorf("%s: failure %q, without collecting %q", roots[i], run.failure, plain[i].failure)
		}
		reportDifferences(t, roots[i], run.differences, plain[i].results)
	}
}

// sameResults reports a file of got that differs from want's.
func sameResults(t *testing.T, what string, got, want map[string]map[string][]byte) {
	t.Helper()
	reportDifferences(t, what, differences(what, got, want), want)
}

// reportDifferences fails the test for each of lines, the differences from
// want, and logs how many files want has.
func reportDifferences(t *testing.T, what string, lines []string, want map[string]map[string][]byte) {
	t.Helper()
	for _, line := range lines {
		t.Error(line)
	}
	n := 0
	for _, files := range want {
		n += len(files)
	}
	t.Logf("%s: %d files", what, n)
}

// differences returns a line for each file of got that differs from want's.
func differences(what string, got, want map[string]map[string][]byte) []string {
	var lines []string
	for dir, files := range want {
		for name, content := range files {
			if !bytes.Equal(got[dir][name], content) {
				lines = append(lines, fmt.Sprintf("%s: %s differs", what, filepath.Join(dir, name)))
			}
		}
		if len(got[dir]) != len(files) {
			lines = append(lines, fmt.Sprintf("%s: %s: %d files, want %d", what, dir, len(got[dir]), len(files)))
		}
	}
	if len(got) != len(want) {
		lines = append(lines, fmt.Sprintf("%s: %d directories, want %d", what, len(got), len(want)))
	}
	return lines
}
