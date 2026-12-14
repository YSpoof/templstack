package main

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An interrupted run writes nothing and fails; a finished one leaves
// no temporary file behind.
func TestInterruptedRunWritesNothing(t *testing.T) {
	dir := blogTree(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stdout, stderr bytes.Buffer
	if status := run(ctx, []string{"generate"}, dir, &stdout, &stderr); status != 1 || !strings.Contains(stderr.String(), "interrupted") {
		t.Errorf("status %d, standard error %q", status, stderr.String())
	}
	if files := generated(t, dir); len(files) != 0 {
		t.Errorf("an interrupted run wrote %d files", len(files))
	}
	if status, out := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, out)
	}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && strings.HasPrefix(d.Name(), ".templstack-") {
			t.Errorf("temporary file left: %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A temporary file left by a killed run is removed; files that only
// look similar are left alone.
func TestLeftoverTemporaryFilesRemoved(t *testing.T) {
	dir := copyOf(t, "testdata/routetree")
	writeFiles(t, dir, map[string]string{
		"posts/.templstack-123456.tmp": "half",
		"posts/.templstack-abc.tmp":    "not ours",
		"posts/templstack-1.tmp":       "not ours",
	})
	if err := os.Mkdir(filepath.Join(dir, "posts", ".templstack-7.tmp"), 0o777); err != nil {
		t.Fatal(err)
	}
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "posts/.templstack-123456.tmp")); !os.IsNotExist(err) {
		t.Errorf("the leftover is still there (%v)", err)
	}
	for _, name := range []string{"posts/.templstack-abc.tmp", "posts/templstack-1.tmp", "posts/.templstack-7.tmp"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s was removed: %v", name, err)
		}
	}
}

// A rewritten file keeps its mode; a new file gets what os.Create
// gives.
func TestFileModes(t *testing.T) {
	dir := copyOf(t, "testdata/routetree")
	probe := filepath.Join(dir, "probe")
	f, err := os.Create(probe)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	created := modeOf(t, probe)
	if err := os.Remove(probe); err != nil {
		t.Fatal(err)
	}
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	post := filepath.Join(dir, "posts/post_templ.go")
	if got := modeOf(t, post); got != created {
		t.Errorf("new file mode %v, want %v", got, created)
	}
	if err := os.Chmod(post, 0o600); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{"posts/post.templ": "package posts\n\n//templstack:page\ntempl Post(id int) {\n\t<p>post number { id }</p>\n}\n"})
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	if got := modeOf(t, post); got != 0o600 {
		t.Errorf("rewritten file mode %v, want 0600", got)
	}
}

// A generated file that is a symbolic link and must change is replaced by
// a regular file: the command never writes through a link, so the link's
// target, which may lie outside the walk, is left as it was.
func TestLinkedGeneratedFileReplaced(t *testing.T) {
	dir := copyOf(t, "testdata/routetree")
	target := dir + "-target"
	if err := os.MkdirAll(target, 0o777); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(target) })
	const old = "package posts\n"
	writeFiles(t, target, map[string]string{"post_templ.go": old})
	post := filepath.Join(dir, "posts/post_templ.go")
	if err := os.Remove(post); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(target, "post_templ.go"), post); err != nil {
		t.Fatal(err)
	}
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	if info, err := os.Lstat(post); err != nil || !info.Mode().IsRegular() {
		t.Errorf("generated file is not a regular file: %v, %v", info, err)
	}
	if got, err := os.ReadFile(post); err != nil || !strings.Contains(string(got), "func Post(") {
		t.Errorf("generated file not written (%v):\n%s", err, got)
	}
	if got, err := os.ReadFile(filepath.Join(target, "post_templ.go")); err != nil || string(got) != old {
		t.Errorf("link target changed (%v): %q", err, got)
	}
}

// A run interrupted between two files of the write phase writes no
// more files; the files written are whole, and no temporary file is left.
func TestInterruptedDuringWritePhase(t *testing.T) {
	dir := copyOf(t, "testdata/routetree")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	betweenFiles = func() {
		if calls++; calls == 2 {
			cancel() // after the first file
		}
	}
	t.Cleanup(func() { betweenFiles = nil })
	var stdout, stderr bytes.Buffer
	if status := run(ctx, []string{"generate"}, dir, &stdout, &stderr); status != 1 || !strings.Contains(stderr.String(), "interrupted") {
		t.Errorf("status %d, standard error %q", status, stderr.String())
	}
	betweenFiles = nil
	partial := generated(t, dir)
	if len(partial) != 1 {
		t.Fatalf("%d files written before the interruption, want 1", len(partial))
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && isTemp(d.Name()) {
			t.Errorf("temporary file left: %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	// A full run leaves the file written before the interruption as it is:
	// it was whole.
	if status, out := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, out)
	}
	full := generated(t, dir)
	for name, before := range partial {
		if after := full[name]; !bytes.Equal(after.content, before.content) || !after.modTime.Equal(before.modTime) {
			t.Errorf("%s was not whole: the full run rewrote it", name)
		}
	}
}

// A write that fails before the rename leaves the old file whole and no
// temporary file behind; the run exits 1 and names the file's directory. The
// directory is made read-only for the test, so creating the temporary file
// there fails.
func TestWriteFailureKeepsOldFile(t *testing.T) {
	dir := copyOf(t, "testdata/routetree")
	if status, stderr := runIn(t, dir, "generate"); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
	posts := filepath.Join(dir, "posts")
	old, oldTime := fileState(t, filepath.Join(posts, "post_templ.go"))
	writeFiles(t, dir, map[string]string{"posts/post.templ": "package posts\n\n//templstack:page\ntempl Post(id int) {\n\t<p>post number { id }</p>\n}\n"})
	if err := os.Chmod(posts, 0o555); err != nil {
		t.Fatal(err)
	}
	// Restored first, before the scratch directory is removed.
	t.Cleanup(func() { os.Chmod(posts, 0o755) })
	if f, err := os.Create(filepath.Join(posts, "probe")); err == nil {
		f.Close()
		os.Remove(filepath.Join(posts, "probe"))
		t.Skip("the directory stays writable (running as a user who ignores permissions)")
	}
	status, stderr := runIn(t, dir, "generate")
	if status != 1 || !strings.Contains(stderr, "posts") || !strings.Contains(stderr, "permission denied") {
		t.Errorf("status %d, standard error %q; want 1 naming the directory and the cause", status, stderr)
	}
	if again, againTime := fileState(t, filepath.Join(posts, "post_templ.go")); !bytes.Equal(again, old) || !againTime.Equal(oldTime) {
		t.Error("the old generated file changed")
	}
	entries, err := os.ReadDir(posts)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if isTemp(entry.Name()) {
			t.Errorf("temporary file left: %s", entry.Name())
		}
	}
}
