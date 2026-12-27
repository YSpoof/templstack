package templgen

import (
	"go/ast"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// The rows of a for loop of a block's body (blockjs.go): what a row starts
// with, its key, and whether a match by position may move its focus.

// componentKeyRef returns the JavaScript of the reference of the function
// that gives the text of key, the key attribute of the element the
// component of h, of the file of owner, starts with, for the component's
// arguments.
func (bb *blockBuilder) componentKeyRef(owner *rewriter, h *parser.HTMLTemplate, key parser.Attribute, at parser.Position) string {
	return bb.componentFunc(owner.qualified(templateName(h))+"#key", owner, h, at, keyBody(h, key))
}

// rowKey returns a function that gives the JavaScript of the key of a row
// of body: the key attribute of the element the row starts with, or of the
// element the component the row calls starts with; nil when the row has no
// key. It is called inside the row, where its variables are declared.
func (bb *blockBuilder) rowKey(body []parser.Node) func() string {
	if key := rowKeyAttr(rowElement(body)); key != nil {
		return func() string { return bb.keyText(key) }
	}
	call, ok := rowNode(body).(*parser.TemplElementExpression)
	if !ok {
		return nil
	}
	return bb.callKey(bb.r.callAt(call.Expression), calledName(call), call.Expression.Range.From)
}

// callKey is rowKey for a row that starts with call, of the component written
// name, at at.
func (bb *blockBuilder) callKey(call *ast.CallExpr, name string, at parser.Position) func() string {
	var keyRef func() string
	if owner, h := bb.r.templateOf(call); h != nil {
		key := rowKeyAttr(rowElement(h.Children))
		if key == nil {
			return nil
		}
		keyRef = func() string { return bb.componentKeyRef(owner, h, key, at) }
	} else if f := bb.r.foreignOf(call, "#key", bb.page); f != nil {
		keyRef = func() string { return bb.foreignRef(f, name, at) }
	} else {
		return nil
	}
	return func() string {
		args := []string{keyRef()}
		products := len(bb.products)
		for i, a := range call.Args {
			args = append(args, bb.argument(a, bb.r.paramType(call, i)))
		}
		bb.products = bb.products[:products] // writeCall wraps them in the Go
		return "b.component(" + strings.Join(args, ", ") + ")"
	}
}

// rowNode returns the node a row of a for loop starts with after its
// declarations and Go comments, which write nothing, or nil.
func rowNode(body []parser.Node) parser.Node {
	for _, n := range stripEnds(body) {
		switch n.(type) {
		case *parser.GoCode, *parser.GoComment:
			continue
		}
		return n
	}
	return nil
}

// rowElement returns the element a row of a for loop starts with, or nil.
func rowElement(body []parser.Node) *parser.Element {
	el, _ := rowNode(body).(*parser.Element)
	return el
}

// rowKeyAttr returns the attribute that keys row (browser/keep.js keyOf):
// data-templstack-key, else id; nil when it has neither.
func rowKeyAttr(row *parser.Element) parser.Attribute {
	if row == nil {
		return nil
	}
	for _, name := range []string{"data-templstack-key", "id"} {
		for _, a := range row.Attributes {
			switch a := a.(type) {
			case *parser.ConstantAttribute:
				if strings.EqualFold(a.Key.String(), name) {
					return a
				}
			case *parser.ExpressionAttribute:
				if strings.EqualFold(a.Key.String(), name) {
					return a
				}
			}
		}
	}
	return nil
}

// keyText returns the JavaScript of the text of the key attribute a of a
// row, as the browser reads it from the element (keep.js keyOf).
func (bb *blockBuilder) keyText(a parser.Attribute) string {
	if c, ok := a.(*parser.ConstantAttribute); ok {
		return transpile.Quote(attrValue(c.Value))
	}
	e := a.(*parser.ExpressionAttribute).Expression
	expr := bb.expr(e)
	value, _ := bb.js(expr, false)
	return bb.text(e, expr, value)
}

// focusable reports whether the row holds a form field, a button or a
// two-way binding, whose typed text or focus a match by position may move.
func (r *rewriter) focusable(row parser.Node) bool {
	return r.anyNode([]parser.Node{row}, false, func(r *rewriter, n parser.Node) bool {
		el, ok := n.(*parser.Element)
		if !ok {
			return false
		}
		switch strings.ToLower(el.Name) {
		case "input", "select", "textarea", "button":
			return true
		}
		for _, a := range el.Attributes {
			if s, ok := a.(*parser.SpreadAttributes); ok {
				if m := r.nested[r.callAt(s.Expression)]; m != nil && m.m.kind == bindKind {
					return true
				}
			}
		}
		return false
	})
}
