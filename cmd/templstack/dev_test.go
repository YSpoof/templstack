package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDevUsage(t *testing.T) {
	for _, args := range [][]string{{"dev", "a", "b"}, {"dev", "-addr", "x"}, {"dev", ""}, {"dev", "a", "b", "--", "c"}} {
		status, stderr := runIn(t, ".", args...)
		if status != 2 || !strings.Contains(stderr, "templstack dev [package] [-- args...]") {
			t.Errorf("%q: status %d, standard error %q", args, status, stderr)
		}
	}
}

// TestDevGenerateErrorKeepsLooping runs the real loop in a scratch tree
// whose template does not compile: the problem is printed, the loop goes
// on waiting for a change, and it ends when its context does.
func TestDevGenerateErrorKeepsLooping(t *testing.T) {
	dir := copyOf(t, "testdata/routetree")
	broken := []byte("package posts\n\ntempl Post(id int) {\n\t<p>{ missing }</p>\n}\n")
	if err := os.WriteFile(filepath.Join(dir, "posts/post.templ"), broken, 0o666); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var stdout, stderr syncBuffer
	done := make(chan int, 1)
	go func() { done <- run(ctx, []string{"dev", ".", "--", "-addr", "127.0.0.1:0"}, dir, &stdout, &stderr) }()

	deadline := time.Now().Add(60 * time.Second)
	for !strings.Contains(stderr.String(), "templstack dev: generate failed") && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	got := stderr.String()
	if !strings.Contains(got, "posts/post.templ:4:7: undefined: missing") || !strings.Contains(got, "templstack dev: generate failed") {
		t.Fatalf("standard error %q, want the template error and the failed generate", got)
	}
	select {
	case status := <-done:
		t.Fatalf("the loop stopped after a generation error, status %d", status)
	case <-time.After(300 * time.Millisecond):
	}
	cancel()
	select {
	case status := <-done:
		if status != 0 {
			t.Errorf("status %d after the cancellation, want 0", status)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the loop did not stop after the cancellation")
	}
}

// The command refuses a directory the watcher would skip and a path
// that is not a directory, with the exit code and the message as documented.
func TestDevRefusesDirectories(t *testing.T) {
	parent := scratch(t)
	file := filepath.Join(parent, "plain.txt")
	writeFiles(t, parent, map[string]string{"plain.txt": "x", "_hidden/main.go": "package main\n", ".dot/main.go": "package main\n", "vendor/main.go": "package main\n"})
	for _, c := range []struct{ dir, want string }{
		{filepath.Join(parent, "_hidden"), "a directory named _hidden is not watched; run in a directory with another name\n"},
		{filepath.Join(parent, ".dot"), "a directory named .dot is not watched; run in a directory with another name\n"},
		{filepath.Join(parent, "vendor"), "a directory named vendor is not watched; run in a directory with another name\n"},
		{file, "dev: watching " + file + ": not a directory\n"},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		var stdout, stderr syncBuffer
		status := run(ctx, []string{"dev"}, c.dir, &stdout, &stderr)
		cancel()
		want := strings.Replace(c.want, "a directory named", "dev: watching "+c.dir+": a directory named", 1)
		if status != 1 || stderr.String() != want {
			t.Errorf("%s: status %d, standard error %q; want 1 and %q", c.dir, status, stderr.String(), want)
		}
		if stdout.String() != "" {
			t.Errorf("%s: standard output %q", c.dir, stdout.String())
		}
	}
}
