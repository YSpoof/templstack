package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// contents returns the content of every generated file under dir, by its
// path below dir.
func contents(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	for name, f := range generated(t, dir) {
		files[name] = string(f.content)
	}
	return files
}

// removeGeneratedFiles removes every generated file under dir, so the next
// run writes all of them again; a hand-written one stays.
func removeGeneratedFiles(t *testing.T, dir string) {
	t.Helper()
	for name, f := range generated(t, dir) {
		if !strings.HasPrefix(string(f.content), "// Code generated") {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
}

// A directory followed by /... is the Go spelling of what the directory
// alone means, it and everything below it: ./... and ... are ., a/... is a.
// Each run starts from no generated file and writes the same bytes, with
// the same messages, as the directory alone; no argument is . too.
func TestGoPatternsAreTheirDirectory(t *testing.T) {
	dir := copyTree(t)
	for _, c := range []struct{ want, got []string }{
		{[]string{"."}, nil},
		{[]string{"."}, []string{"./..."}},
		{[]string{"."}, []string{"..."}},
		{[]string{"a"}, []string{"a/..."}},
		{[]string{"a", "b/sub"}, []string{"./a/...", "b/sub/..."}},
		{[]string{".."}, []string{"../..."}},
	} {
		at := dir
		if c.want[0] == ".." {
			at = filepath.Join(dir, "a")
		}
		removeGeneratedFiles(t, dir)
		wantStatus, wantErr := runIn(t, at, append([]string{"generate"}, c.want...)...)
		want := contents(t, dir)
		removeGeneratedFiles(t, dir)
		status, stderr := runIn(t, at, append([]string{"generate"}, c.got...)...)
		if status != wantStatus || stderr != wantErr || !maps.Equal(contents(t, dir), want) {
			t.Errorf("%q: status %d, standard error %q, files %v; want as %q: %d, %q, %v",
				c.got, status, stderr, slices.Sorted(maps.Keys(contents(t, dir))), c.want, wantStatus, wantErr, slices.Sorted(maps.Keys(want)))
		}
		if wantStatus != 0 || len(want) == 0 {
			t.Errorf("%q: status %d, %d files: the case proves nothing", c.want, wantStatus, len(want))
		}
	}
}

// The flags take the patterns as the directories they stand for: the same
// exit status and output.
func TestGoPatternsWithFlags(t *testing.T) {
	for _, flags := range [][]string{{"-explain"}, {"-explain=all"}, {"-explain=all", "-json"}, {"-mark"}} {
		var outs [2]string
		var statuses [2]int
		for i, root := range []string{".", "./..."} {
			dir := copyOf(t, "testdata/routetree")
			var stderr string
			statuses[i], outs[i], stderr = runOut(t, dir, append(append([]string{"generate"}, flags...), root)...)
			outs[i] += "\n--- standard error\n" + stderr
		}
		if statuses[0] != statuses[1] || outs[0] != outs[1] {
			t.Errorf("%q: ./... gives status %d and\n%s\nwant as .: %d and\n%s", flags, statuses[1], outs[1], statuses[0], outs[0])
		}
	}
}

// Overlapping arguments generate each package once, a problem is reported
// once: . a and ./... a/... as . alone.
func TestOverlappingArgumentsGenerateOnce(t *testing.T) {
	dir := copyTree(t)
	writeFiles(t, dir, map[string]string{"a/page.templ": "package a\n\n// Page greets name.\ntempl Page(name string) {\n\t<p>{ missing }</p>\n}\n"})
	for _, args := range [][]string{{"."}, {".", "a"}, {"./...", "a/..."}, {"a", "a/...", "."}} {
		status, stderr := runIn(t, dir, append([]string{"generate"}, args...)...)
		if want := "a/page.templ:5:7: undefined: missing\n"; status != 1 || stderr != want {
			t.Errorf("%q: status %d, standard error %q; want 1, %q", args, status, stderr, want)
		}
	}
}

// ... anywhere but as the whole last element is wrong usage, refused with
// what is accepted, before anything is generated.
func TestOtherPatternsRefused(t *testing.T) {
	dir := copyTree(t)
	before := generated(t, dir)
	for _, arg := range []string{"a...", "a/.../sub", ".../a", "b/sub...", "a/....", "..../..."} {
		status, stderr := runIn(t, dir, "generate", ".", arg)
		if status != 2 || !strings.Contains(stderr, arg+": ") || !strings.Contains(stderr, "dir/...") || !strings.Contains(stderr, "usage: templstack generate") {
			t.Errorf("%s: status %d, standard error %q", arg, status, stderr)
		}
		sameFiles(t, generated(t, dir), before)
	}
}
