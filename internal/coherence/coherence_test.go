package coherence

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/transpile"
)

func all(string) bool { return true }

// TestCoherence runs every case through the translator, then in Go and in
// node, and requires identical outcomes.
func TestCoherence(t *testing.T) {
	jobs, failures, err := loadJobs(translate, all)
	if err != nil {
		t.Fatal(err)
	}
	reports, err := check(t.Context(), jobs)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range append(failures, reports...) {
		t.Error(f)
	}
	forms, calls := 0, 0
	for _, j := range jobs {
		forms += len(j.Forms)
		calls += len(j.Forms) * len(inputs(j.Shape.Params))
	}
	t.Logf("%d cases, %d translations, %d calls compared", len(jobs), forms, calls)
}

// handSource stands in for a translation. Captures names the parameters the
// source takes, in order.
type handSource struct {
	Source   string
	Captures []string
}

// fakeTranslate returns hand-written JavaScript by case key and form.
func fakeTranslate(sources map[string]map[string]handSource) translateFunc {
	return func(key, form string, _ *token.FileSet, info *types.Info, files []*ast.File, expr ast.Expr, _ ...transpile.Option) (transpile.JS, error) {
		h, ok := sources[key][form]
		if !ok {
			return transpile.JS{}, &transpile.Error{Pos: expr.Pos(), Msg: "no hand-written source"}
		}
		var scope ast.Node = expr
		if form == "S" {
			// The captures of form S are used in the shared functions.
			scope = caseOf(files, expr)
		}
		js := transpile.JS{Source: h.Source}
		for _, name := range h.Captures {
			js.Captures = append(js.Captures, usedVar(info, scope, name))
		}
		return js, nil
	}
}

// caseOf is the case literal that holds expr.
func caseOf(files []*ast.File, expr ast.Expr) ast.Node {
	var found ast.Node
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			if kv, ok := n.(*ast.KeyValueExpr); ok && kv.Value.Pos() <= expr.Pos() && expr.End() <= kv.Value.End() {
				found = kv.Value
			}
			return found == nil
		})
	}
	return found
}

func usedVar(info *types.Info, scope ast.Node, name string) *types.Var {
	var found *types.Var
	ast.Inspect(scope, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found, _ = info.Uses[id].(*types.Var)
		}
		return found == nil
	})
	return found
}

// runHand runs the cases named in sources with their hand-written
// translations and returns every failure.
func runHand(t *testing.T, sources map[string]map[string]handSource) []string {
	t.Helper()
	jobs, failures, err := loadJobs(fakeTranslate(sources), func(key string) bool { return sources[key] != nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != len(sources) {
		t.Fatalf("found %d of %d hand-written cases", len(jobs), len(sources))
	}
	reports, err := check(t.Context(), jobs)
	if err != nil {
		t.Fatal(err)
	}
	return append(failures, reports...)
}

var ab = []string{"a", "b"}

// correct are hand-written translations that must agree with Go.
var correct = map[string]map[string]handSource{
	"intAdd": {
		"A": {"() => (a, b) => $.add(a, b)", nil},
		"B": {"(a, b) => $.add(a, b)", ab},
	},
	"intDiv": {
		"A": {"() => (a, b) => $.div(a, b)", nil},
		"B": {"(a, b) => $.div(a, b)", ab},
	},
	"stringLess": {
		"A": {"() => (a, b) => ($.cmp(a, b) < 0)", nil},
		"B": {"(a, b) => ($.cmp(a, b) < 0)", ab},
	},
	"signalIncrement": {
		"A": {"() => (count) => { count.set($.add(count.get(), 1n)); }", nil},
	},
	"signalResetHandler": {
		"A": {"() => (count) => () => { count.set(0n); }", nil},
		"B": {"(count) => () => { count.set(0n); }", []string{"count"}},
	},
	"condEager": {
		"A": {"() => (n) => $.cond((n !== 0n), $.div(10n, n), 0n)", nil},
		"B": {"(n) => $.cond((n !== 0n), $.div(10n, n), 0n)", []string{"n"}},
	},
	"floatNeg": {
		"A": {"() => (a) => (-a)", nil},
		"B": {"(a) => (-a)", []string{"a"}},
	},
}

func TestHarnessAgreesWithCorrectSources(t *testing.T) {
	for _, f := range runHand(t, correct) {
		t.Error(f)
	}
}

func TestHarnessReportsMismatch(t *testing.T) {
	failures := runHand(t, map[string]map[string]handSource{
		"intAdd": {
			"A": {"() => (a, b) => $.sub(a, b)", nil},
			"B": {"(a, b) => $.sub(a, b)", ab},
		},
	})
	if len(failures) != 2 {
		t.Fatalf("got %d failures, want one per form:\n%s", len(failures), strings.Join(failures, "\n"))
	}
	for i, form := range []string{"form A", "form B"} {
		for _, want := range []string{"intAdd", form, "inputs a = int -9223372036854775808, b = int -9223372036854775807", "Go:", "JavaScript:", "more mismatches"} {
			if !strings.Contains(failures[i], want) {
				t.Errorf("report does not contain %q:\n%s", want, failures[i])
			}
		}
	}
}

// sharedChooseJS is form S of sharedChoose, written by hand.
const sharedChooseJS = `(chosen, typed) => () => { const choose = () => { chosen.set(typed.get()); typed.set(""); }; choose(); }`

// TestHarnessSharedForm: form S runs the returned handler with the case
// literal's parameters as captures, and a wrong handler fails.
func TestHarnessSharedForm(t *testing.T) {
	captures := []string{"chosen", "typed"}
	for _, f := range runHand(t, map[string]map[string]handSource{"sharedChoose": {"S": {sharedChooseJS, captures}}}) {
		t.Error(f)
	}
	broken := strings.Replace(sharedChooseJS, `typed.set("")`, `typed.set("x")`, 1)
	failures := runHand(t, map[string]map[string]handSource{"sharedChoose": {"S": {broken, captures}}})
	if len(failures) != 1 || !strings.Contains(failures[0], "sharedChoose, form S") {
		t.Errorf("got failures %v, want one for form S", failures)
	}
}

func TestHarnessPlainErrorIsNotPanic(t *testing.T) {
	failures := runHand(t, map[string]map[string]handSource{
		"intDiv": {
			"A": {"() => (a, b) => a / b", nil},
			"B": {"(a, b) => (", ab},
		},
	})
	text := strings.Join(failures, "\n")
	for _, want := range []string{
		`Go:         panic "runtime error: integer divide by zero"`,
		`JavaScript: JavaScript exception "RangeError`,
		"form B (returned expression, parameters as captures): JavaScript could not load the translation: SyntaxError",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("failures do not contain %q:\n%s", want, text)
		}
	}
}

func TestHarnessRejectionShowsPosition(t *testing.T) {
	_, failures, err := loadJobs(fakeTranslate(nil), func(key string) bool { return key == "intAdd" })
	if err != nil {
		t.Fatal(err)
	}
	if len(failures) != 2 {
		t.Fatalf("got %d failures, want one per form:\n%s", len(failures), strings.Join(failures, "\n"))
	}
	for _, f := range failures {
		if !strings.Contains(f, "integer.go:") || !strings.Contains(f, "no hand-written source") {
			t.Errorf("failure does not show the position and message:\n%s", f)
		}
	}
}

const fixture = `package fixture

var M = map[string]any{
	"one": func() int { return 1 },
	"two": func() int { return 2 },
}
`

func TestHarnessKeyCheck(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", fixture, 0)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := discover(fset, []*ast.File{file})
	if err != nil {
		t.Fatal(err)
	}
	if err := checkKeys(entries, map[string]any{"one": nil, "two": nil}); err != nil {
		t.Errorf("same keys: %v", err)
	}
	err = checkKeys(entries, map[string]any{"one": nil, "three": nil})
	if err == nil || !strings.Contains(err.Error(), "only in source [two]") || !strings.Contains(err.Error(), "only in compiled maps [three]") {
		t.Errorf("different keys: got %v", err)
	}
}

func TestHarnessDiscoveryRejectsOtherElements(t *testing.T) {
	src := strings.Replace(fixture, `"two": func() int { return 2 },`, `"one": func() int { return 2 }, "three": 3,`, 1)
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = discover(fset, []*ast.File{file})
	if err == nil || !strings.Contains(err.Error(), `fixture.go:5:2: duplicate key "one"`) || !strings.Contains(err.Error(), "fixture.go:5:34: value is not a function literal") {
		t.Errorf("got %v", err)
	}
}

// TestGoCasesRun runs every case in Go over all its inputs, so a case the
// harness cannot handle fails here even while the translator is missing.
func TestGoCasesRun(t *testing.T) {
	jobs, failures, err := loadJobs(nil, all)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range failures {
		t.Error(f)
	}
	calls := 0
	for _, j := range jobs {
		rows := inputs(j.Shape.Params)
		outs, err := runGoAll(j, rows)
		if err != nil {
			t.Errorf("%s: %v", j.Key, err)
			continue
		}
		calls += len(outs)
		for i, out := range outs {
			if out.Kind == "panic" && !strings.HasPrefix(out.Message, "runtime error: ") {
				t.Errorf("%s inputs %s: unexpected panic %q", j.Key, describeInputs(j.Shape, rows[i]), out.Message)
			}
		}
	}
	t.Logf("%d cases, %d calls", len(jobs), calls)
}
