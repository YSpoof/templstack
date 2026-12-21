package templgen

import (
	"go/ast"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Hints of a field: f.Field(path, ui.DescribedBy(ids...)) names the
// elements that describe the field, which Field writes in aria-describedby
// before the error's id. The rewrite passes the ids after FormField's own
// arguments, ref.FormField(ctx, f, path, kind, own, ids...), and a block
// or a view after the builder's, b.formField(f, PATH, KIND, OWN, IDS...):
// each option is written inline, where the generator reads its ids.

// checkFieldHints checks the options of f.Field(path, options...), call,
// what the method, hidden for a hidden input: each an inline
// ui.DescribedBy with its ids written one by one, a constant id non-empty,
// without ASCII whitespace and UTF-8; none on a hidden input, which nothing
// describes.
func (r *rewriter) checkFieldHints(call *ast.CallExpr, what string, hidden bool) bool {
	if len(call.Args) < 2 {
		return true
	}
	if call.Ellipsis.IsValid() {
		r.errorAt(call.Args[1].Pos(), what+" takes its options written inline, as ui.DescribedBy(\"nameHint\"), where templstack generate reads them: not as a slice")
		return false
	}
	if hidden {
		r.errorAt(call.Args[1].Pos(), "a hidden <input> with "+what+" is described by nothing: remove ui.DescribedBy")
		return false
	}
	for _, o := range call.Args[1:] {
		inner, _ := ast.Unparen(o).(*ast.CallExpr)
		if inner == nil || !isFuncCall(r.pkg.Info, inner, uiPath, "DescribedBy") {
			r.errorAt(o.Pos(), "an option of "+what+" is written inline, as ui.DescribedBy(\"nameHint\"), where templstack generate reads its ids: not as a variable or the result of another function")
			return false
		}
		if inner.Ellipsis.IsValid() || len(inner.Args) == 0 {
			r.errorAt(o.Pos(), "ui.DescribedBy takes its ids written one by one, at least one: ui.DescribedBy(\"nameHint\", \"nameMore\")")
			return false
		}
		for _, a := range inner.Args {
			if id, ok := r.constString(a); ok && !isHintID(id) {
				r.errorAt(a.Pos(), "ui.DescribedBy: "+strconv.Quote(id)+" is no id: write a text without whitespace")
				return false
			}
		}
	}
	return true
}

// isHintID reports whether id can stand in aria-describedby as one id, as
// ref.FormField checks it: non-empty, without ASCII whitespace, UTF-8.
func isHintID(id string) bool {
	return id != "" && !strings.ContainsAny(id, " \t\n\f\r") && utf8.ValidString(id)
}

// removeFieldOptions records that the rewrite of f.Field(path,
// options...), call, takes out the function of each option and its
// qualifier, so that an import of ui used by them alone goes
// (unusedImports).
func (r *rewriter) removeFieldOptions(call *ast.CallExpr) {
	for _, o := range call.Args[1:] {
		inner, ok := ast.Unparen(o).(*ast.CallExpr)
		if !ok {
			continue
		}
		fun := ast.Unparen(inner.Fun)
		id := identOf(fun)
		if sel, ok := fun.(*ast.SelectorExpr); ok {
			id = sel.Sel
		}
		r.remove(id, fun)
	}
}

// fieldHints returns the ids of the options of f.Field(path, options...),
// call, which checkFieldHints checked: the arguments of each
// ui.DescribedBy, in order.
func fieldHints(call *ast.CallExpr) []ast.Expr {
	var ids []ast.Expr
	for _, o := range call.Args[1:] {
		if inner, ok := ast.Unparen(o).(*ast.CallExpr); ok {
			ids = append(ids, inner.Args...)
		}
	}
	return ids
}
