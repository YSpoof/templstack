package templgen

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/yspoof/templstack/internal/transpile"
)

// Function values as component arguments (transpile.FuncValue): a
// component's parameter of a function type, link func(page int) string,
// takes a function of the module named by itself, a function literal, or a
// parameter of the component around the call passed on. The caller passes
// the translated function applied to its captures,
//
//	b.component(k0, (5n), (() => { const pageLink = (page) => { ... }; return pageLink; })())
//
// and the component's form calls its parameter as a local, link(p). The
// translator binds such captures (code x, and n for an integer of another
// type than int) only under BrowserLocals, where every capture is a value of
// the browser's own render: a function value never crosses the wire. So the
// builder translates under BrowserLocals and keeps the translation only
// when every capture of code x or n is a local of the render; otherwise it
// translates again without the option, whose refusal stops the block or
// view: a block's captures, a view's parameters and handles, and the
// expressions of markers are written by the server.

// funcArgument returns the JavaScript of a, given to a component's
// parameter of a function type, or stops the builder.
func (bb *blockBuilder) funcArgument(a ast.Expr) string {
	if bb.stop != nil {
		return "undefined"
	}
	js, err := bb.localTranslation(func(options ...transpile.Option) (transpile.JS, error) {
		return transpile.FuncValue(bb.r.pkg.Fset, bb.r.pkg.Info, bb.r.pkg.Files, a, options...)
	}, a.Pos())
	if err != nil {
		bb.translationStop(err, a, exprStop+"%s")
		return "undefined"
	}
	bb.allow("funcArg")
	return bb.apply(js, a.Pos())
}

// localTranslation runs translate under BrowserLocals and returns its
// translation when every capture of code x or n is a local of the render,
// read at pos; else the translation without the option, which refuses such
// a capture.
func (bb *blockBuilder) localTranslation(translate func(options ...transpile.Option) (transpile.JS, error), pos token.Pos) (transpile.JS, error) {
	sources := transpile.Sources(bb.r.f.sources)
	js, err := translate(sources, transpile.BrowserLocals)
	if err != nil || bb.boundLocally(js, pos) {
		return js, err
	}
	return translate(sources)
}

// boundLocally reports whether every capture of js of code x or n, read at
// pos, is a local of the render.
func (bb *blockBuilder) boundLocally(js transpile.JS, pos token.Pos) bool {
	for i := range js.Captures {
		if c := js.Codes[i]; c != 'x' && c != 'n' {
			continue
		}
		if _, ok := bb.locals[bb.captureKeyOf(js, i, pos).root]; !ok {
			return false
		}
	}
	return true
}

// isFuncType reports whether t is a function type.
func isFuncType(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Signature)
	return ok
}
