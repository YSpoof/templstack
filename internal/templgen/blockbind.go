package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// fieldBind writes BindField or BindAt in the form the rewrite chose:
// b.bindField(FORM, signal, field, option) or b.bindAt(FORM, rows, key,
// field, option), FORM "field", "content" (the marker alone) or "open" (on
// details), as browser/blockMarkers.js takes them.
func (bb *blockBuilder) fieldBind(m *nestedMarker, call *ast.CallExpr, at parser.Position) {
	bb.allow("fieldBind")
	method, first := "b.bindField(", 2 // the options follow (signal, field)
	if m.m.form == "BindAtRef" {
		method, first = "b.bindAt(", 3 // and (rows, key, field)
	}
	kind := "field"
	switch m.refForm() {
	case "OpenRef":
		kind = "open"
	case "BindFieldContentRef", "BindAtContentRef":
		kind = "content"
	}
	args := []string{transpile.Quote(kind)}
	for _, a := range call.Args[:first] {
		v, generic := bb.passedOn(a) // BindAt's rows and key in a generic component: genericbindat.go
		if t := bb.r.pkg.Info.TypeOf(a); m.m.form == "BindAtRef" && !generic && holdsTypeParam(t) && bb.stop == nil {
			bb.failGo(a.Pos(), fmt.Sprintf(stopRowsTypeParam, types.ExprString(a), types.TypeString(t, bb.r.qualifier)))
			return
		}
		if !generic || m.m.form != "BindAtRef" {
			v, _ = bb.js(a, false)
		}
		args = append(args, v)
	}
	option := ""
	if options := call.Args[first:]; len(options) == 1 {
		option = bb.bindOption(options[0], at)
	}
	bb.write(method + strings.Join(append(args, transpile.Quote(option)), ", ") + ")")
}

// guard writes ConfirmLeave: b.guard(REF, captures, message), REF the
// condition's table entry. A message the translator cannot translate stops
// the block or the view: the server computes it, the browser could not.
func (bb *blockBuilder) guard(m *nestedMarker, call *ast.CallExpr, at parser.Position) {
	bb.allow("guard")
	message := call.Args[1]
	if bb.stop != nil || bb.typeParamStop(message) {
		return
	}
	js, err := transpile.Expr(bb.r.pkg.Fset, bb.r.pkg.Info, bb.r.pkg.Files, message, transpile.Sources(bb.r.f.sources))
	if err != nil {
		bb.fail(at, fmt.Sprintf(stopMarker, "ConfirmLeave with a message the browser cannot compute ("+errorsOf(err)[0].Error()+"): write the message from constants and parameters, or compute it in the resource"))
		return
	}
	if !bb.protect(js, message.Pos()) {
		return
	}
	bb.write("b.guard(" + transpile.Quote(m.refs[0]) + ", " + bb.captureList(m.js[0], call.Pos()) + ", " + bb.apply(js, message.Pos()) + ")")
}
