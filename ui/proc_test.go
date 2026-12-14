package ui_test

import (
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// Procedures are created once, at package level, so the tests also pass with
// -count above 1: the registry is global.
var (
	procDouble  = ui.NewProc1("uiProcTest.double", func(cx *ui.Cx, n int) int { return n * 2 })
	procCapture = ui.NewProc1("uiProcTest.capture", func(cx *ui.Cx, n int) int { return n * 2 })
	procCall0   = ui.NewProc0("uiProcTest.call0", func(cx *ui.Cx) int { return 0 })
	procCall1   = ui.NewProc1("uiProcTest.call1", func(cx *ui.Cx, a int) int { return a })
	procCall2   = ui.NewProc2("uiProcTest.call2", func(cx *ui.Cx, a, b string) string { return a + b })
	procCall3   = ui.NewProc3("uiProcTest.call3", func(cx *ui.Cx, a, b, c bool) bool { return a && b && c })
	_           = ui.NewProc0("uiProcTest.A-b_9", func(cx *ui.Cx) int { return 0 })
	_           = ui.NewProc0("0uiProcTest", func(cx *ui.Cx) int { return 0 })
)

// Scenario "Duplicate name".
func TestProcDuplicateName(t *testing.T) {
	message := mustPanic(t, func() {
		ui.NewProc1("uiProcTest.double", func(cx *ui.Cx, n int) int { return n * 3 })
	})
	if !strings.Contains(message, "uiProcTest.double") {
		t.Errorf("message %q does not name the procedure", message)
	}
}

func TestProcInvalidNames(t *testing.T) {
	for _, name := range []string{"", ".a", "-a", "a/b", "a b", "a\n", "ä", "a:b", `a"b`} {
		message := mustPanic(t, func() { ui.NewProc0(name, func(cx *ui.Cx) int { return 0 }) })
		if !strings.Contains(message, "invalid") {
			t.Errorf("name %q: message %q", name, message)
		}
	}
}

func TestProcNilFunction(t *testing.T) {
	message := mustPanic(t, func() { ui.NewProc0[int]("uiProcTest.nil", nil) })
	if !strings.Contains(message, "uiProcTest.nil") {
		t.Errorf("message %q does not name the procedure", message)
	}
}

func TestProcCallOnServerPanics(t *testing.T) {
	calls := map[string]func(){
		"uiProcTest.call0": func() { procCall0.Call() },
		"uiProcTest.call1": func() { procCall1.Call(1) },
		"uiProcTest.call2": func() { procCall2.Call("a", "b") },
		"uiProcTest.call3": func() { procCall3.Call(true, true, true) },
	}
	for name, call := range calls {
		if message := mustPanic(t, call); !strings.Contains(message, name) {
			t.Errorf("message %q does not name %s", message, name)
		}
	}
}

func TestProcCaptureInPayload(t *testing.T) {
	double := procCapture
	ctx := ui.NewContext(context.Background())
	count := rx.State(ctx, 21)
	got := attrs(t, ref.OnRef(ctx, "click", "0000000a.0", func() { count.Set(double.Call(count.Get())) }, count, double))
	want := ` data-ts-0000000a.0="` + T + ` e click [[0,&#34;i&#34;,&#34;21&#34;],&#34;uiProcTest.capture&#34;]"`
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	got = render(t, ref.TextRef("0000000a.1", "x", double))
	if want := `<!--ts$ ` + T + ` 0000000a.1 ["uiProcTest.capture"]-->x<!--/ts$ ` + T + `-->`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A type outside the vocabulary panics when the procedure is created, with
// a message that names the procedure and the type.
func TestProcTypeOutsideVocabulary(t *testing.T) {
	calls := map[string]func(){
		"map[string]int": func() { ui.NewProc1("uiProcTest.map", func(cx *ui.Cx, m map[string]int) int { return 0 }) },
		"func()":         func() { ui.NewProc0("uiProcTest.func", func(cx *ui.Cx) func() { return nil }) },
		"int32":          func() { ui.NewProc1("uiProcTest.int32", func(cx *ui.Cx, n int32) int { return 0 }) },
	}
	for typ, call := range calls {
		message := mustPanic(t, call)
		if !strings.Contains(message, "uiProcTest.") || !strings.Contains(message, typ) {
			t.Errorf("%s: message %q does not name the procedure and the type", typ, message)
		}
	}
}

// A sized or unsigned integer type, as a procedure's argument or result, is
// refused with the conversion to write; a map is not given the clause.
func TestProcIntegerTypeNamesConversion(t *testing.T) {
	const clause = "use int and convert at the boundary, as int(id)"
	calls := map[string]func(){
		"int64 argument":  func() { ui.NewProc1("uiProcTest.int64", func(cx *ui.Cx, n int64) int { return 0 }) },
		"uint64 argument": func() { ui.NewProc1("uiProcTest.uint64", func(cx *ui.Cx, n uint64) int { return 0 }) },
		"uint64 result":   func() { ui.NewProc0("uiProcTest.uint64Result", func(cx *ui.Cx) uint64 { return 0 }) },
		"float32":         func() { ui.NewProc1("uiProcTest.float32", func(cx *ui.Cx, n float32) int { return 0 }) },
	}
	for name, call := range calls {
		want := clause
		if name == "float32" {
			want = "use float64"
		}
		if message := mustPanic(t, call); !strings.Contains(message, want) {
			t.Errorf("%s: message %q lacks %q", name, message, want)
		}
	}
	message := mustPanic(t, func() { ui.NewProc1("uiProcTest.mapClause", func(cx *ui.Cx, m map[string]int) int { return 0 }) })
	if strings.Contains(message, "use ") {
		t.Errorf("map: message %q holds a clause", message)
	}
}

// On the server Pending is false and Failed empty, so a button with
// disabled?={ p.Pending() } renders without disabled, and a text that shows
// Failed is empty. The calls are the generated forms of those expressions
// (examples/procedures/app_templ.go); the binding is announced, the
// attribute is not written.
func TestProcStateOnTheServer(t *testing.T) {
	if procCall1.Pending() || procCall1.Failed() != "" {
		t.Fatalf("Pending %v, Failed %q", procCall1.Pending(), procCall1.Failed())
	}
	ctx := ui.NewContext(context.Background())
	got := attrs(t, ref.AttrRef(ctx, "disabled", "0000000a.0", procCall1.Pending(), procCall1))
	if want := ` data-ts-0000000a.0="` + T + ` b disabled [&#34;uiProcTest.call1&#34;]"`; got != want {
		t.Errorf("disabled?={ p.Pending() }: %q, want %q", got, want)
	}
	if got := render(t, ref.TextRef("0000000a.1", procCall1.Failed(), procCall1)); got != `<!--ts$ `+T+` 0000000a.1 ["uiProcTest.call1"]--><!--/ts$ `+T+`-->` {
		t.Errorf("text of Failed(): %q", got)
	}
}
