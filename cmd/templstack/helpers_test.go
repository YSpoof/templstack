package main

import (
	"bytes"
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/templgen"
)

// syncBuffer is a buffer the loop writes to while the test reads it.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// importPathOf returns the import path of dir inside this module.
func importPathOf(t *testing.T, dir string) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	return "github.com/yspoof/templstack/" + filepath.ToSlash(rel)
}

// writeFiles writes files, by path below dir, creating directories.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// scratch returns a fresh empty directory under tmpRoot.
func scratch(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join(tmpRoot, t.Name()))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		os.RemoveAll(dir)
		os.Remove(tmpRoot) // only when no other test left anything
	})
	return dir
}

func modeOf(t *testing.T, path string) fs.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

// tmpRoot holds the copies the tests work on. It lies inside the module, so
// generated code finds go.mod and imports package rx; testdata/.gitignore
// keeps it out of version control.
const tmpRoot = "testdata/tmp"

// copyTree copies testdata/tree to a fresh directory under tmpRoot and
// returns its absolute path.
func copyTree(t *testing.T) string {
	t.Helper()
	return copyOf(t, "testdata/tree")
}

// copyOf copies the directory src to a fresh directory under tmpRoot and
// returns its absolute path.
func copyOf(t *testing.T, src string) string {
	t.Helper()
	dir := scratch(t)
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o777)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o666)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// runIn runs the command in dir and returns its exit status and standard
// error.
func runIn(t *testing.T, dir string, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	status := run(context.Background(), args, dir, &stdout, &stderr)
	return status, stderr.String()
}

// runOut is runIn that returns the standard output too.
func runOut(t *testing.T, dir string, args ...string) (status int, stdout, stderr string) {
	t.Helper()
	var out, errs bytes.Buffer
	status = run(context.Background(), args, dir, &out, &errs)
	return status, out.String(), errs.String()
}

// generateOK runs templstack generate args... in dir, which must succeed.
func generateOK(t *testing.T, dir string, args ...string) {
	t.Helper()
	if status, stderr := runIn(t, dir, append([]string{"generate"}, args...)...); status != 0 {
		t.Fatalf("status %d, standard error:\n%s", status, stderr)
	}
}

// fileStamp is a file's content and modification time.
type fileStamp struct {
	content []byte
	modTime time.Time
}

// snapshot holds files by their path below a directory.
type snapshot map[string]fileStamp

// generated returns every generated file under dir.
func generated(t *testing.T, dir string) snapshot {
	t.Helper()
	files := allFiles(t, dir)
	maps.DeleteFunc(files, func(name string, _ fileStamp) bool {
		return !strings.HasSuffix(name, "_templ.go") && filepath.Base(name) != templgen.FormsFile
	})
	return files
}

// allFiles returns every file under dir with its content and time; a
// symbolic link is no file.
func allFiles(t *testing.T, dir string) snapshot {
	t.Helper()
	files := snapshot{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		content, modTime := fileState(t, path)
		rel, _ := filepath.Rel(dir, path)
		files[rel] = fileStamp{content, modTime}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// noTemporaryFiles fails the test for each temporary file left under dir.
func noTemporaryFiles(t *testing.T, dir string) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && isTemp(d.Name()) {
			t.Errorf("temporary file left: %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func sameFiles(t *testing.T, got, want snapshot) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%d generated files, want %d", len(got), len(want))
	}
	for name, w := range want {
		g, ok := got[name]
		if !ok || !bytes.Equal(g.content, w.content) || !g.modTime.Equal(w.modTime) {
			t.Errorf("%s changed", name)
		}
	}
}

// fileState reads a file's content and modification time.
func fileState(t *testing.T, path string) ([]byte, time.Time) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return content, info.ModTime()
}
