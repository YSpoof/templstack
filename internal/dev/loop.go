package dev

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// effects are what the loop does to the world. The loop decides when; the
// effects do it. Tests replace them with fakes.
type effects interface {
	generate(ctx context.Context) error
	build(ctx context.Context) error
	// start starts the built application. The returned channel receives the
	// result of the process once it exits by itself; after stop it may
	// receive or not, and the loop no longer reads it.
	start(ctx context.Context) (exited <-chan error, err error)
	// stop stops the running application and waits until it has exited.
	stop() error
}

// loop is the decision logic of the development loop: rebuild after a
// quiet period without changes, and swap the application only after a
// successful generate and build. The browser reloads by itself when the
// application restarts, so a failed step, which keeps the old application,
// reloads nothing.
type loop struct {
	fx effects
	// events are the paths of changed files, absolute or relative to dir.
	events <-chan string
	// after is the clock: a channel that receives once d has passed.
	after  func(d time.Duration) <-chan time.Time
	quiet  time.Duration
	dir    string
	ignore func(rel string) bool
	log    io.Writer
}

// run builds and starts the application, then rebuilds it after changes
// until ctx is cancelled, and stops the application before it returns.
func (l *loop) run(ctx context.Context) {
	var exited <-chan error // nil while no application runs
	var timer <-chan time.Time

	if l.rebuild(ctx) {
		exited = l.start(ctx)
	} else {
		l.afterFailure(ctx, false)
	}
	for {
		select {
		case <-ctx.Done():
			if exited != nil {
				l.report("stopping the application", l.fx.stop())
			}
			return
		case path := <-l.events:
			if !l.ignored(path) {
				timer = l.after(l.quiet)
			}
		case <-timer:
			timer = nil
			if !l.rebuild(ctx) {
				l.afterFailure(ctx, exited != nil)
				continue
			}
			if exited != nil {
				l.report("stopping the application", l.fx.stop())
			}
			exited = l.start(ctx)
		case err := <-exited:
			exited = nil
			if err == nil {
				err = errors.New("exit status 0")
			}
			fmt.Fprintf(l.log, "templstack dev: the application exited (%v); waiting for a change\n", err)
		}
	}
}

// afterFailure says what a failed rebuild left: the old application still
// running, or nothing, as when the first build failed or the application
// exited. A cancelled step says nothing.
func (l *loop) afterFailure(ctx context.Context, running bool) {
	switch {
	case ctx.Err() != nil:
	case running:
		fmt.Fprintln(l.log, "templstack dev: keeping the running application")
	default:
		fmt.Fprintln(l.log, "templstack dev: no application is running; waiting for a change")
	}
}

// rebuild generates and builds, and reports whether both succeeded. A step
// that failed because ctx was cancelled is not reported: it was stopped,
// it did not fail.
func (l *loop) rebuild(ctx context.Context) bool {
	what, err := "generate failed", l.fx.generate(ctx)
	if err == nil {
		what, err = "build failed", l.fx.build(ctx)
	}
	if err != nil && ctx.Err() == nil {
		l.report(what, err)
	}
	return err == nil
}

// start starts the application and returns its exit channel, or nil when
// it could not start.
func (l *loop) start(ctx context.Context) <-chan error {
	exited, err := l.fx.start(ctx)
	if err != nil {
		l.report("starting the application failed", err)
		return nil
	}
	return exited
}

func (l *loop) report(what string, err error) {
	if err != nil {
		fmt.Fprintf(l.log, "templstack dev: %s:\n%v\n", what, err)
	}
}

// ignored reports whether a change to path needs no rebuild.
func (l *loop) ignored(path string) bool {
	if filepath.IsAbs(path) {
		rel, err := filepath.Rel(l.dir, path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
		path = rel
	}
	return l.ignore(filepath.ToSlash(path))
}

// ignoreFunc returns the filter for changed files, by their slash-separated
// path relative to the watched directory: only .templ files, Go files that
// are not tests, stylesheets (.css) and their plugins (.mjs), scripts (.js:
// a service worker the application embeds), and go.mod count, outside
// skipped directories, unless they are generated: templ's _templ.go or a
// name ending in one of generated.
func ignoreFunc(generated []string) func(rel string) bool {
	return func(rel string) bool {
		elems := strings.Split(rel, "/")
		name := elems[len(elems)-1]
		switch {
		case slices.ContainsFunc(elems[:len(elems)-1], skipDir):
			return true
		case strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || strings.HasPrefix(name, "#"):
			return true // editor lock and backup files, and files the go command ignores
		case slices.ContainsFunc(generated, func(suffix string) bool { return strings.HasSuffix(name, suffix) }):
			return true
		case name == "go.mod" || strings.HasSuffix(name, ".templ") || strings.HasSuffix(name, ".css") || strings.HasSuffix(name, ".mjs") || strings.HasSuffix(name, ".js"):
			return false
		}
		return !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_templ.go")
	}
}

// skipDir reports the directories whose changes never count: those the go
// command and templ skip, and the loop's own .templstack.
func skipDir(name string) bool {
	return name == "testdata" || name == "node_modules" || name == "vendor" ||
		strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}
