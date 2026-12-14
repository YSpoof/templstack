// Package dev is the development loop: it builds and runs an application,
// and rebuilds and restarts it when its source changes.
//
// It watches files with templ's exported recursive watcher. The framework's
// own generate step is injected, so every change goes through it, and
// templ's text fast path (TEMPL_DEV_MODE) is never enabled. The browser is
// not reloaded from here: the application runs with TEMPLSTACK_DEV=1, and the
// framework's browser runtime reloads the page when it sees the
// application restart with a new build.
package dev

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Options configures Run. Zero fields take the defaults named below.
type Options struct {
	// Dir is the directory that is watched and where the build runs.
	// Default: the current directory.
	Dir string
	// Package is the main package to build, as go build takes it.
	// Default: ".".
	Package string
	// Args are passed to the application.
	Args []string
	// Generate runs the framework's generate step before every build. Nil
	// skips it.
	Generate func(ctx context.Context) error
	// Generated lists file name suffixes of generated files, Go or not
	// (styles_templstack.css), whose changes cause no rebuild, besides
	// _templ.go, which always counts as generated.
	Generated []string
	// Stdout and Stderr receive the application's output and the loop's
	// messages. Default: the process's own.
	Stdout, Stderr io.Writer
}

// quiet is how long the loop waits after the last change before it
// rebuilds, so a save of several files is one rebuild.
const quiet = 100 * time.Millisecond

// Run generates, builds and starts the application, and does so again
// after every change below Dir, until ctx is cancelled. A failed generate
// or build is printed and keeps the running application; an application
// that exits by itself is reported, and the next change starts it again.
// After the cancellation Run stops the application and the watcher and
// returns nil. It returns an error only when it cannot start watching, or
// when .templstack or .templstack/dev below Dir exists and is not a real
// directory; it creates them when they are missing.
//
// The application and the builds run in process groups of their own, so
// the caller must cancel ctx on SIGINT, SIGTERM and SIGHUP, for example
// with signal.NotifyContext: a loop that dies without cleaning up leaves
// the application running, except on Linux, where the kernel kills the
// application itself (not what it started) and the running build.
func Run(ctx context.Context, opts Options) error {
	opts, err := defaults(opts)
	if err != nil {
		return err
	}
	paths, stopWatch, err := watch(ctx, opts.Dir, opts.Stderr)
	if err != nil {
		return fmt.Errorf("dev: watching %s: %w", opts.Dir, err)
	}
	defer stopWatch()
	if err := buildDir(opts.Dir); err != nil {
		return err
	}

	fx := &realEffects{opts: opts, bin: filepath.Join(opts.Dir, ".templstack", "dev", "app"+exeSuffix)}
	l := &loop{fx: fx, events: paths, after: time.After, quiet: quiet,
		dir: opts.Dir, ignore: ignoreFunc(opts.Generated), log: opts.Stderr}
	l.run(ctx)
	return nil
}

func defaults(opts Options) (Options, error) {
	if opts.Dir == "" {
		opts.Dir = "."
	}
	dir, err := filepath.Abs(opts.Dir)
	if err != nil {
		return opts, err
	}
	opts.Dir = dir
	if opts.Package == "" {
		opts.Package = "."
	}
	if strings.HasPrefix(opts.Package, "-") {
		return opts, fmt.Errorf("dev: package %q starts with -; go build would read it as a flag", opts.Package)
	}
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	return opts, nil
}

// buildDir creates .templstack/dev below dir, where the application is
// built and run from, and refuses when a part of it exists and is not a
// real directory: through a link, the build would write and the loop run
// files somewhere else.
func buildDir(dir string) error {
	for _, name := range []string{".templstack", filepath.Join(".templstack", "dev")} {
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			err = os.Mkdir(path, 0o777)
		} else if err == nil && !info.IsDir() {
			err = fmt.Errorf("%s is not a directory (a link or a file); remove it, the development loop builds into it", path)
		}
		if err != nil {
			return fmt.Errorf("dev: %w", err)
		}
	}
	return nil
}

// realEffects are the effects of Run.
type realEffects struct {
	opts Options
	bin  string
	app  *process
}

func (r *realEffects) generate(ctx context.Context) error {
	if r.opts.Generate == nil {
		return nil
	}
	return r.opts.Generate(ctx)
}

// build builds into bin.new: the running program stays in place until the
// swap, and a program being executed is never overwritten. The go command
// runs in its own process group, which a cancellation kills with all the
// compilers it started.
func (r *realEffects) build(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "go", "build", "-o", r.bin+".new", r.opts.Package)
	cmd.Dir = r.opts.Dir
	setGroup(cmd)
	cmd.Cancel = func() error { return kill(cmd) }
	cmd.WaitDelay = pipeDelay
	var out []byte
	var err error
	runLocked(func() { out, err = cmd.CombinedOutput() }) // start and wait on one thread, see lockThread
	if err != nil {
		return fmt.Errorf("go build: %w\n%s", err, out)
	}
	return nil
}

// start moves the new build in place and starts it.
func (r *realEffects) start(context.Context) (<-chan error, error) {
	if err := os.Rename(r.bin+".new", r.bin); err != nil {
		return nil, err
	}
	app, err := startProcess(r.bin, r.opts.Args, r.opts.Dir, r.opts.Stdout, r.opts.Stderr)
	if err != nil {
		return nil, err
	}
	r.app = app
	return app.exited, nil
}

func (r *realEffects) stop() error {
	if r.app == nil {
		return nil
	}
	err := r.app.stop(stopGrace)
	r.app = nil
	return err
}
