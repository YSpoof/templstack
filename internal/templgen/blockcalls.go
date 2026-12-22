package templgen

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Declarations, component calls and rows of a block's body (blockjs.go).

// declaration writes {{ x := expr }}, or {{ x := F(...) }} of a function
// of package rx that declares: State, LiveState, Derived, Ref, and in a
// page's view Query, QueryFlag, LocalStorage, SessionStorage, Memory and
// Snapshot, and the Use of a storage signal's handle (storedhandle.go).
// A function of package rx that computes a value (valueHelpers) declares
// nothing: its x is a plain value, as any expression's. Any other {{ }} is
// statements (blockstmts.go).
func (bb *blockBuilder) declaration(n *parser.GoCode) {
	list := bb.r.goStatements(n)
	if bb.all != nil {
		// The variables a stopped statement defines are declared still, so
		// that their reads stop nothing more.
		defer func() {
			for _, s := range list {
				bb.declared(s)
			}
		}()
	}
	var a *ast.AssignStmt
	if len(list) == 1 {
		a, _ = list[0].(*ast.AssignStmt)
	}
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 || bb.r.pkg.Info.Defs[identOf(a.Lhs[0])] == nil {
		bb.statements(n.Expression.Range.From, list)
		return
	}
	obj := bb.r.pkg.Info.Defs[identOf(a.Lhs[0])]
	if h := bb.r.storedUse(a.Rhs[0]); h != nil {
		bb.storedDeclaration(obj, h, ast.Unparen(a.Rhs[0]).(*ast.CallExpr), n.Expression.Range.From)
		return
	}
	if h := bb.r.stateUse(a.Rhs[0]); h != nil {
		bb.stateDeclaration(obj, h, ast.Unparen(a.Rhs[0]).(*ast.CallExpr), n.Expression.Range.From)
		return
	}
	name := rxCall(bb.r.pkg.Info, a.Rhs[0])
	if slices.Contains(valueHelpers, name) {
		name = ""
	}
	switch name {
	case "":
		bb.allow("declaration")
		if t := obj.Type(); bb.r.isComponent(t) || isAttributes(t) {
			bb.line(bb.binding(obj) + bb.local(obj) + " = " + bb.argument(a.Rhs[0], t) + ";")
			if isAttributes(t) && bb.carries(a.Rhs[0]) {
				bb.carry(obj)
			}
			return
		}
		value, _ := bb.js(a.Rhs[0], true)
		bb.line(bb.binding(obj) + bb.local(obj) + " = " + value + ";")
	case "State", "LiveState":
		if bb.c.shard {
			bb.fail(n.Expression.Range.From, stopShardState)
			return
		}
		if bb.page && bb.component == "" && bb.depth == 0 {
			bb.allow("pageState")
		} else {
			bb.allow("state")
		}
		call := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		initial, _ := bb.js(call.Args[1], true)
		typ := signalType(bb.r.pkg.Info.TypeOf(call))
		bb.line("const " + bb.local(obj) + " = $.seed(b.state(" + transpile.Quote(typ) + ", " + initial + "), " + bb.r.seedMark(call) + ");")
	case "Derived":
		bb.derivedDeclaration(obj, ast.Unparen(a.Rhs[0]).(*ast.CallExpr), n.Expression.Range.From)
	case "Ref":
		bb.refDeclaration(obj, n.Expression.Range.From)
	case "Query", "QueryFlag", "LocalStorage", "SessionStorage", "Memory", "Snapshot":
		if !bb.page {
			bb.fail(n.Expression.Range.From, fmt.Sprintf(stopDeclaredBlock, name))
			return
		}
		if stateKinds[name] != "" && (bb.loops > 0 || bb.inner > 0) {
			bb.fail(n.Expression.Range.From, fmt.Sprintf(stopDeclaredRepeated, name, name))
			return
		}
		value := bb.pageSignal(name, ast.Unparen(a.Rhs[0]).(*ast.CallExpr))
		bb.line("const " + bb.local(obj) + " = " + value + ";")
	default:
		bb.fail(n.Expression.Range.From, fmt.Sprintf(stopDeclared, name))
	}
}

// valueHelpers are the functions of package rx that compute a value from
// their arguments, which the browser computes as the server does: a {{ }}
// that calls one declares a plain value.
var valueHelpers = []string{"If", "Format", "Append", "With", "Without", "ParseInt", "ParseDecimal"}

// declared declares each variable s defines that the builder has not.
func (bb *blockBuilder) declared(s ast.Stmt) {
	if s == nil {
		return
	}
	ast.Inspect(s, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if obj := bb.r.pkg.Info.Defs[id]; obj != nil && bb.locals[obj] == "" {
				bb.local(obj)
			}
		}
		return true
	})
}

// goStatement returns the first statement templ copied from the {{ }} of
// n, or nil.
func (r *rewriter) goStatement(n *parser.GoCode) ast.Stmt {
	if list := r.goStatements(n); len(list) > 0 {
		return list[0]
	}
	return nil
}

// goStatements returns the statements templ copied from the {{ }} of n, in
// order: those of the generated Go within the span of its code.
func (r *rewriter) goStatements(n *parser.GoCode) []ast.Stmt {
	pos, ok := r.target(n.Expression)
	start, end, spanned := tokenSpan(n.Expression.Value)
	if !ok || !spanned {
		return nil
	}
	from, to := pos+token.Pos(start), pos+token.Pos(end)
	var found []ast.Stmt
	ast.Inspect(r.ast, func(x ast.Node) bool {
		if x == nil || x.End() <= from || x.Pos() >= to {
			return false
		}
		if s, ok := x.(ast.Stmt); ok && x.Pos() >= from && x.End() <= to {
			found = append(found, s)
			return false
		}
		return true
	})
	return found
}

// call writes @component(args), a marker written as @Text(...) or
// @Effect(...), ui.Head, a shard's placement, ui.NotFound, templ.Raw, or a
// component value.
func (bb *blockBuilder) call(n *parser.TemplElementExpression) {
	at, name := n.Expression.Range.From, calledName(n)
	expr := bb.expr(n.Expression)
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if call != nil && (bb.headCall(n, call) || bb.islandCall(n, call)) {
		return
	}
	children := n.Children
	if len(children) > 0 && !bb.r.templateCall(call) {
		bb.fail(at, fmt.Sprintf(stopChildren, name))
		if bb.all == nil {
			return
		}
		// The children are the caller's, in its scope: their stops count.
		bb.lazily(func() { bb.nodes(children, nil, false) })
		children = nil
	}
	if call == nil {
		bb.varyComponent(expr, func() { bb.renderValue(expr) })
		return
	}
	if m := bb.r.nested[call]; m != nil {
		bb.marker("", m, call, at)
		return
	}
	fun, _, _ := genericFun(call.Fun)
	info := bb.r.pkg.Info
	if f, ok := fun.(*ast.SelectorExpr); ok {
		if s := info.Selections[f]; s != nil {
			switch {
			case isShard(s.Recv()):
				bb.fail(at, stopShard)
			case isNamed(s.Recv(), uiPath, "Form"):
				bb.fail(at, stopFormSpread)
			default:
				bb.fail(at, stopComponent)
			}
			return
		}
		fn, _ := info.Uses[f.Sel].(*types.Func)
		if fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == uiPath {
			switch fn.Name() {
			case "NotFound":
				bb.notFound(call, at)
			case "Fail", "Redirect", "Moved":
				bb.fail(at, fmt.Sprintf(stopDecision, fn.Name()))
			default:
				bb.fail(at, uiStop(fn.Name()))
			}
			return
		}
		if isTemplRaw(fn) {
			bb.raw(call, at)
			return
		}
	}
	if stop := cmp.Or(bb.r.pf.passwordStops[call], bb.r.pf.pathStops[call]); stop != "" {
		bb.fail(at, stop) // passwords.go, helperpaths.go
		return
	}
	switch ref, takes, ok := bb.callee(call, name, at); {
	case ok:
		bb.writeCall(ref, call, n.Children, takes)
	case bb.all != nil:
		// The arguments and the children of a call that stops are the
		// caller's, in its scope: their stops count, as the components
		// they call.
		bb.writeCall("", call, children, true)
	}
}

// calledName returns the name n calls, as written: what stands before its
// arguments.
func calledName(n *parser.TemplElementExpression) string {
	name, _, _ := strings.Cut(strings.TrimSpace(n.Expression.Value), "(")
	return name
}

// callee returns the reference of the form of the component of the module
// that call calls, written name at at, and whether the form takes
// children; false when the call stops the builder.
func (bb *blockBuilder) callee(call *ast.CallExpr, name string, at parser.Position) (string, bool, bool) {
	fun, _, _ := genericFun(call.Fun)
	info := bb.r.pkg.Info
	switch f := fun.(type) {
	case *ast.SelectorExpr:
		fn, _ := info.Uses[f.Sel].(*types.Func)
		if isFuncOf(fn, templPath) && fn.Name() == "GetChildren" {
			bb.fail(at, stopGetChildren)
			return "", false, false
		}
		return bb.callForeign(name, fn, call, at)
	case *ast.Ident:
		fn, ok := info.Uses[f].(*types.Func)
		switch {
		case !ok:
			bb.fail(at, stopComponent)
		case fn.Pkg() != bb.r.pkg.Types: // of a package imported with a dot
			return bb.callForeign(name, fn, call, at)
		default:
			owner, h := bb.r.owner(f)
			if h == nil {
				bb.fail(at, fmt.Sprintf(stopGoComponent, name))
				break
			}
			return bb.callComponent(owner, h, at)
		}
	default:
		bb.fail(at, stopComponent)
	}
	return "", false, false
}

// callComponent returns the reference of the form of the component whose
// template is h, of the file of owner, and whether it takes children; false
// when the call stops the builder.
func (bb *blockBuilder) callComponent(owner *rewriter, h *parser.HTMLTemplate, at parser.Position) (string, bool, bool) {
	name := templateName(h)
	switch {
	case slices.Contains(bb.r.pf.building, owner.qualified(name)):
		bb.fail(at, fmt.Sprintf(stopRecursive, name))
		bb.cycle = true
		return "", false, false
	case !bb.page && owner.hasCandidate(h.Children):
		// A page's view writes the component's blocks by reference.
		bb.fail(at, fmt.Sprintf(stopNested, name))
		return "", false, false
	case bb.c.shard && owner.declaresState(h.Children):
		// Checked at every call: the component's form is built outside a
		// shard.
		bb.fail(at, stopShardState)
		return "", false, false
	}
	return bb.componentRef(owner, h, at), owner.rendersChildren(h.Children), true
}

// writeCall writes the call of the component whose form ref is, with the
// arguments of call, and when its form takes children, the call's
// children (blockchildren.go), varied as the server varies it
// (varyComponent).
func (bb *blockBuilder) writeCall(ref string, call *ast.CallExpr, children []parser.Node, takes bool) {
	bb.allow("component")
	args := []string{ref}
	for i, a := range call.Args {
		args = append(args, bb.argument(a, bb.r.paramType(call, i)))
	}
	// The call site's scope holds the component's slots apart from those
	// of another call of it beside this one.
	bb.varyComponent(call, func() {
		bb.scoped(bb.scope("c"), func() {
			if takes {
				bb.writeChildrenCall(args, children, bb.r.componentVaries(call))
				return
			}
			bb.skipChildren(call, children)
			bb.write("b.component(" + strings.Join(args, ", ") + ")")
		})
	})
}

// argument returns the JavaScript of a, an argument of a component's call.
// A procedure or a resource named as an argument is passed as the handle,
// a capture of the block (or a local of the component being built), which
// the component calls in its handlers and reads with Get, Pending or
// Failed; for a parameter of type param, a templ.Component as a component
// value, attributes as attribute text (blockspread.go) and nil for a
// *string as null; any other argument is translated.
func (bb *blockBuilder) argument(a ast.Expr, param types.Type) string {
	if name, ok := bb.passedOn(a); ok {
		return name
	}
	id := identOf(a)
	obj, _ := bb.r.pkg.Info.Uses[id].(*types.Var)
	switch {
	case handleType(obj) != "":
		return bb.captureVar(obj, id)
	case isFuncType(param) && !bb.r.isComponent(param):
		return bb.funcArgument(a) // funcargs.go
	case bb.r.isComponent(param):
		return bb.componentValue(a)
	case bb.r.componentStruct(param):
		return bb.structArgument(a, param) // structargs.go
	case isNamed(param, templPath, "Attributes") && isNil(bb.r.pkg.Info, a):
		bb.allow("attrsArg")
		return `("")` // a nil map, which templ spreads as nothing
	case isOptionalString(param) && isNil(bb.r.pkg.Info, a):
		return "null" // an optional string that is nil
	case isAttributes(param):
		return bb.attributesArgument(a)
	}
	v, _ := bb.js(a, true)
	return v
}

// paramType returns the type of the parameter of the function call calls
// that its argument i is passed to, or nil.
func (r *rewriter) paramType(call *ast.CallExpr, i int) types.Type {
	sig, ok := r.pkg.Info.TypeOf(call.Fun).Underlying().(*types.Signature)
	if !ok || sig.Params().Len() == 0 {
		return nil
	}
	if last := sig.Params().Len() - 1; i >= last && sig.Variadic() {
		return sig.Params().At(last).Type().(*types.Slice).Elem()
	}
	if i >= sig.Params().Len() {
		return nil
	}
	return sig.Params().At(i).Type()
}

// handleType returns the type descriptor of v when it holds a procedure, a
// stream, a resource, a form or a shard, else "".
func handleType(v *types.Var) string {
	if v == nil {
		return ""
	}
	switch typ := transpile.Descriptor(v.Type()); typ {
	case "p", "q", "F", "h":
		return typ
	}
	return ""
}

// componentRef returns the JavaScript of the reference of the form of the
// component whose template is h, of the file of owner (componentFunc).
func (bb *blockBuilder) componentRef(owner *rewriter, h *parser.HTMLTemplate, at parser.Position) string {
	return bb.componentFunc(owner.qualified(templateName(h)), owner, h, at, componentBody(owner, h))
}

// componentBody builds the body of the form of the component whose
// template is h, of the file of owner.
func componentBody(owner *rewriter, h *parser.HTMLTemplate) func(cb *blockBuilder) string {
	return func(cb *blockBuilder) string {
		cb.state = owner.holdsState(h.Children)
		cb.nodes(h.Children, nil, true)
		cb.flush()
		return "{\nlet o = \"\";\n" + cb.out.String() + "return o;\n}"
	}
}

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
	at := call.Expression.Range.From
	var keyRef func() string
	if owner, h := bb.r.calledTemplate(call); h != nil {
		key := rowKeyAttr(rowElement(h.Children))
		if key == nil {
			return nil
		}
		keyRef = func() string { return bb.componentKeyRef(owner, h, key, at) }
	} else if f := bb.r.foreignCall(call, "#key", bb.page); f != nil {
		keyRef = func() string { return bb.foreignRef(f, calledName(call), at) }
	} else {
		return nil
	}
	return func() string {
		args := []string{keyRef()}
		// callComponent wraps the arguments' products in the Go already.
		c := ast.Unparen(bb.expr(call.Expression)).(*ast.CallExpr)
		for i, a := range c.Args {
			if param := bb.r.paramType(c, i); bb.r.isComponent(param) || isAttributes(param) || isOptionalString(param) {
				args = append(args, bb.argument(a, param))
				continue
			}
			v, _ := bb.js(a, false)
			args = append(args, v)
		}
		return "b.component(" + strings.Join(args, ", ") + ")"
	}
}

// owner returns the template of the package that name refers to and the
// rewriter of its file, or nil when name refers to no template of the
// package.
func (r *rewriter) owner(name *ast.Ident) (*rewriter, *parser.HTMLTemplate) {
	o := r.pf.owners[name.Name]
	if fn, ok := r.pkg.Info.Uses[name].(*types.Func); !ok || fn.Pkg() != r.pkg.Types || o == nil {
		return nil, nil
	}
	for _, n := range o.f.t.Nodes {
		if t, ok := n.(*parser.HTMLTemplate); ok && templateName(t) == name.Name {
			return o, t
		}
	}
	return nil, nil
}

// calledTemplate returns the template that n calls and the rewriter of its
// file, or nil for a marker or anything else.
func (r *rewriter) calledTemplate(n *parser.TemplElementExpression) (*rewriter, *parser.HTMLTemplate) {
	call := r.callAt(n.Expression)
	if call == nil || r.nested[call] != nil {
		return nil, nil
	}
	fun, _, _ := genericFun(call.Fun)
	if id, ok := fun.(*ast.Ident); ok {
		return r.owner(id)
	}
	return nil, nil
}

// anyNode reports whether match holds for a node among nodes, of the file
// of r, or below; with follow, also in the templates of the components they
// call, each entered once. match is given the rewriter of the node's file.
func (r *rewriter) anyNode(nodes []parser.Node, follow bool, match func(r *rewriter, n parser.Node) bool) bool {
	found := false
	entered := map[*parser.HTMLTemplate]bool{}
	var walk func(r *rewriter, nodes []parser.Node)
	walk = func(r *rewriter, nodes []parser.Node) {
		for _, n := range nodes {
			if found = found || match(r, n); found {
				return
			}
			if call, ok := n.(*parser.TemplElementExpression); ok && follow {
				if owner, h := r.calledTemplate(call); h != nil && !entered[h] {
					entered[h] = true
					walk(owner, h.Children)
				}
			}
			forBodies(n, nil, func(nodes []parser.Node, _ parser.Node, _ bool) { walk(r, nodes) })
		}
	}
	walk(r, nodes)
	return found
}

// hasCandidate reports whether a candidate for a block stands among nodes or
// below.
func (r *rewriter) hasCandidate(nodes []parser.Node) bool {
	return r.anyNode(nodes, false, func(r *rewriter, n parser.Node) bool { return r.f.candidates[n] != nil })
}

// declaresState reports whether {{ x := State(ctx, v) }} or {{ r :=
// Ref(ctx) }} stands among nodes or below, also in the components they
// call, of other packages too.
func (r *rewriter) declaresState(nodes []parser.Node) bool {
	return r.anyNode(nodes, true, func(r *rewriter, n parser.Node) bool {
		if call, ok := n.(*parser.TemplElementExpression); ok {
			f := r.foreignCall(call, "", false)
			return f != nil && f.state
		}
		gc, ok := n.(*parser.GoCode)
		if !ok {
			return false
		}
		a, ok := r.goStatement(gc).(*ast.AssignStmt)
		// A Ref takes an identity as State does, and follows its rules.
		return ok && len(a.Rhs) == 1 && (isStateCall(rxCall(r.pkg.Info, a.Rhs[0])) || rxCall(r.pkg.Info, a.Rhs[0]) == "Ref")
	})
}

// holdsState reports whether a State or a Ref may run among nodes or
// below: declared there (declaresState), or in what they are given
// (rendersGiven). A function that holds state names its scopes (blockjs.go
// scope).
func (r *rewriter) holdsState(nodes []parser.Node) bool {
	return r.declaresState(nodes) || r.rendersGiven(nodes)
}

// rendersGiven reports whether children or a component value are rendered
// among nodes or below, also in the components they call, of other
// packages too (componentForm.given): their state is declared unseen, by
// the caller's template or the value's, whatever the caller gives.
func (r *rewriter) rendersGiven(nodes []parser.Node) bool {
	return r.anyNode(nodes, true, func(r *rewriter, n parser.Node) bool {
		switch n := n.(type) {
		case *parser.ChildrenExpression:
			return true
		case *parser.TemplElementExpression:
			if r.callAt(n.Expression) == nil {
				return true
			}
			f := r.foreignCall(n, "", false)
			return f != nil && f.given
		}
		return false
	})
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
// row.
func (bb *blockBuilder) keyText(a parser.Attribute) string {
	if c, ok := a.(*parser.ConstantAttribute); ok {
		return transpile.Quote(c.Value)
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

// productEdits returns the edits that wrap each floating-point product of
// js in a conversion to its own type in the generated Go (value.go
// wrapped), or false when a type cannot be named there.
func (r *rewriter) productEdits(js transpile.JS) ([]edit, bool) {
	inserts, bad := r.productInserts(js)
	edits := make([]edit, len(inserts))
	for i, in := range inserts {
		edits[i] = edit{in.at, in.at, in.text}
	}
	return edits, bad == nil
}
