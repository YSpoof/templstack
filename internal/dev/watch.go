package dev

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/a-h/templ/cmd/templ/generatecmd/watcher"
	"github.com/fsnotify/fsnotify"
)

// watchPattern selects the files templ's watcher reports. The loop filters
// further (generated files, skipped directories).
var watchPattern = regexp.MustCompile(`(\.templ|\.go|\.css|\.mjs|\.js|[/\\]go\.mod)$`)

// watch reports changes below dir as paths. stop closes templ's watcher and
// waits until none of its goroutines is left.
func watch(ctx context.Context, dir string, errOut io.Writer) (paths <-chan string, stop func(), err error) {
	if info, err := os.Stat(dir); err != nil {
		return nil, nil, err
	} else if !info.IsDir() {
		return nil, nil, errors.New("not a directory")
	}
	// templ's watcher silently skips a directory with such a name, also as
	// the root, and would then watch nothing.
	if name := filepath.Base(dir); name == "vendor" || name == "node_modules" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return nil, nil, fmt.Errorf("a directory named %s is not watched; run in a directory with another name", name)
	}
	ctx, cancel := context.WithCancel(ctx)
	raw := make(chan fsnotify.Event)
	errs := make(chan error)
	w, err := watcher.Recursive(ctx, watchPattern, nil, nil, raw, errs)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	out := make(chan string)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case e := <-raw:
				select {
				case out <- e.Name:
				case <-ctx.Done():
					return
				}
			case err := <-errs:
				fmt.Fprintf(errOut, "templstack dev: watching files: %v\n", err)
			}
		}
	}()
	stop = func() {
		cancel()
		<-done
		// templ's watcher sends from timer goroutines and its loop, both
		// blocking; keep receiving until it is closed, and a little longer
		// for a timer that fired just before the cancellation.
		closed := make(chan struct{})
		go func() {
			_ = w.Close()
			close(closed)
		}()
		var grace <-chan time.Time
		for {
			select {
			case <-raw:
			case <-errs:
			case <-closed:
				closed, grace = nil, time.After(200*time.Millisecond)
			case <-grace:
				return
			}
		}
	}
	if err := w.Add(dir); err != nil {
		stop()
		return nil, nil, err
	}
	return out, stop, nil
}
