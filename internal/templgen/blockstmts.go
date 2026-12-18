package templgen

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Statements of a block's body or a page's view: the Go of a {{ }} other
// than one declaration, translated by transpile.Statements to a function
// of its captures that returns the final values of the locals it declares
// or assigns (Out):
//
//	let v_y;
//	[v_x, v_y] = ((c0, v_x) => { ...; return [v_x, v_y]; })(c0, v_x);
//
// A statement writes only locals of the template: those it declares, and
// those declared before it at template level in the same component and,
// in a block, inside the block (owns). Its locals are the builder's, as a
// declaration's, scoped as Go scopes them: a statement inside a loop's
// body or a branch writes the JavaScript block of that body.

// statements writes list, the statements of the {{ }} at at, or stops the
// builder with the translator's message at the statement's position.
func (bb *blockBuilder) statements(at parser.Position, list []ast.Stmt) {
	if len(list) == 0 {
		bb.fail(at, "has a {{ }} statement the generator cannot find in templ's code")
		return
	}
	bb.allow("statement")
	bb.run(list, stopStatement)
}

// run writes list, statements translated by translateStmts with its stop
// in format, and their results (assign); false when it stops the builder.
func (bb *blockBuilder) run(list []ast.Stmt, format string) bool {
	js, ok := bb.translateStmts(list, format)
	if ok {
		bb.assign(js, list[0].Pos())
	}
	return ok
}

// initializer writes init, the initial statement of an if or a switch,
// inside the JavaScript block the caller opened around the node, which
// scopes its locals as Go does; false when it stops the builder.
func (bb *blockBuilder) initializer(init ast.Stmt) bool {
	bb.allow("initializer")
	return bb.run([]ast.Stmt{init}, stopInit)
}

// translateStmts translates list through transpile.Statements, protecting
// its floating-point products as js does, or stops the builder with the
// translator's message in format.
func (bb *blockBuilder) translateStmts(list []ast.Stmt, format string) (transpile.JS, bool) {
	if bb.stop != nil {
		return transpile.JS{}, false
	}
	r := bb.r
	js, err := transpile.Statements(r.pkg.Fset, r.pkg.Info, r.pkg.Files, list, bb.owns, transpile.Sources(r.f.sources))
	if err != nil {
		bb.translationStop(err, list[0], format)
		return js, false
	}
	return js, bb.protect(js, list[0].Pos())
}

// assign writes the call of js, translated statements read at pos, whose
// results go to the locals of its Out, declaring with let those not
// declared yet.
func (bb *blockBuilder) assign(js transpile.JS, pos token.Pos) {
	var fresh []string
	for _, v := range js.Out {
		if _, ok := bb.locals[v]; !ok {
			fresh = append(fresh, bb.local(v))
		}
	}
	if len(fresh) > 0 {
		bb.line("let " + strings.Join(fresh, ", ") + ";")
	}
	if len(js.Out) > 0 {
		bb.line(bb.assignment(js, pos) + ";")
	}
}

// assignment returns the JavaScript expression that assigns the results
// of the call of js, translated statements read at pos, to the locals of
// its Out, which the builder declared.
func (bb *blockBuilder) assignment(js transpile.JS, pos token.Pos) string {
	names := make([]string, len(js.Out))
	for i, v := range js.Out {
		names[i] = bb.locals[v]
	}
	return "[" + strings.Join(names, ", ") + "] = " + bb.apply(js, pos)
}

// owns reports whether a statement of the builder may write v, declared
// before it: a local of the template that the builder declared, at
// template level, in its component, block or view.
func (bb *blockBuilder) owns(v *types.Var) bool {
	_, ok := bb.locals[v]
	return ok && v.Kind() == types.LocalVar
}

// binding returns the keyword of the declaration of obj in JavaScript:
// let when a statement assigns it after its declaration, else const.
func (bb *blockBuilder) binding(obj types.Object) string {
	if bb.r.written()[obj] {
		return "let "
	}
	return "const "
}

// written returns the variables the file's Go assigns after declaring
// them: by =, op= or ++ and --.
func (r *rewriter) written() map[types.Object]bool {
	if r.writes != nil {
		return r.writes
	}
	r.writes = map[types.Object]bool{}
	ast.Inspect(r.ast, func(n ast.Node) bool {
		var targets []ast.Expr
		switch n := n.(type) {
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				targets = n.Lhs
			}
		case *ast.IncDecStmt:
			targets = []ast.Expr{n.X}
		}
		for _, t := range targets {
			if obj := r.pkg.Info.Uses[identOf(t)]; obj != nil {
				r.writes[obj] = true
			}
		}
		return true
	})
	return r.writes
}

// translationStop stops the builder with the translator's first message
// about n, an expression or statements, in format (exprStop, stopStatement).
func (bb *blockBuilder) translationStop(err error, n ast.Node, format string) {
	if what, at := bb.requestStop(n); what != "" {
		bb.failGo(at, what)
		return
	}
	e := errorsOf(err)[0]
	msg, pos := e.Error(), n.Pos()
	if te, ok := errors.AsType[*transpile.Error](e); ok {
		if te.Pos.IsValid() {
			pos = te.Pos
		}
		if te.At.IsValid() {
			msg += " (at " + bb.r.where(te.At) + ")"
		}
	}
	class := ""
	if bb.all != nil {
		// A statement the browser cannot run is classed by its stop (stmt,
		// initStmt, forLoop), whatever its expressions read.
		switch x := outermostAt(n, pos); x.(type) {
		case ast.Stmt, *ast.ValueSpec:
			if x.Pos() != pos {
				class = exprClass(bb.r.pkg.Info, x)
			}
		default:
			class = exprClass(bb.r.pkg.Info, x)
		}
	}
	bb.failAs(pos, fmt.Sprintf(format, msg), class)
}
