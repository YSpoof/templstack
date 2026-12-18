package templgen

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// The aria-* states and properties the template writes with no value. WAI-ARIA
// reads an empty one as its default, false or undefined, so a control marked
// aria-disabled that way is announced as usable. The warnings only say it:
// the attribute builds. They read the template as written, before the types
// of its Go are known, so templ.Attributes written in place are read: a
// literal spread or passed to a component, whose aria-* key has a constant
// bool or an expression that is a bool by its operator (!, a comparison, &&
// or ||) as value; templ writes the bare name for true and nothing for
// false. A value the template does not build there (a variable, a function's
// result) and a literal's value of unknown type (a variable, a call) are not
// read.

// isAria reports whether name is an aria-* attribute name.
func isAria(name string) bool { return strings.HasPrefix(strings.ToLower(name), "aria-") }

// warn adds a warning at the template position at.
func (f *file) warn(at parser.Position, msg string) {
	f.warns = append(f.warns, Error{File: f.templPath, Line: int(at.Line) + 1, Column: int(at.Col) + 1, Msg: msg})
}

// ariaState reports an aria-* attribute written name?={ ... }: templ writes
// it with no value when the condition holds.
func (f *file) ariaState(key parser.AttributeKey) {
	if k, ok := key.(parser.ConstantAttributeKey); ok && isAria(k.Name) {
		f.warn(k.NameRange.From, k.Name+"?={ ... } writes "+k.Name+" with no value, which assistive technology reads as false: write "+k.Name+"={ strconv.FormatBool(...) }")
	}
}

// ariaBare reports an aria-* attribute written bare.
func (f *file) ariaBare(key parser.AttributeKey) {
	if k, ok := key.(parser.ConstantAttributeKey); ok && isAria(k.Name) {
		f.warn(k.NameRange.From, k.Name+" is written with no value, which assistive technology reads as false: write "+k.Name+`="true"`)
	}
}

// ariaAttributes reports the aria-* keys of the templ.Attributes literals in
// e, the Go of a spread or of a component call, whose value templ writes
// bare or not at all.
func (f *file) ariaAttributes(e parser.Expression) {
	fset := token.NewFileSet()
	x, err := goparser.ParseExprFrom(fset, "", e.Value, 0)
	if err != nil {
		return
	}
	ast.Inspect(x, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok || !isTemplAttributes(lit.Type) {
			return true
		}
		for _, elt := range lit.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				f.ariaEntry(e, fset.Position(kv.Key.Pos()).Offset, kv)
			}
		}
		return true
	})
}

// isTemplAttributes reports whether t is the type templ.Attributes as
// written.
func isTemplAttributes(t ast.Expr) bool {
	sel, ok := t.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Attributes" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "templ"
}

// ariaEntry reports the entry kv of an attributes literal in e, whose key
// starts at offset of e's Go.
func (f *file) ariaEntry(e parser.Expression, offset int, kv *ast.KeyValueExpr) {
	key, ok := kv.Key.(*ast.BasicLit)
	if !ok || key.Kind != token.STRING {
		return
	}
	name, err := strconv.Unquote(key.Value)
	if err != nil || !isAria(name) {
		return
	}
	value := boolSource(kv.Value)
	var msg string
	switch value {
	case "true":
		msg = key.Value + ": true writes " + name + " with no value, which assistive technology reads as false: write " + key.Value + `: "true"`
	case "false":
		msg = key.Value + ": false writes no " + name + ", which assistive technology reads as unset: write " + key.Value + `: "false"`
	case "":
		return
	default:
		msg = key.Value + ": " + value + " writes " + name + " with no value when it holds and no " + name + " when it does not, which assistive technology reads as false: write " + key.Value + ": strconv.FormatBool(" + value + ")"
	}
	f.warn(shifted(e.Range.From, e.Value, offset), msg)
}

// boolSource returns the source of x when it is a bool by what is written:
// true and false, !, a comparison, && and ||; "" otherwise.
func boolSource(x ast.Expr) string {
	switch x := ast.Unparen(x).(type) {
	case *ast.Ident:
		if x.Name == "true" || x.Name == "false" {
			return x.Name
		}
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			return types.ExprString(x)
		}
	case *ast.BinaryExpr:
		switch x.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return types.ExprString(x)
		}
	}
	return ""
}

// shifted returns where offset of text is, text starting at from.
func shifted(from parser.Position, text string, offset int) parser.Position {
	before := text[:offset]
	if i := strings.LastIndexByte(before, '\n'); i >= 0 {
		return parser.Position{Index: from.Index + int64(offset), Line: from.Line + uint32(strings.Count(before, "\n")), Col: uint32(offset - i - 1)}
	}
	return parser.Position{Index: from.Index + int64(offset), Line: from.Line, Col: from.Col + uint32(offset)}
}
