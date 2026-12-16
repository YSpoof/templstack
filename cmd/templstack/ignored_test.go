package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// gitProject copies the route tree into a git repository of its own, whose
// .gitignore holds ignore, with no configuration of the machine in play.
func gitProject(t *testing.T, ignore string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := copyOf(t, "testdata/routetree")
	if out, err := exec.Command("git", "-C", dir, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	writeFiles(t, dir, map[string]string{".gitignore": ignore})
	return dir
}

// A project whose .gitignore holds the generated files gets one warning,
// naming the pattern and its file; the run succeeds.
func TestWarnsOfIgnoredOutput(t *testing.T) {
	dir := gitProject(t, "# from plain templ\n*_templ.go\n")
	status, stderr := runIn(t, dir, "generate")
	if status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	if n := strings.Count(stderr, "git ignores generated files"); n != 1 || !strings.Contains(stderr, ".gitignore:2:*_templ.go") {
		t.Errorf("want one warning naming .gitignore:2:*_templ.go, got:\n%s", stderr)
	}
}

// An un-ignore rule is no ignore rule: git prints it in -v mode too, and
// the warning must name only a rule that ignores.
func TestWarningSkipsNegations(t *testing.T) {
	t.Run("only negated", func(t *testing.T) {
		dir := gitProject(t, "*_templ.go\n!*_templ.go\n")
		if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != "" {
			t.Errorf("status %d, standard error %q; want 0 and nothing", status, stderr)
		}
	})
	t.Run("one negated and another ignored", func(t *testing.T) {
		// app_templ.go comes first in git's answer, as !app_templ.go.
		dir := gitProject(t, "*_templ.go\n!app_templ.go\n")
		status, stderr := runIn(t, dir, "generate")
		if status != 0 || strings.Count(stderr, "git ignores generated files") != 1 || !strings.Contains(stderr, "(.gitignore:1:*_templ.go)") {
			t.Errorf("status %d; want one warning naming .gitignore:1:*_templ.go, got:\n%s", status, stderr)
		}
	})
}

// Git runs where the generated files are: a root that is another
// repository than the working directory's, or none, is checked in its own.
func TestWarnsInTheRootsRepository(t *testing.T) {
	dir := gitProject(t, "*_templ.go\n")
	status, stderr := runIn(t, t.TempDir(), "generate", dir)
	if status != 0 || strings.Count(stderr, "git ignores generated files") != 1 {
		t.Errorf("status %d; want one warning, got:\n%s", status, stderr)
	}
}

// Output that git does not ignore, a directory outside a work tree and a
// machine without git give no warning.
func TestNoWarningOfIgnoredOutput(t *testing.T) {
	t.Run("not ignored", func(t *testing.T) {
		dir := gitProject(t, "*.log\n")
		if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != "" {
			t.Errorf("status %d, standard error %q; want 0 and nothing", status, stderr)
		}
	})
	t.Run("outside a work tree", func(t *testing.T) {
		dir := copyOf(t, "testdata/routetree") // git finds no repository below tmpRoot
		if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != "" {
			t.Errorf("status %d, standard error %q; want 0 and nothing", status, stderr)
		}
	})
	t.Run("no git", func(t *testing.T) {
		dir := gitProject(t, "*_templ.go\n")
		t.Setenv("PATH", t.TempDir())
		if status, stderr := runIn(t, dir, "generate"); status != 0 || stderr != "" {
			t.Errorf("status %d, standard error %q; want 0 and nothing", status, stderr)
		}
	})
}
