package coherence

import (
	"go/ast"
	"go/types"
	"slices"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// procCase is one handler of testdata/procs with its inputs and the outcome
// written by hand. There is no Go side: Call works only in the browser, so
// these tests run the translations in node against the fake procedures of
// driver.js.
type procCase struct {
	result  string
	signals []bool // per handler parameter
	inputs  []value
	want    outcome
}

var procCases = map[string]procCase{
	"procResultUsed":    {"none", []bool{true}, intValues(21), outcome{Kind: "none", Signals: intValues(42)}},
	"streamEach":        {"none", []bool{true}, intValues(0), outcome{Kind: "none", Signals: intValues(60)}},
	"procThenStatement": {"none", []bool{true}, intValues(21), outcome{Kind: "none", Signals: intValues(43)}},
	"procTwoCalls":      {"none", []bool{true}, intValues(5), outcome{Kind: "none", Signals: intValues(16)}},
	"procValueForm": {"none", []bool{true}, stringValues(""),
		outcome{Kind: "none", Signals: stringValues("bigint number string")}},
	"procReturned": {"value", []bool{false}, intValues(4),
		outcome{Kind: "value", Value: value{"int", "9"}, Text: "9", Signals: []value{}}},
	// The statement after the failed call does not run.
	// The panic after the await is reported as a panic; the last statement
	// does not run.
	"procPanicAfterAwait": {"none", []bool{true, false}, intValues(21, 0),
		outcome{Kind: "panic", Message: "runtime error: integer divide by zero", Signals: intValues(42)}},
	"procState": {"none", []bool{true}, stringValues(""),
		outcome{Kind: "none", Signals: stringValues("busy:earlier failure")}},
	"formAtRest": {"none", []bool{true}, stringValues(""),
		outcome{Kind: "none", Signals: stringValues(atRest)}},
	"shardState": {"none", []bool{true}, stringValues(""),
		outcome{Kind: "none", Signals: stringValues("idle:")}},
	"shardRefresh": {"none", []bool{true}, stringValues(""),
		outcome{Kind: "none", Signals: stringValues("refreshed 1")}},
	"procRejected": {"none", []bool{true}, intValues(0),
		outcome{Kind: "error", Message: "Error: procedure failed", Signals: intValues(1)}},
	// Form S: the inputs are the case literal's, n and done.
	"sharedProcThenSet": {"none", []bool{true, true}, []value{{"int", "21"}, {"bool", "false"}},
		outcome{Kind: "none", Signals: []value{{"int", "42"}, {"bool", "true"}}}},
	"sharedProcChain": {"none", []bool{true, true}, []value{{"int", "21"}, {"bool", "false"}},
		outcome{Kind: "none", Signals: []value{{"int", "84"}, {"bool", "true"}}}},
}

// atRest is the server's text of Progress, Sent and Total of a form, which
// the browser's form at rest must give too (formAtRest).
var atRest = func() string {
	var f ui.Form[struct{ Title string }]
	return rx.Format(f.Progress()) + ":" + rx.Format(f.Sent()) + ":" + rx.Format(f.Total())
}()

func TestProcedureCallsInJavaScript(t *testing.T) {
	pkg, err := gosrc.Load("testdata/procs")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := discover(pkg.Fset, pkg.Files)
	if err != nil {
		t.Fatal(err)
	}
	var plan []planCase
	for _, e := range entries {
		c, ok := procCases[e.Key]
		if !ok {
			t.Fatalf("no expected outcome for %s", e.Key)
		}
		var expr ast.Expr = e.Lit
		form := planForm{Name: "A", Async: callsProc(pkg.Info, e.Lit)}
		if e.Shared {
			expr, form.Name = handlerOf(e.Lit), "S"
		}
		js, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, expr)
		if err != nil {
			t.Fatalf("%s: %v", e.Key, err)
		}
		form.Source = js.Source
		// The procedures are captures. They follow the handler's own
		// arguments, which form A passes to the handler, where the extra
		// ones are ignored. In form S the case literal's parameters are
		// captures too.
		row := slices.Clone(c.inputs)
		signals := slices.Clone(c.signals)
		params := params(e.Lit)
		for _, v := range js.Captures {
			if i := slices.IndexFunc(params, func(id *ast.Ident) bool { return pkg.Info.Defs[id] == types.Object(v) }); i >= 0 {
				form.Captures = append(form.Captures, i)
				continue
			}
			form.Captures = append(form.Captures, len(row))
			row = append(row, value{"proc", v.Name()})
			signals = append(signals, false)
		}
		// Form S passes the handler the inputs after its own: none.
		plan = append(plan, planCase{Key: e.Key, Signals: signals, Result: c.result, Outer: len(row), Inputs: [][]value{row}, Forms: []planForm{form}})
	}
	if len(plan) != len(procCases) {
		t.Fatalf("found %d of %d handlers", len(plan), len(procCases))
	}
	lines, err := runNode(t.Context(), plan)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range lines {
		want := procCases[line.Key].want
		switch {
		case line.Error != "":
			t.Errorf("%s: %s", line.Key, line.Error)
		case len(line.Outcomes) != 1:
			t.Errorf("%s: %d outcomes, want 1", line.Key, len(line.Outcomes))
		case !sameOutcome(line.Outcomes[0], want):
			t.Errorf("%s:\n got %v\nwant %v", line.Key, line.Outcomes[0], want)
		}
	}
}

// sameOutcome is outcome equality including errors, which outcome.equal
// never accepts because Go cannot produce one.
func sameOutcome(o, p outcome) bool {
	return o.Kind == p.Kind && o.Value == p.Value && o.Text == p.Text &&
		o.Message == p.Message && slices.Equal(o.Signals, p.Signals)
}
