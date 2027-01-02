package templgen

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// tempModule writes files into a new module example.com/fifo under
// testdata, which the framework's module replaces, removed at the end of
// the test, and makes it the working directory, from which the go command
// resolves it. It returns its absolute path.
func tempModule(t *testing.T, files map[string]string) string {
	t.Helper()
	sum, err := os.ReadFile("testdata/gapsfourmod/app/go.sum")
	if err != nil {
		t.Fatal(err)
	}
	repo, _ := filepath.Abs("../..")
	dir, err := os.MkdirTemp("testdata", "tmptempmod")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	dir, _ = filepath.Abs(dir)
	files["go.mod"] = "module example.com/fifo\n\ngo 1.27\n\nrequire (\n\tgithub.com/a-h/templ v0.3.1118\n\tgithub.com/yspoof/templstack v0.0.0\n)\n\n" +
		"replace github.com/yspoof/templstack => " + repo + "\n"
	files["go.sum"] = string(sum)
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	return dir
}

// A named pipe called like a source file, at the root of an application's
// module, in a package the generator loads, and called like a template,
// is never read: generating a package whose block calls a component of
// another package of the module (which walks the module for route trees
// that attach packages) ends.
func TestNamedPipesNotRead(t *testing.T) {
	dir := tempModule(t, map[string]string{
		"kit/kit.templ": "package kit\n\ntempl Badge(s string) {\n\t<b>{ s }</b>\n}\n",
		"page/page.templ": "package page\n\nimport (\n\t\"example.com/fifo/kit\"\n\n\t. \"github.com/yspoof/templstack/rx\"\n)\n\n" +
			"templ Shown() {\n\t{{ shown := State(ctx, true) }}\n\tif shown.Get() {\n\t\t@kit.Badge(\"new\")\n\t}\n}\n",
	})
	var pipes []string
	for _, name := range []string{"pipe.go", "pipe.templ", "kit/pipe.go", "page/pipe.go"} {
		path := filepath.Join(dir, name)
		if err := syscall.Mkfifo(path, 0o666); err != nil {
			t.Fatal(err)
		}
		pipes = append(pipes, path)
	}
	done := make(chan error, 1)
	go func() {
		g := NewRun()
		for _, pkg := range []string{"kit", "page"} {
			files, _, err := g.Package(filepath.Join(dir, pkg))
			if err == nil {
				err = g.Provide(filepath.Join(dir, pkg), files)
			}
			if err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	wait := 30 * time.Second
	if deadline, ok := t.Deadline(); ok {
		wait = min(wait, time.Until(deadline)/2)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(wait):
		t.Error("the generator reads a named pipe")
		// Open each pipe for writing and close it: a read waiting on one
		// ends, and the run with it.
		for range 10 {
			for _, p := range pipes {
				if f, err := os.OpenFile(p, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
					f.Close()
				}
			}
			select {
			case <-done:
				return
			case <-time.After(100 * time.Millisecond):
			}
		}
	}
}
