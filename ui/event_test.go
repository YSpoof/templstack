package ui

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// The server events of the tests: one for everyone, one per account, one
// behind a chain the tests set (withItemChain).
var (
	eventPublic  = NewEvent("uiEventTest:public")
	eventAccount = NewEvent("uiEventTest:account", Audience(testAccountOf))
	eventGuarded = NewEvent("uiEventTest:guarded", Reconnect(4*time.Second))
)

// recordEmits records the accepted emits for the rest of the test, as
// [name, audience, detail].
func recordEmits(t *testing.T) func() [][3]string {
	t.Helper()
	var mu sync.Mutex
	var taken [][3]string
	t.Cleanup(watchEmits(func(name, audience, detail string) {
		mu.Lock()
		defer mu.Unlock()
		taken = append(taken, [3]string{name, audience, detail})
	}))
	return func() [][3]string {
		mu.Lock()
		defer mu.Unlock()
		return taken
	}
}

// Requirement "Declaring a server event": a refused name, a name declared
// twice, an option twice or nil panic when the program starts.
func TestNewEventPanics(t *testing.T) {
	for _, tc := range []struct {
		what string
		fn   func()
		want []string
	}{
		{"standard name", func() { NewEvent("click") }, []string{`"click"`, "application event name"}},
		{"framework's", func() { NewEvent("templstack:x") }, []string{`"templstack:x"`, "templstack:"}},
		{"long", func() { NewEvent("a:" + strings.Repeat("x", 63)) }, []string{"64 bytes"}},
		{"twice", func() { NewEvent("uiEventTest:public") }, []string{`"uiEventTest:public"`, "twice"}},
		{"audience twice", func() { NewEvent("uiEventTest:a2", Audience(testAccountOf), Audience(testAccountOf)) }, []string{"ui.NewEvent", "Audience", "twice"}},
		{"reconnect twice", func() { NewEvent("uiEventTest:r2", Reconnect(time.Second), Reconnect(2*time.Second)) }, []string{"ui.NewEvent", "Reconnect", "twice"}},
		{"nil option", func() { NewEvent("uiEventTest:nil", nil) }, []string{"ui.NewEvent", "nil option"}},
	} {
		mustPanic(t, tc.what, tc.fn, tc.want...)
	}
	if eventPublic != "uiEventTest:public" {
		t.Errorf("the event is %q", eventPublic)
	}
}

// Requirement "Misuse of a server event", in a test binary and in
// development mode: each mistake panics naming the event.
func TestEmitMisuse(t *testing.T) {
	setDev(t, false)
	taken := recordEmits(t)
	long := strings.Repeat("x", 257)
	for _, tc := range []struct {
		what string
		fn   func()
		want []string
	}{
		{"converted by hand", func() { Emit(Event("x:y"), "a") }, []string{`"x:y"`, "ui.NewEvent"}},
		{"converted, for an audience", func() { EmitFor(Event("x:y"), "a1", "a") }, []string{"ui.EmitFor", `"x:y"`, "ui.NewEvent"}},
		{"detail over 256 bytes", func() { Emit(eventPublic, long) }, []string{"uiEventTest:public", "256 bytes"}},
		{"no audience", func() { EmitFor(eventPublic, "a1", "a") }, []string{"uiEventTest:public", "ui.Audience"}},
		{"empty audience", func() { EmitFor(eventAccount, "", "a") }, []string{"uiEventTest:account", "empty"}},
		{"long audience", func() { EmitFor(eventAccount, long, "a") }, []string{"uiEventTest:account", "256 bytes"}},
	} {
		mustPanic(t, tc.what, tc.fn, tc.want...)
	}
	setDev(t, true)
	mustPanic(t, "development", func() { Emit(Event("x:y"), "a") }, `"x:y"`)
	if got := taken(); len(got) != 0 {
		t.Errorf("recorded %q", got)
	}
}

// Requirement "Misuse of a server event" in production: the event is
// dropped, one error is logged per mistake and the hook is told once with
// kind live and a nil request.
func TestEmitMisuseProduction(t *testing.T) {
	asProduction(t)
	logged := captureCallLog(t)
	var mu sync.Mutex
	var requests []*http.Request
	var told []Failure
	hookTo(t, func(r *http.Request, f Failure) {
		mu.Lock()
		defer mu.Unlock()
		requests, told = append(requests, r), append(told, f)
	})
	misused.Clear()
	taken := recordEmits(t)
	Emit(eventPublic, strings.Repeat("x", 300))
	Emit(eventPublic, strings.Repeat("x", 400))
	if n := strings.Count(logged.String(), "over 256 bytes"); n != 1 {
		t.Errorf("%d log lines: %s", n, logged)
	}
	mu.Lock()
	defer mu.Unlock()
	wantFailures(t, "hook", told, Failure{Kind: "live", Name: "uiEventTest:public", Status: 0})
	if len(requests) != 1 || requests[0] != nil {
		t.Errorf("hook told with requests %v", requests)
	}
	if got := taken(); len(got) != 0 {
		t.Errorf("recorded %q", got)
	}
}

// Requirement "Emitting a server event": a detail of 256 bytes passes, an
// invalid UTF-8 sequence becomes U+FFFD, an event for an audience keeps
// it, and nothing waits without a connection.
func TestEmitDetail(t *testing.T) {
	taken := recordEmits(t)
	full := strings.Repeat("é", 128)
	Emit(eventPublic, full)
	Emit(eventPublic, "a\xffb")
	EmitFor(eventAccount, "a1", "")
	want := [][3]string{{"uiEventTest:public", "", full}, {"uiEventTest:public", "", "a�b"}, {"uiEventTest:account", "a1", ""}}
	got := taken()
	if len(got) != len(want) {
		t.Fatalf("recorded %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("emit %d: %q, want %q", i, got[i], want[i])
		}
	}
}

// The render check of a handler of a server event: a declared event of the
// render's tree passes, one converted by hand fails naming ui.NewEvent.
func TestEventServed(t *testing.T) {
	if err := render.EventServed(context.Background(), "uiEventTest:public"); err != nil {
		t.Errorf("declared: %v", err)
	}
	if err := render.EventServed(context.Background(), "x:never"); err == nil || !strings.Contains(err.Error(), "ui.NewEvent") {
		t.Errorf("undeclared: %v", err)
	}
}
