package templgen

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/yspoof/templstack/internal/transpile"
)

// Constants of the build target in what the generator folds itself
// (transpile.TargetConstant): the text the builder writes for a marker's
// names and options, a spread's keys, a shard's name and words, a storage
// handle's key and initial value holds the value of the machine that
// generates, where the server's Go holds that of its own target. Whoever
// writes the value of a constant into the browser's code asks here first,
// so an author sees the translator's message everywhere, but for its advice:
// at each of these sites the generator refuses a variable.
//
// Outside a block and a view the options and names of a handler or a toggle
// stay the server's Go, which writes its own value (options.go): there such a
// constant stands, as in a value that reads no state. Where that Go would hold
// a constant's value, it holds the expression (keep.go), or the generator
// refuses the constant (statekeys.go keyTargets); of the path of a password
// input it holds the value, and the form's values are withheld (passwords.go
// targetPath).

// targetConstant returns the translator's message when x, a constant
// expression of the package of site, depends on the build target, or "".
func (r *rewriter) targetConstant(site declSite, x ast.Expr) string {
	return transpile.TargetConstant(r.pkg.Fset, site.info, site.files, x, transpile.Sources(r.f.sources))
}

// targetConstantOnly is targetConstant for x, what the message calls it, where
// only a constant can stand: the message does not send the author to a
// variable, as the translator's does.
func (r *rewriter) targetConstantOnly(site declSite, x ast.Expr, what string) string {
	return strings.Replace(r.targetConstant(site, x), "read it from a variable, whose value the server sends",
		"write "+what+" that is the same on every target", 1)
}

// everyTarget stops the builder at the first of the constants xs, of the
// template's package, that depends on the build target, where only a constant
// can stand.
func (bb *blockBuilder) everyTarget(xs ...ast.Expr) {
	for _, x := range xs {
		if msg := bb.r.targetConstantOnly(declSite{bb.r.pkg.Info, bb.r.pkg.Files}, x, "a constant"); msg != "" {
			bb.failGo(x.Pos(), exprStop+msg)
			return
		}
	}
}

// everyTargetOf is everyTarget for constants of a declaration in the package
// of site that the template uses at use: the stop stands there and names the
// constant's place.
func (bb *blockBuilder) everyTargetOf(use token.Pos, site declSite, xs ...ast.Expr) {
	for _, x := range xs {
		if msg := bb.r.targetConstantOnly(site, x, "a constant"); msg != "" {
			bb.failGo(use, exprStop+msg+" (at "+bb.r.where(x.Pos())+")")
			return
		}
	}
}

// eventTarget is everyTarget for the name of the server event or the custom
// event ev, a constant or a variable of the package (eventName).
func (bb *blockBuilder) eventTarget(ev ast.Expr) {
	v, ok := bb.r.pkg.Info.Uses[identOf(ev)].(*types.Var)
	if !ok {
		bb.everyTarget(ev)
		return
	}
	bb.everyTargetOf(ev.Pos(), declSite{bb.r.pkg.Info, bb.r.pkg.Files}, bb.r.declaredNameExpr(v, 1, "NewEvent"))
}

// heldTarget is everyTarget for the name of the shard of the package that key
// is, a capture of type t read at use, for which heldShard writes the name.
func (bb *blockBuilder) heldTarget(key captureKey, t types.Type, use token.Pos) {
	v, ok := key.root.(*types.Var)
	if !ok || !isShard(t) {
		return
	}
	if name := bb.r.declaredNameExpr(v, 2, "NewShard0", "NewShard1", "NewShard2", "NewShard3"); name != nil {
		bb.everyTargetOf(use, declSite{bb.r.pkg.Info, bb.r.pkg.Files}, name)
	}
}

// shardTarget is everyTarget for the shard v, placed at use: the name its
// declaration gives it and the durations of its options, which shardWords
// writes.
func (bb *blockBuilder) shardTarget(v *types.Var, use token.Pos) {
	site, v := bb.r.declaring(v)
	if v == nil {
		return
	}
	call := site.declaredCall(v)
	if call == nil || len(call.Args) < 2 {
		return
	}
	written := []ast.Expr{call.Args[0]}
	for _, o := range call.Args[2:] {
		if opt, ok := ast.Unparen(o).(*ast.CallExpr); ok && !isFuncCall(site.info, opt, uiPath, "Live") { // live is a word alone
			written = append(written, opt.Args...)
		}
	}
	bb.everyTargetOf(use, site, written...)
}
