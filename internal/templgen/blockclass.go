package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// class={ items } of a block's body or a page's view. templ writes the
// items as a Go []any and the attribute as templ.CSSClasses of it, always,
// also when empty: a string is one name, a []string a name per element,
// templ.KV(name, on) a name with its flag, templ.Classes(...) its items in
// place. The last flag of a name wins; each name on is written once, at its
// first place. The browser writes the same with b.cls over [name, on]
// pairs (browser/blockRender.js), which returns the whole attribute:
//
//	o += b.cls([[v_a, true], ...v_list.map((n) => [n, true]), [\"on\", v_flag]]);
//
// Any other item stops the block, named with what to write instead: templ
// writes other types otherwise (a named string type as
// --templ-css-class-unknown-type, a map by its sorted keys, a CSS
// component with a <style> before the element).

// classAttribute writes class={ ... }, a of the attribute named key.
func (bb *blockBuilder) classAttribute(key string, a *parser.ExpressionAttribute) {
	if key != "class" {
		bb.fail(a.Range.From, fmt.Sprintf(stopClass, key))
		return
	}
	items, ok := bb.r.classItems(a.Expression)
	if !ok {
		bb.fail(a.Range.From, "has a class={ ... } the generator cannot find in templ's code")
		return
	}
	bb.allow("classExpr")
	var pairs []string
	for _, item := range items {
		if !bb.classPairs(item, &pairs) {
			return
		}
	}
	bb.write("b.cls([" + strings.Join(pairs, ", ") + "])")
}

// classPairs appends the JavaScript of the [name, on] pairs of the class
// item to pairs, or stops the builder and returns false.
func (bb *blockBuilder) classPairs(item ast.Expr, pairs *[]string) bool {
	info := bb.r.pkg.Info
	t := types.Unalias(info.TypeOf(item))
	if call, ok := ast.Unparen(item).(*ast.CallExpr); ok {
		switch templCall(info, call) {
		case "KV":
			if !isClassKV(t) || len(call.Args) != 2 { // templ.KV(pair()) has one
				break
			}
			name, _ := bb.js(call.Args[0], true)
			on, _ := bb.js(call.Args[1], true)
			*pairs = append(*pairs, "["+name+", "+on+"]")
			return bb.stop == nil
		case "Classes":
			if call.Ellipsis.IsValid() {
				break
			}
			for _, arg := range call.Args {
				if !bb.classPairs(arg, pairs) {
					return false
				}
			}
			return true
		}
	}
	switch {
	case types.Identical(t, types.Typ[types.String]):
		name, _ := bb.js(item, true)
		*pairs = append(*pairs, "["+name+", true]")
		return bb.stop == nil
	case types.Identical(t, types.NewSlice(types.Typ[types.String])):
		names, _ := bb.js(item, true)
		*pairs = append(*pairs, "..."+names+".map((n) => [n, true])")
		return bb.stop == nil
	}
	text := types.ExprString(item)
	why := "write a string, a []string, templ.KV(string, bool) or templ.Classes of those, each in the list"
	switch u := t.Underlying().(type) {
	case *types.Basic:
		if u.Info()&types.IsString != 0 {
			why = "templ writes it as --templ-css-class-unknown-type; convert it, string(" + text + ")"
		}
	case *types.Map:
		why = "write templ.KV(name, on) per class"
	}
	if isNamed(t, templPath, "ConstantCSSClass", "ComponentCSSClass", "CSSClass") {
		why = "use a class of the stylesheet"
	}
	bb.failGo(item.Pos(), fmt.Sprintf(stopClassItem, text, types.TypeString(t, (*types.Package).Name), why))
	return false
}

// templCall returns the name of the function of package templ that call
// calls, or "".
func templCall(info *types.Info, call *ast.CallExpr) string {
	if fn := funcOf(info, call); fn != nil && isFuncOf(fn, templPath) {
		return fn.Name()
	}
	return ""
}

// isClassKV reports whether t is templ.KeyValue[string, bool], the item
// templ.CSSClasses writes with its flag.
func isClassKV(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || !isNamed(named, templPath, "KeyValue") || named.TypeArgs().Len() != 2 {
		return false
	}
	return types.Identical(named.TypeArgs().At(0), types.Typ[types.String]) && types.Identical(named.TypeArgs().At(1), types.Typ[types.Bool])
}

// classItems returns the items of the class expression e, the elements of
// the []any templ wrote around it, none for an empty one, and whether it
// found them.
func (r *rewriter) classItems(e parser.Expression) ([]ast.Expr, bool) {
	if _, _, ok := tokenSpan(e.Value); !ok {
		return nil, true
	}
	firsts := r.exprsAt(e)
	var items []ast.Expr
	ast.Inspect(r.ast, func(n ast.Node) bool {
		if lit, ok := n.(*ast.CompositeLit); ok && len(lit.Elts) > 0 && slices.Contains(firsts, lit.Elts[0]) {
			items = lit.Elts
		}
		return items == nil
	})
	return items, items != nil
}
