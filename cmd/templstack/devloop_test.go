package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestDevLoop runs templstack dev on a two-file application and checks what
// docs/dev.md promises: the first build runs the program with TEMPLSTACK_DEV=1,
// a template change regenerates and restarts it, a failed build or
// generation keeps the running program and prints the documented line,
// the fix restarts it, and cancelling the context stops the program.
func TestDevLoop(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{"main.go": tinyMain, "page.templ": tinyTemplate("v1")})

	ctx, cancel := context.WithCancel(context.Background())
	var stdout, stderr syncBuffer
	done := make(chan int, 1)
	go func() { done <- run(ctx, []string{"dev"}, dir, &stdout, &stderr) }()
	var pids []int // every process the loop started, for the cleanup
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(30 * time.Second):
		}
		for _, pid := range pids {
			if alive(pid) {
				syscall.Kill(pid, syscall.SIGKILL) // a recorded pid, never a name
			}
		}
	})
	const wait = 90 * time.Second // a build under the test cap is slow
	step := func(what string, check func() bool) {
		t.Helper()
		if !within(wait, check) {
			t.Fatalf("%s: not within %v\nstdout:\n%s\nstderr:\n%s", what, wait, stdout.String(), stderr.String())
		}
	}
	current := func(page string) func() bool {
		return func() bool {
			pid, _, got, _ := started(stdout.String())
			if got == page && pid != 0 && !slices.Contains(pids, pid) {
				pids = append(pids, pid)
			}
			return got == page
		}
	}

	// The first build runs the program with TEMPLSTACK_DEV=1.
	step("the first build starts the program", current("<p>v1</p>"))
	first, dev, _, _ := started(stdout.String())
	if dev != "1" {
		t.Errorf("TEMPLSTACK_DEV = %q in the program, want 1", dev)
	}
	if _, err := os.Stat(filepath.Join(dir, "page_templ.go")); err != nil {
		t.Errorf("the first build did not generate: %v", err)
	}

	// A template change regenerates and restarts: a new process, the new
	// page, and the old one stopped.
	writeFiles(t, dir, map[string]string{"page.templ": tinyTemplate("v2")})
	step("a template change restarts the program", current("<p>v2</p>"))
	second, _, _, _ := started(stdout.String())
	if second == first {
		t.Error("the program was not restarted: same process id")
	}
	step("the old program is stopped", func() bool { return !alive(first) })

	// A failed build keeps the running program, and prints the documented
	// lines. go:embed of a missing file fails the build, not the check.
	writeFiles(t, dir, map[string]string{"main.go": strings.Replace(strings.Replace(tinyMain, "import (", "import (\n\t_ \"embed\"", 1), "func main() {", "//go:embed missing.txt\nvar missing string\n\nfunc main() {", 1)})
	step("the build error is reported", func() bool {
		return strings.Contains(stderr.String(), "templstack dev: build failed:") && strings.Contains(stderr.String(), "templstack dev: keeping the running application")
	})
	if pid, _, page, n := started(stdout.String()); pid != second || page != "<p>v2</p>" || n != 2 || !alive(second) {
		t.Errorf("after a failed build: pid %d (want %d), page %q, %d starts (want 2), alive %v", pid, second, page, n, alive(second))
	}

	// A failed generation does the same, with its own line.
	writeFiles(t, dir, map[string]string{"main.go": tinyMain, "page.templ": tinyTemplate("{ missing }")})
	step("the generation error is reported", func() bool {
		return strings.Contains(stderr.String(), "templstack dev: generate failed:") && strings.Contains(stderr.String(), "page.templ:4:7: undefined: missing")
	})
	if pid, _, _, n := started(stdout.String()); pid != second || n != 2 || !alive(second) {
		t.Errorf("after a failed generation: pid %d (want %d), %d starts, alive %v", pid, second, n, alive(second))
	}

	// The fix restarts the program once more.
	writeFiles(t, dir, map[string]string{"page.templ": tinyTemplate("v3")})
	step("the fix restarts the program", current("<p>v3</p>"))
	third, _, _, _ := started(stdout.String())
	if third == second {
		t.Error("the fix did not restart the program")
	}
	step("the previous program is stopped", func() bool { return !alive(second) })

	// Cancelling the context stops the program and the loop, with status 0.
	cancel()
	select {
	case status := <-done:
		if status != 0 {
			t.Errorf("status %d after the cancellation, want 0", status)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the loop did not stop after the cancellation")
	}
	step("the program is stopped with the loop", func() bool { return !alive(third) })
}

// With a package argument the named package is built and run, the
// arguments after -- reach it as given, the program is built to
// .templstack/dev/app below the directory, and the command writes no .gitignore.
func TestDevPackageArgument(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{
		"cmd/site/main.go":    listenMain,
		"cmd/site/page.templ": tinyTemplate("site"),
		"cmd/other/main.go":   "package main\n\nfunc main() { panic(\"the wrong package was built\") }\n",
	})
	d := startDev(t, dir, "./cmd/site", "--", "-addr", "x y", "--flag=a,b", "")
	s := d.page("<p>site</p>")
	if s.dev != "1" {
		t.Errorf("TEMPLSTACK_DEV = %q, want 1", s.dev)
	}
	// The arguments arrive as given, one each: a space, a comma and an empty
	// argument included; the report quotes each.
	if want := `"-addr","x y","--flag=a,b",""`; s.args != want {
		t.Errorf("arguments %s, want %s", s.args, want)
	}
	app := filepath.Join(dir, ".templstack", "dev", "app")
	if info, err := os.Stat(app); err != nil || info.Mode().Perm()&0o111 == 0 {
		t.Errorf("the built program at %s: %v", app, err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); !os.IsNotExist(err) {
		t.Errorf("the command made or changed .gitignore (%v)", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "cmd", "site", ".gitignore")); !os.IsNotExist(err) {
		t.Errorf("the command made a .gitignore beside the package (%v)", err)
	}
}

// A template outside the built package, but below the working
// directory, is regenerated when it changes, and the program is rebuilt and
// restarted.
func TestDevTemplateOutsideBuiltPackage(t *testing.T) {
	dir := scratch(t)
	module := importPathOf(t, dir)
	writeFiles(t, dir, map[string]string{
		"cmd/site/main.go":  strings.Replace(listenMain, "Hello().Render", "lib.Hello().Render", 1),
		"lib/lib.templ":     "package lib\n\n// Hello is outside the built package.\ntempl Hello() {\n\t<p>one</p>\n}\n",
		"other/other.templ": "package other\n\ntempl Other() {\n\t<p>unrelated</p>\n}\n",
	})
	writeFiles(t, dir, map[string]string{"cmd/site/main.go": strings.Replace(
		strings.Replace(listenMain, "Hello().Render", "lib.Hello().Render", 1), "import (", "import (\n\t\""+module+"/lib\"", 1)})
	d := startDev(t, dir, "./cmd/site")
	first := d.page("<p>one</p>")
	if _, err := os.Stat(filepath.Join(dir, "other", "other_templ.go")); err != nil {
		t.Errorf("a template elsewhere below the directory was not generated: %v", err)
	}
	writeFiles(t, dir, map[string]string{"lib/lib.templ": "package lib\n\ntempl Hello() {\n\t<p>two</p>\n}\n"})
	second := d.page("<p>two</p>")
	if second.pid == first.pid || second.count != 2 {
		t.Errorf("pid %d then %d, %d starts: want a restart", first.pid, second.pid, second.count)
	}
	waitGone(t, d, first.pid)
	// A change to a template that the program does not use also rebuilds
	// and restarts it: the loop does not know what is used.
	writeFiles(t, dir, map[string]string{"other/other.templ": "package other\n\ntempl Other() {\n\t<p>changed</p>\n}\n"})
	d.waitFor("a change below the directory restarts the program", func() bool {
		s := lastStart(d.stdout.String())
		if s.pid != 0 && !slices.Contains(d.pids, s.pid) {
			d.pids = append(d.pids, s.pid)
		}
		return s.count == 3
	})
}

// A syntax error in a template during the loop, an unclosed element
// and not a type error, is printed with file, line and column; the running
// program keeps its process id and still answers HTTP. A build error does
// the same, and the fix restarts the program.
func TestDevErrorsKeepServing(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{"main.go": listenMain, "page.templ": tinyTemplate("v1")})
	d := startDev(t, dir)
	first := d.page("<p>v1</p>")
	answers := func(what string) {
		t.Helper()
		if body, err := get(first.addr); err != nil || body != "<p>v1</p>" {
			t.Errorf("%s: the running program answers %q, %v", what, body, err)
		}
		if !alive(first.pid) {
			t.Errorf("%s: the running program is gone", what)
		}
		if s := lastStart(d.stdout.String()); s.pid != first.pid || s.count != 1 {
			t.Errorf("%s: pid %d after %d starts, want %d after 1", what, s.pid, s.count, first.pid)
		}
	}
	answers("before any error")

	// An unclosed element: a syntax error of the template language.
	writeFiles(t, dir, map[string]string{"page.templ": "package main\n\ntempl Hello() {\n\t<p>\n}\n"})
	d.waitFor("the syntax error is printed", func() bool {
		return strings.Contains(d.stderr.String(), "page.templ:5:1: <p>: close tag not found")
	})
	d.waitFor("the loop keeps the program", func() bool {
		return strings.Contains(d.stderr.String(), "templstack dev: generate failed:") && strings.Contains(d.stderr.String(), "templstack dev: keeping the running application")
	})
	answers("after a template syntax error")

	// A build error: the template is fine again, and the Go file passes the
	// type check of generate but not the build (go:embed of a missing file).
	embedMissing := strings.Replace(strings.Replace(listenMain, "import (", "import (\n\t_ \"embed\"", 1), "func main() {", "//go:embed missing.txt\nvar missing string\n\nfunc main() {", 1)
	writeFiles(t, dir, map[string]string{"page.templ": tinyTemplate("v1"), "main.go": embedMissing})
	d.waitFor("the build error is printed", func() bool { return strings.Contains(d.stderr.String(), "templstack dev: build failed:") })
	answers("after a build error")

	// The fix restarts it, and the old program is gone.
	writeFiles(t, dir, map[string]string{"main.go": listenMain, "page.templ": tinyTemplate("v2")})
	second := d.page("<p>v2</p>")
	if second.pid == first.pid {
		t.Error("the fix did not restart the program")
	}
	waitGone(t, d, first.pid)
	if body, err := get(second.addr); err != nil || body != "<p>v2</p>" {
		t.Errorf("the restarted program answers %q, %v", body, err)
	}
}

// An interrupt delivered as a signal. The command is built, started
// as a child in a process group of its own, and sent SIGINT by its recorded
// pid, as Ctrl-C would reach it: it exits 0 and the program it started is
// gone.
func TestDevInterruptSignal(t *testing.T) {
	dir := scratch(t)
	writeFiles(t, dir, map[string]string{"main.go": listenMain, "page.templ": tinyTemplate("v1")})
	bin := filepath.Join(dir, "templstack-test-binary")
	build := exec.Command("go", "build", "-o", bin, "github.com/yspoof/templstack/cmd/templstack")
	var buildOut syncBuffer
	build.Stdout, build.Stderr = &buildOut, &buildOut
	began := time.Now()
	if err := runCapped(build, 5*time.Minute); err != nil {
		t.Fatalf("building the command: %v\n%s", err, buildOut.String())
	}
	t.Logf("built the command in %v", time.Since(began))

	cmd := exec.Command(bin, "dev")
	cmd.Dir = dir
	var stdout, stderr syncBuffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // its own group: the test's signals do not reach it
	// The program the command starts inherits the output pipes; Wait must
	// not wait for them to close when the command is gone.
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	var child int
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	t.Cleanup(func() {
		if child != 0 && alive(child) {
			syscall.Kill(child, syscall.SIGKILL) // recorded pids only
		}
		select {
		case <-exited:
		default:
			syscall.Kill(pid, syscall.SIGKILL)
			select {
			case <-exited:
			case <-time.After(10 * time.Second):
			}
		}
	})

	if !within(60*time.Second, func() bool {
		s := lastStart(stdout.String())
		child = s.pid
		return s.page == "<p>v1</p>"
	}) {
		t.Fatalf("the program did not start\nstdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
	if err := syscall.Kill(pid, syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-exited:
		if err != nil {
			t.Errorf("the command exited with %v after SIGINT, want status 0\nstderr:\n%s", err, stderr.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("the command did not exit after SIGINT\nstderr:\n%s", stderr.String())
	}
	if !within(10*time.Second, func() bool { return !alive(child) }) {
		t.Errorf("the program (pid %d) is still running after the command exited", child)
	}
}
