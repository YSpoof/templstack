package templgen

import (
	"strings"
	"testing"
)

// TestEventTable checks the tables that package on is generated from: each
// Go name is its event's name in mixed caps, Go names and events are
// unique across both tables, no Go name meets another name of package on,
// an event without a handler form has no function, every window or
// document event has one target, and the restricted targets name element
// events.
func TestEventTable(t *testing.T) {
	seenGo, seenEvent := map[string]bool{}, map[string]bool{}
	for _, e := range allEvents() {
		if strings.ToLower(e.goName) != e.name {
			t.Errorf("%s: Go name %s does not spell the event", e.name, e.goName)
		}
		if seenGo[e.goName] || seenEvent[e.name] {
			t.Errorf("%s (%s) twice", e.name, e.goName)
		}
		seenGo[e.goName], seenEvent[e.name] = true, true
		if formless[e.name] != "" {
			t.Errorf("%s has no handler form but has a function", e.name)
		}
	}
	for _, name := range []string{"Event", "Handler", "Window", "Document"} {
		if seenGo[name] {
			t.Errorf("a Go name meets %s of package on", name)
		}
	}
	for _, e := range pageEvents {
		if e.target != onWindow && e.target != onDocument {
			t.Errorf("%s: target %d", e.name, e.target)
		}
	}
	for name := range elementTargets {
		if _, home, ok := eventOf(goNameOf(name)); !ok || home != 0 {
			t.Errorf("elementTargets: %s is not an element event", name)
		}
	}
	for name := range formless {
		if name != strings.ToLower(name) || goNameOf(name) != "" {
			t.Errorf("formless: %s", name)
		}
	}
}

// TestTargetProblems checks which target each kind of event may be bound
// to, and that the messages name the form to write.
func TestTargetProblems(t *testing.T) {
	for _, c := range []struct {
		name       string
		home, t    target
		wantPrefix string // "" for no problem
	}{
		{"click", 0, 0, ""},
		{"keydown", 0, onWindow, ""},
		{"click", 0, onDocument, ""},
		{"scroll", 0, onDocument, ""},
		{"resize", 0, onWindow, ""},
		{"selectionchange", 0, onDocument, ""},
		{"popstate", onWindow, onWindow, ""},
		{"visibilitychange", onDocument, onDocument, ""},
		{"popstate", onWindow, 0, "on.PopState binds popstate, which fires on the window, not on an element: write { on.Window(on.PopState("},
		{"visibilitychange", onDocument, onWindow, "visibilitychange fires on the document, not on the window: write on.Document(on.VisibilityChange("},
		{"resize", 0, onDocument, "resize fires on the window, not on the document: write on.Window(on.Resize("},
		{"selectionchange", 0, onWindow, "selectionchange fires on the document, not on the window: write on.Document(on.SelectionChange("},
		{"play", 0, onWindow, "on.Play binds play, which fires only on elements and does not bubble, so it never reaches the window"},
		{"toggle", 0, onDocument, "on.Toggle binds toggle, which fires only on elements and does not bubble, so it never reaches the document"},
	} {
		got := targetProblem(c.name, c.home, c.t, false)
		if c.wantPrefix == "" && got != "" || !strings.HasPrefix(got, c.wantPrefix) {
			t.Errorf("%s in %d: %q, want %q...", c.name, c.t, got, c.wantPrefix)
		}
	}
}

// TestEventsThatDoNotBubble: element events fired without bubbling reach
// neither wrapper, so a handler there would never run; bubbling ones reach
// both.
func TestEventsThatDoNotBubble(t *testing.T) {
	for _, name := range []string{"command", "contextlost", "contextrestored", "encrypted", "waitingforkey", "close",
		"contentvisibilityautostatechange", "mouseenter", "mouseleave", "pointerenter", "pointerleave", "toggle", "play"} {
		for _, w := range []target{onWindow, onDocument} {
			if targetProblem(name, 0, w, false) == "" {
				t.Errorf("%s is accepted in %s", name, w.wrapper())
			}
		}
	}
	for _, name := range []string{"click", "keydown", "enterpictureinpicture", "fullscreenchange", "formdata", "scroll", "scrollsnapchange"} {
		for _, w := range []target{onWindow, onDocument} {
			if p := targetProblem(name, 0, w, false); p != "" {
				t.Errorf("%s in %s: %s", name, w.wrapper(), p)
			}
		}
	}
}

// TestCustomNameOfTheOtherTarget: a standard name inside the wrong wrapper
// names the wrapper to use in the first message.
func TestCustomNameOfTheOtherTarget(t *testing.T) {
	for _, c := range []struct {
		name string
		in   target
		want string
	}{
		{"popstate", onDocument, "write on.Window(on.PopState("},
		{"visibilitychange", onWindow, "write on.Document(on.VisibilityChange("},
		{"resize", onDocument, "write on.Window(on.Resize("},
		{"popstate", onWindow, "use on.PopState"},
		{"click", onDocument, "use on.Click"},
	} {
		if problem, _ := customEventProblem(c.name, c.in, false); !strings.Contains(problem, c.want) {
			t.Errorf("%s in %s: %q, want %q", c.name, c.in.wrapper(), problem, c.want)
		}
	}
}

// TestCaptureReachesTheWrappers: in the capture phase every element event
// passes the window and the document on its way down, so with on.Capture
// (or on.Outside, which listens while capturing) none is refused for its
// target; an event of the window still does not reach the document.
func TestCaptureReachesTheWrappers(t *testing.T) {
	for _, name := range []string{"focus", "invalid", "play", "mouseenter", "resize", "selectionchange"} {
		for _, w := range []target{onWindow, onDocument} {
			if p := targetProblem(name, 0, w, true); p != "" {
				t.Errorf("%s in %s with capture: %s", name, w.wrapper(), p)
			}
		}
	}
	if targetProblem("popstate", onWindow, onDocument, true) == "" {
		t.Error("popstate is accepted in on.Document with capture")
	}
	if targetProblem("focus", 0, onDocument, false) == "" {
		t.Error("focus is accepted in on.Document without capture")
	}
	// cancel bubbles from a file input (HTML: the file picker's cancel).
	if p := targetProblem("cancel", 0, onDocument, false); p != "" {
		t.Errorf("cancel in on.Document: %s", p)
	}
}

// Requirement "Framework event names through on.Event": a name starting
// with templstack: in any case gets a warning, never an error; the two
// warnings of a flash on an element stand together.
func TestFrameworkEventWarnings(t *testing.T) {
	for _, c := range []struct {
		name string
		in   target
		want []string // parts of the warning, none for no warning
	}{
		{"templstack:navigate", onDocument, nil},
		{"templstack:leave", onDocument, nil},
		{"templstack:shard", onDocument, nil},
		{"templstack:flash", onDocument, []string{"on.Flash(func(f on.FlashMessage)"}},
		{"templstack:error", onDocument, []string{"on.Failure(func(f on.RequestFailure)"}},
		{"templstack:flash", 0, []string{"never reaches an element", "on.Document(on.Event(...))", "on.Flash("}},
		{"templstack:error", onWindow, []string{"never reaches the window", "on.Failure("}},
		{"templstack:navigate", 0, []string{"never reaches an element"}},
		{"Templstack:Flash", onDocument, []string{`no event "Templstack:Flash"`, "templstack:flash"}},
		{"templstack:flsh", onDocument, []string{"templstack:navigate, templstack:leave, templstack:shard, templstack:beforeshard, templstack:error and templstack:flash"}},
	} {
		problem, warning := customEventProblem(c.name, c.in, false)
		if problem != "" || (warning == "") != (c.want == nil) {
			t.Errorf("%s in %d: problem %q, warning %q", c.name, c.in, problem, warning)
		}
		for _, part := range c.want {
			if !strings.Contains(warning, part) {
				t.Errorf("%s in %d: warning %q, want %q in it", c.name, c.in, warning, part)
			}
		}
	}
}
