package dev

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// guard bounds every wait of these tests; it is a failure deadline, not a
// clock the loop sees.
var guard = testscale.Limit(5 * time.Second)

// fakeEffects records each effect on calls. Tests queue errors for the
// next generate, build or start, a hold that blocks the next build until it
// is closed, and a crash for the next started process.
type fakeEffects struct {
	calls     chan string
	genErr    chan error
	buildErr  chan error
	startErr  chan error
	crash     chan error
	holds     chan chan struct{}
	processes chan chan error // the exit channel of each started process
	exit      chan error      // the current process's exit channel
}

func newFakeEffects() *fakeEffects {
	return &fakeEffects{calls: make(chan string, 100), genErr: make(chan error, 1), buildErr: make(chan error, 1),
		startErr: make(chan error, 1), crash: make(chan error, 1), holds: make(chan chan struct{}, 1), processes: make(chan chan error, 10)}
}

func next(errs chan error) error {
	select {
	case err := <-errs:
		return err
	default:
		return nil
	}
}

func (f *fakeEffects) generate(context.Context) error {
	f.calls <- "generate"
	return next(f.genErr)
}

func (f *fakeEffects) build(ctx context.Context) error {
	f.calls <- "build"
	select {
	case hold := <-f.holds:
		select {
		case <-hold:
		case <-ctx.Done():
			return ctx.Err()
		}
	default:
	}
	return next(f.buildErr)
}

func (f *fakeEffects) start(context.Context) (<-chan error, error) {
	f.calls <- "start"
	if err := next(f.startErr); err != nil {
		return nil, err
	}
	f.exit = make(chan error, 1)
	if err := next(f.crash); err != nil {
		f.exit <- err
	}
	f.processes <- f.exit
	return f.exit, nil
}

func (f *fakeEffects) stop() error {
	f.calls <- "stop"
	f.exit <- nil // a stopped process exits; the loop must not report it
	return nil
}

// fakeClock hands each timer the loop asks for to the test, which fires it.
type fakeClock struct{ timers chan chan time.Time }

func (c *fakeClock) after(time.Duration) <-chan time.Time {
	t := make(chan time.Time, 1)
	c.timers <- t
	return t
}

// syncBuffer is the loop's log, read by the test while the loop writes.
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

type harness struct {
	t      *testing.T
	fx     *fakeEffects
	clock  *fakeClock
	events chan string
	log    *syncBuffer
	cancel context.CancelFunc
	done   chan struct{}
}

// startLoop runs the loop on fakes and waits for the first start.
func startLoop(t *testing.T) *harness {
	t.Helper()
	h := launch(t, func(*fakeEffects) {})
	h.expect("generate", "build", "start")
	return h
}

// launch runs the loop on fakes that setup prepared, and returns at once.
func launch(t *testing.T, setup func(*fakeEffects)) *harness {
	t.Helper()
	h := &harness{t: t, fx: newFakeEffects(), clock: &fakeClock{timers: make(chan chan time.Time, 100)},
		events: make(chan string), log: &syncBuffer{}, done: make(chan struct{})}
	setup(h.fx)
	l := &loop{fx: h.fx, events: h.events, after: h.clock.after, quiet: quiet,
		dir: "/app", ignore: ignoreFunc(generatedNames), log: h.log}
	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	go func() {
		l.run(ctx)
		close(h.done)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-h.done:
		case <-time.After(guard):
			t.Error("the loop did not return after the cancellation")
		}
	})
	return h
}

// expect waits for the given effects, in order.
func (h *harness) expect(calls ...string) {
	h.t.Helper()
	for _, want := range calls {
		select {
		case got := <-h.fx.calls:
			if got != want {
				h.t.Fatalf("effect %q, want %q", got, want)
			}
		case <-time.After(guard):
			h.t.Fatalf("no effect, want %q", want)
		}
	}
}

// change sends events and returns the timer the last one started.
func (h *harness) change(paths ...string) chan time.Time {
	h.t.Helper()
	var timer chan time.Time
	for _, p := range paths {
		h.events <- p
		select {
		case timer = <-h.clock.timers:
		case <-time.After(guard):
			h.t.Fatalf("no timer after a change to %s", p)
		}
	}
	return timer
}

// quietEffects checks that no effect happened. The loop handles one event
// at a time, so after a round trip through the events channel it has
// finished whatever came before.
func (h *harness) quietEffects() {
	h.t.Helper()
	h.events <- "/app/ignored.txt"
	select {
	case got := <-h.fx.calls:
		h.t.Fatalf("unexpected effect %q", got)
	default:
	}
}

// waitLog waits until the loop logged text.
func (h *harness) waitLog(text string) {
	h.t.Helper()
	deadline := time.Now().Add(guard)
	for !strings.Contains(h.log.String(), text) {
		if time.Now().After(deadline) {
			h.t.Fatalf("log %q has no %q", h.log.String(), text)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestFirstStartAndRebuild(t *testing.T) {
	h := startLoop(t)
	h.quietEffects()
	h.change("/app/page.templ") <- time.Time{}
	h.expect("generate", "build", "stop", "start")
	h.quietEffects()
	if log := h.log.String(); strings.Contains(log, "exited") {
		t.Errorf("a deliberately stopped application was reported: %q", log)
	}
}

func TestSeveralChangesOneRebuild(t *testing.T) {
	h := startLoop(t)
	first := h.change("/app/a.go")
	last := h.change("/app/b.templ", "/app/go.mod", "sub/c.go")
	first <- time.Time{} // an earlier timer is superseded and ignored
	h.quietEffects()
	last <- time.Time{}
	h.expect("generate", "build", "stop", "start")
	h.quietEffects()
}

func TestFailedGenerateKeepsTheApplication(t *testing.T) {
	h := startLoop(t)
	h.fx.genErr <- errors.New("page.templ:3:5: element <p> is not closed")
	h.change("/app/page.templ") <- time.Time{}
	h.expect("generate")
	h.quietEffects()
	h.waitLog("keeping the running application")
	want := "templstack dev: generate failed:\npage.templ:3:5: element <p> is not closed\ntemplstack dev: keeping the running application\n"
	if log := h.log.String(); log != want {
		t.Errorf("log %q, want %q", log, want)
	}
	// The next change is tried again.
	h.change("/app/page.templ") <- time.Time{}
	h.expect("generate", "build", "stop", "start")
}

func TestApplicationExitIsReported(t *testing.T) {
	h := startLoop(t)
	(<-h.fx.processes) <- errors.New("exit status 1")
	h.waitLog("the application exited (exit status 1); waiting for a change")
	// No process runs, so nothing is stopped before the next start.
	h.change("/app/main.go") <- time.Time{}
	h.expect("generate", "build", "start")
}

func TestCancellationStopsTheApplication(t *testing.T) {
	h := startLoop(t)
	h.cancel()
	h.expect("stop")
	select {
	case <-h.done:
	case <-time.After(guard):
		t.Fatal("the loop did not return")
	}
}

func TestIgnoredChangesDoNothing(t *testing.T) {
	h := startLoop(t)
	for _, p := range []string{
		"/app/page_templ.go", "/app/routes_templstack.go", "/app/main_test.go", "/app/notes.md",
		"/app/testdata/x.go", "/app/node_modules/x.templ", "/app/vendor/x.go", "/app/.templstack/dev/x.go",
		"/app/_old/x.go", "/app/.git/x.go", "/elsewhere/x.go", "/app/sub/testdata/y.templ",
		"/app/styles_templstack.css", "/app/styles_templstack.go", "/app/forms_templstack.go", "/app/node_modules/x/index.js", "/app/node_modules/x.css",
	} {
		h.events <- p
	}
	h.quietEffects()
	if n := len(h.clock.timers); n != 0 {
		t.Errorf("%d timers started by ignored changes", n)
	}
}

func TestIgnoreFunc(t *testing.T) {
	ignore := ignoreFunc(generatedNames)
	var counted []string
	for _, rel := range []string{"a.go", "a.templ", "go.mod", "sub/b.go", "a_templ.go", "routes_templstack.go", "forms_templstack.go", "a_test.go", "go.sum", "testdata/a.go", ".x/a.go",
		".#a.templ", "#a.go#", "_a.go", ".a.go.swp", "sub/.#b.go",
		// Stylesheets and their plugins count; the built stylesheet and its
		// Go file do not, nor temporary files.
		"style.css", "sub/site.css", "styles/app.css", "styles/daisyui.mjs",
		"styles_templstack.css", "styles_templstack.go", "sub/styles_templstack.css", ".templstack-1.tmp", "styles/.app.css.swp", "testdata/a.css", "vendor/x.mjs",
		// Scripts count (a service worker the application embeds), not
		// below ignored directories.
		"serviceWorker.js", "testdata/x.js", "node_modules/x/index.js",
		// Files of other types: markup, text and images never cause a
		// rebuild.
		"index.html", "notes.txt", "logo.png", "README.md", "Makefile"} {
		if !ignore(rel) {
			counted = append(counted, rel)
		}
	}
	if want := []string{"a.go", "a.templ", "go.mod", "sub/b.go", "style.css", "sub/site.css", "styles/app.css", "styles/daisyui.mjs", "serviceWorker.js"}; !slices.Equal(counted, want) {
		t.Errorf("counted %v, want %v", counted, want)
	}
}

// generatedNames are the names cmd/templstack passes as Options.Generated.
var generatedNames = []string{"routes_templstack.go", "links_templstack.go", "forms_templstack.go", "styles_templstack.go", "styles_templstack.css"}

// The paths the watcher reports: stylesheets, plugins and scripts too.
func TestWatchPattern(t *testing.T) {
	for path, want := range map[string]bool{
		"/app/a.templ": true, "/app/a.go": true, "/app/go.mod": true, "/app/styles/app.css": true, "/app/styles/daisyui.mjs": true,
		"/app/serviceWorker.js": true, "/app/go.sum": false, "/app/app.json": false, "/app/notes.md": false, "/app/x.cssx": false,
	} {
		if got := watchPattern.MatchString(path); got != want {
			t.Errorf("%s: watched %v, want %v", path, got, want)
		}
	}
}

// A saved stylesheet rebuilds like a template; one the compiler refuses
// keeps the running application.
func TestStylesheetEdited(t *testing.T) {
	h := startLoop(t)
	h.change("/app/styles/app.css") <- time.Time{}
	h.expect("generate", "build", "stop", "start")
	h.change("/app/styles/daisyui.mjs") <- time.Time{}
	h.expect("generate", "build", "stop", "start")
	h.fx.genErr <- errors.New("styles/app.css: tailwindcss: Error: Can't resolve 'missing.css'")
	h.change("/app/styles/app.css") <- time.Time{}
	h.expect("generate")
	h.quietEffects()
	h.waitLog("keeping the running application")
	want := "templstack dev: generate failed:\nstyles/app.css: tailwindcss: Error: Can't resolve 'missing.css'\ntemplstack dev: keeping the running application\n"
	if log := h.log.String(); log != want {
		t.Errorf("log %q, want %q", log, want)
	}
}

// A saved service worker, which the application embeds, rebuilds like Go.
func TestScriptEdited(t *testing.T) {
	h := startLoop(t)
	h.change("/app/serviceWorker.js") <- time.Time{}
	h.expect("generate", "build", "stop", "start")
}

func TestChangeDuringBuildIsNotLost(t *testing.T) {
	h := startLoop(t)
	hold := make(chan struct{})
	h.fx.holds <- hold
	h.change("/app/a.go") <- time.Time{}
	h.expect("generate", "build") // blocked
	sent := make(chan struct{})
	go func() {
		h.events <- "/app/b.go" // waits until the loop is free again
		close(sent)
	}()
	close(hold)
	h.expect("stop", "start")
	var timer chan time.Time
	select {
	case timer = <-h.clock.timers:
	case <-time.After(guard):
		t.Fatal("the change during the build started no timer")
	}
	<-sent
	timer <- time.Time{}
	h.expect("generate", "build", "stop", "start")
	h.quietEffects()
	if n := len(h.clock.timers); n != 0 {
		t.Errorf("%d more timers, want none", n)
	}
}

func TestCancellationDuringBuild(t *testing.T) {
	h := startLoop(t)
	h.fx.holds <- make(chan struct{}) // never released
	h.change("/app/a.go") <- time.Time{}
	h.expect("generate", "build")
	h.cancel()
	h.expect("stop")
	select {
	case <-h.done:
	case <-time.After(guard):
		t.Fatal("the loop did not return")
	}
	if log := h.log.String(); log != "" {
		t.Errorf("a cancelled build was reported: %q", log)
	}
}

func TestStartError(t *testing.T) {
	h := startLoop(t)
	h.fx.startErr <- errors.New("permission denied")
	h.change("/app/a.go") <- time.Time{}
	h.expect("generate", "build", "stop", "start")
	h.waitLog("starting the application failed:\npermission denied")
	h.change("/app/a.go") <- time.Time{}
	h.expect("generate", "build", "start") // nothing runs, nothing to stop
}

func TestCrashRightAfterStart(t *testing.T) {
	h := startLoop(t)
	h.fx.crash <- errors.New("exit status 2")
	h.change("/app/a.go") <- time.Time{}
	h.expect("generate", "build", "stop", "start")
	h.waitLog("the application exited (exit status 2); waiting for a change")
	h.change("/app/a.go") <- time.Time{}
	h.expect("generate", "build", "start")
}

func TestRunWatchErrors(t *testing.T) {
	if err := Run(context.Background(), Options{Dir: "testdata/does-not-exist"}); err == nil {
		t.Error("Run on a missing directory returned nil")
	}
	scratch, err := filepath.Abs(filepath.Join("testdata", "tmp-skip-"+strconv.Itoa(os.Getpid())))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(scratch) })
	root := filepath.Join(scratch, "_root")
	if err := os.MkdirAll(root, 0o777); err != nil {
		t.Fatal(err)
	}
	err = Run(context.Background(), Options{Dir: root})
	if err == nil || !strings.Contains(err.Error(), "a directory named _root is not watched") {
		t.Errorf("Run on a directory templ skips: %v", err)
	}
}

// TestRunRejectsFlagAsPackage: a package starting with - would be read by
// go build as a flag. The context is cancelled, so a Run that does not
// reject it returns nil at once instead of looping.
func TestRunRejectsFlagAsPackage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Run(ctx, Options{Dir: scratch(t, "flagpackage"), Package: "-toolexec=true",
		Stdout: io.Discard, Stderr: io.Discard})
	if err == nil || !strings.Contains(err.Error(), `package "-toolexec=true" starts with -`) {
		t.Errorf("Run with a flag as package: %v", err)
	}
}

// TestFirstBuildFailsSaysNothingRuns: with no application running, the loop
// does not claim to keep one, and a later failure says the same.
func TestFirstBuildFailsSaysNothingRuns(t *testing.T) {
	h := launch(t, func(fx *fakeEffects) { fx.buildErr <- errors.New("main.go:4:2: undefined: x") })
	h.expect("generate", "build")
	const first = "templstack dev: build failed:\nmain.go:4:2: undefined: x\ntemplstack dev: no application is running; waiting for a change\n"
	h.waitLog("waiting for a change")
	if log := h.log.String(); log != first {
		t.Fatalf("log %q, want %q", log, first)
	}
	h.fx.buildErr <- errors.New("main.go:5:2: undefined: y")
	h.change("/app/main.go") <- time.Time{}
	h.expect("generate", "build")
	deadline := time.Now().Add(guard)
	for strings.Count(h.log.String(), "waiting for a change") < 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	want := first + "templstack dev: build failed:\nmain.go:5:2: undefined: y\ntemplstack dev: no application is running; waiting for a change\n"
	if log := h.log.String(); log != want || strings.Contains(log, "keeping") {
		t.Errorf("log %q, want %q", log, want)
	}
	// A change that builds starts the application, without stopping any.
	h.change("/app/main.go") <- time.Time{}
	h.expect("generate", "build", "start")
}

// TestLaterBuildFailsKeepsTheApplication: a build that fails while an
// application runs stops and starts nothing, and the output is pinned.
func TestLaterBuildFailsKeepsTheApplication(t *testing.T) {
	h := startLoop(t)
	h.fx.buildErr <- errors.New("main.go:4:2: undefined: x")
	h.change("/app/main.go") <- time.Time{}
	h.expect("generate", "build")
	h.quietEffects()
	h.waitLog("keeping the running application")
	want := "templstack dev: build failed:\nmain.go:4:2: undefined: x\ntemplstack dev: keeping the running application\n"
	if log := h.log.String(); log != want {
		t.Errorf("log %q, want %q", log, want)
	}
}

// TestFailureAfterExitSaysNothingRuns: the application exited by itself, so
// a failed rebuild keeps nothing.
func TestFailureAfterExitSaysNothingRuns(t *testing.T) {
	h := startLoop(t)
	(<-h.fx.processes) <- errors.New("exit status 1")
	h.waitLog("waiting for a change")
	h.fx.buildErr <- errors.New("main.go:4:2: undefined: x")
	h.change("/app/main.go") <- time.Time{}
	h.expect("generate", "build")
	h.waitLog("no application is running")
}
