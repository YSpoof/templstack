package coherence

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/coherence/cases"
	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

// translateFunc is the translator call. It gets the case key and form only
// so tests can replace it with hand-written JavaScript and check the harness
// without the translator.
type translateFunc func(key, form string, fset *token.FileSet, info *types.Info, files []*ast.File, expr ast.Expr, options ...transpile.Option) (transpile.JS, error)

func translate(_, _ string, fset *token.FileSet, info *types.Info, files []*ast.File, expr ast.Expr, options ...transpile.Option) (transpile.JS, error) {
	return transpile.Expr(fset, info, files, expr, options...)
}

// casesPath is the import path of package cases. A case may call the
// functions of its subpackages, as a page calls those of its module.
const casesPath = "github.com/yspoof/templstack/internal/coherence/cases"

// subpackages gives the translator the subpackages of cases, checked again
// with their bodies by loader.
func subpackages(loader *gosrc.Loader) transpile.Option {
	return transpile.Sources(func(pkg *types.Package) (*types.Info, []*ast.File, error) {
		if !strings.HasPrefix(pkg.Path(), casesPath+"/") {
			return nil, nil, nil
		}
		return loader.Source(pkg)
	})
}

// formNames describes the two translation forms in reports.
var formNames = map[string]string{
	"A": "form A (whole function literal)",
	"B": "form B (returned expression, parameters as captures)",
	"S": "form S (returned handler, declarations as shared functions)",
}

// job is one case ready to run on both sides.
type job struct {
	Key   string
	Pos   token.Position
	Fn    reflect.Value
	Shape shape
	Forms []planForm
}

// loadJobs finds the cases in source, checks them against the compiled maps
// and translates the cases keep accepts; a nil translate skips translation.
// Failures are per case; err means the harness cannot run at all.
func loadJobs(translate translateFunc, keep func(key string) bool) (jobs []job, failures []string, err error) {
	loader := gosrc.NewLoader()
	pkg, err := loader.Load("cases", gosrc.Overlay{})
	if err != nil {
		return nil, nil, err
	}
	sources := subpackages(loader)
	entries, err := discover(pkg.Fset, pkg.Files)
	if err != nil {
		return nil, nil, err
	}
	compiled := cases.All()
	if err := checkKeys(entries, compiled); err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		if !keep(e.Key) {
			continue
		}
		j := job{Key: e.Key, Pos: pkg.Fset.Position(e.Lit.Pos()), Fn: reflect.ValueOf(compiled[e.Key])}
		exprs := map[string]ast.Expr{"A": e.Lit, "B": returned(e.Lit)}
		if e.Shared {
			handler := handlerOf(e.Lit)
			if handler == nil {
				failures = append(failures, fmt.Sprintf("%s %s: a shared case must end in return func(...) { ... }", j.Pos, e.Key))
				continue
			}
			exprs = map[string]ast.Expr{"S": handler}
			j.Shape, err = sharedShapeOf(j.Fn.Type(), paramNames(e.Lit), paramNames(handler))
		} else {
			j.Shape, err = shapeOf(j.Fn.Type(), paramNames(e.Lit))
		}
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s %s: %v", j.Pos, e.Key, err))
			continue
		}
		if slices.ContainsFunc(j.Shape.Params, func(p param) bool { return p.Base == "event" }) {
			// Form B would make the event a capture, which the translator
			// rejects: an event exists only inside its handler.
			delete(exprs, "B")
		}
		for _, name := range []string{"A", "B", "S"} {
			if translate == nil || exprs[name] == nil {
				continue
			}
			form, err := translateForm(pkg, e, name, exprs[name], translate, sources)
			if err != nil {
				failures = append(failures, fmt.Sprintf("%s %s: %v", e.Key, formNames[name], err))
				continue
			}
			j.Forms = append(j.Forms, form)
		}
		jobs = append(jobs, j)
	}
	return jobs, failures, nil
}

// translateForm translates one expression and maps each capture to the
// parameter it stands for. A capture is matched by object identity, which is
// the parameter with the same name without being fooled by shadowing. A
// field path, p.Home.City, is the parameter its root names at the
// expression, and its fields.
func translateForm(pkg *gosrc.Package, e entry, name string, expr ast.Expr, translate translateFunc, sources transpile.Option) (planForm, error) {
	js, err := translate(e.Key, name, pkg.Fset, pkg.Info, pkg.Files, expr, sources)
	if err != nil {
		return planForm{}, fmt.Errorf("translator rejected the case:\n%s", positioned(pkg.Fset, err, expr.Pos()))
	}
	form := planForm{Name: name, Source: js.Source, Captures: []int{}, Fields: [][]string{}, Async: callsProc(pkg.Info, expr)}
	if name == "S" {
		// A shared function the handler calls may wait.
		form.Async = callsProc(pkg.Info, e.Lit)
	}
	if name == "A" && len(js.Captures) > 0 {
		return planForm{}, fmt.Errorf("whole literal has captures %v", js.Captures)
	}
	ids := params(e.Lit)
	for k, capture := range js.Captures {
		root, fields := types.Object(capture), []string{}
		if capture.IsField() {
			first, rest, _ := strings.Cut(js.CaptureExprs[k], ".")
			_, root = pkg.Types.Scope().Innermost(expr.Pos()).LookupParent(first, expr.Pos())
			fields = strings.Split(rest, ".")
		}
		index := -1
		for i, id := range ids {
			if id != nil && pkg.Info.Defs[id] == root {
				index = i
			}
		}
		if index < 0 {
			return planForm{}, fmt.Errorf("capture %v is not a parameter of the case", capture)
		}
		form.Captures = append(form.Captures, index)
		form.Fields = append(form.Fields, fields)
	}
	return form, nil
}

// positioned writes each joined translator error on its own line with file,
// line and column. Errors without a position get the expression's; one in
// the body of a called function names that place too.
func positioned(fset *token.FileSet, err error, at token.Pos) string {
	list := []error{err}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		list = joined.Unwrap()
	}
	var lines []string
	for _, e := range list {
		pos, in := at, ""
		var te *transpile.Error
		if errors.As(e, &te) && te.Pos.IsValid() {
			pos = te.Pos
		}
		if te != nil && te.At.IsValid() {
			in = fmt.Sprintf(" (at %s)", fset.Position(te.At))
		}
		lines = append(lines, fmt.Sprintf("\t%s: %v%s", fset.Position(pos), e, in))
	}
	return strings.Join(lines, "\n")
}

// check runs every job in Go and in node and returns one report per failing
// case and form. err means node could not run the plan.
func check(ctx context.Context, jobs []job) ([]string, error) {
	var failures []string
	var plan []planCase
	goOutcomes := map[string][]outcome{}
	for _, j := range jobs {
		rows := inputs(j.Shape.Params)
		outs, err := runGoAll(j, rows)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s %s: Go side: %v", j.Pos, j.Key, err))
			continue
		}
		goOutcomes[j.Key] = outs
		c := planCase{Key: j.Key, Result: j.Shape.Result, Outer: j.Shape.Outer, Inputs: rows, Forms: j.Forms}
		for _, p := range j.Shape.Params {
			c.Signals = append(c.Signals, p.Signal)
			c.Derived = append(c.Derived, p.Derived)
		}
		plan = append(plan, c)
	}

	lines, err := runNode(ctx, plan)
	if err != nil {
		return nil, err
	}
	got := map[[2]string]jsLine{}
	for _, line := range lines {
		got[[2]string{line.Key, line.Form}] = line
	}
	for _, j := range jobs {
		for _, form := range j.Forms {
			line, ok := got[[2]string{j.Key, form.Name}]
			if report := compare(j, form.Name, goOutcomes[j.Key], line, ok); report != "" {
				failures = append(failures, report)
			}
		}
	}
	return failures, nil
}

func runGoAll(j job, rows [][]value) ([]outcome, error) {
	var outs []outcome
	for _, row := range rows {
		out, err := runGo(j.Fn, j.Shape, row)
		if err != nil {
			return nil, fmt.Errorf("inputs %s: %w", describeInputs(j.Shape, row), err)
		}
		outs = append(outs, out)
	}
	return outs, nil
}

const shownMismatches = 5

// compare returns "" when JavaScript agrees with Go on every input, and
// otherwise a report naming the case, the form and the first mismatches.
func compare(j job, form string, goOuts []outcome, line jsLine, found bool) string {
	head := fmt.Sprintf("%s %s, %s", j.Pos, j.Key, formNames[form])
	switch {
	case !found:
		return head + ": no output from node"
	case line.Error != "":
		return fmt.Sprintf("%s: JavaScript could not load the translation: %s\n\tsource: %s", head, line.Error, sourceOf(j, form))
	case len(line.Outcomes) != len(goOuts):
		return fmt.Sprintf("%s: node gave %d outcomes for %d inputs", head, len(line.Outcomes), len(goOuts))
	}
	rows := inputs(j.Shape.Params)
	var shown []string
	count := 0
	for i, goOut := range goOuts {
		if goOut.equal(line.Outcomes[i]) {
			continue
		}
		count++
		if count <= shownMismatches {
			shown = append(shown, fmt.Sprintf("\tinputs %s\n\t\tGo:         %v\n\t\tJavaScript: %v",
				describeInputs(j.Shape, rows[i]), goOut, line.Outcomes[i]))
		}
	}
	if count == 0 {
		return ""
	}
	if count > shownMismatches {
		shown = append(shown, fmt.Sprintf("\tand %d more mismatches", count-shownMismatches))
	}
	return fmt.Sprintf("%s: %d of %d inputs differ\n\tsource: %s\n%s",
		head, count, len(goOuts), sourceOf(j, form), strings.Join(shown, "\n"))
}

func sourceOf(j job, form string) string {
	for _, f := range j.Forms {
		if f.Name == form {
			return f.Source
		}
	}
	return ""
}

func describeInputs(s shape, row []value) string {
	if len(row) == 0 {
		return "(none)"
	}
	var parts []string
	for i, p := range s.Params {
		prefix := ""
		if p.Signal {
			prefix = "signal of "
		}
		if p.Derived {
			prefix = "derived value of "
		}
		parts = append(parts, fmt.Sprintf("%s = %s%v", p.Name, prefix, row[i]))
	}
	return strings.Join(parts, ", ")
}

// callsProc reports whether a root function literal calls a procedure, which
// makes its translation asynchronous. It is decided from the Go source, so a
// translation that returns a promise anywhere else fails.
func callsProc(info *types.Info, expr ast.Expr) bool {
	if _, ok := expr.(*ast.FuncLit); !ok {
		return false
	}
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			s := info.Selections[sel]
			if s != nil && (s.Obj().Name() == "Call" || s.Obj().Name() == "Each") && s.Obj().Pkg() != nil && s.Obj().Pkg().Path() == "github.com/yspoof/templstack/ui" {
				found = true
			}
		}
		return !found
	})
	return found
}
