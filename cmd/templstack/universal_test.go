package main

import (
	"bytes"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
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

// plainRun is what the tests read of the in-memory run over one root
// without collecting stops: the pages that break the universal rule, each
// as its file and classes, the generated files, the render keys by
// component (templgen.Generator.RenderKeys), and the failure.
type plainRun struct {
	violations []string
	results    map[string]map[string][]byte
	renderKeys map[string][]templgen.RenderKey
	failure    string
}

// violationLines returns the pages of c that break the universal rule.
func violationLines(c *command) []string {
	var lines []string
	for _, v := range c.violations {
		lines = append(lines, c.rel(v.File)+"  "+strings.Join(pageClasses(v), ", "))
	}
	return lines
}

// fixtureRuns holds the plain run of each root, made once for the tests
// that read it (a run type-checks the root's packages). It keeps no
// command: a command holds its generator, with every package it loaded.
var fixtureRuns = map[string]plainRun{}

// plainOf returns the plain run over root, made once.
func plainOf(root string) plainRun {
	if run, ok := fixtureRuns[root]; ok {
		return run
	}
	c, _, results, failure := inMemory(root)
	run := plainRun{results: results, failure: failure}
	if c != nil {
		run.violations, run.renderKeys = violationLines(c), c.gen.RenderKeys()
	}
	fixtureRuns[root] = run
	return run
}

// fixtureAndGeneratorRoots returns fixtureRoots and the generator's
// fixtures (internal/templgen/testdata/*).
func fixtureAndGeneratorRoots(t *testing.T) []string {
	fixtures, err := filepath.Glob("../../internal/templgen/testdata/*")
	if err != nil {
		t.Fatal(err)
	}
	roots := slices.Clone(fixtureRoots)
	for _, f := range fixtures {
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
	for _, root := range fixtureRoots {
		run := plainOf(root)
		if run.failure != "" {
			t.Fatalf("%s: %s", root, run.failure)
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
	for _, root := range fixtureAndGeneratorRoots(t) {
		plain := plainOf(root)
		gen := templgen.NewRun()
		gen.CollectStops()
		_, _, collected, failure := inMemoryWith(gen, root)
		if failure != plain.failure {
			t.Errorf("%s: failure %q, without collecting %q", root, failure, plain.failure)
		}
		sameResults(t, root, collected, plain.results)
	}
}

// sameResults reports a file of got that differs from want's.
func sameResults(t *testing.T, what string, got, want map[string]map[string][]byte) {
	t.Helper()
	n := 0
	for dir, files := range want {
		for name, content := range files {
			n++
			if !bytes.Equal(got[dir][name], content) {
				t.Errorf("%s: %s differs when collecting", what, filepath.Join(dir, name))
			}
		}
		if len(got[dir]) != len(files) {
			t.Errorf("%s: %s: %d files, %d without collecting", what, dir, len(got[dir]), len(files))
		}
	}
	if len(got) != len(want) {
		t.Errorf("%s: %d directories, %d without collecting", what, len(got), len(want))
	}
	t.Logf("%s: %d files", what, n)
}
