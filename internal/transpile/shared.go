package transpile

import (
	"errors"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Shared handler functions: a template may set a local variable once to a
// function literal, `choose := func() { ... }`, and use it from several
// handlers of its component, by calling it or by giving it as the handler
// (Handler). Its body is translated into each handler that reaches it, at
// the handler's own level, under the handler's rules; its captures are the
// handler's. Package functions (funcs.go) keep their own state: a shared
// body is not "inside a package function".

// sharedState is the translator state for shared functions.
type sharedState struct {
	shared      []*types.Var // the shared functions whose bodies are being translated, outermost first
	byName      *ast.Ident   // the name given as the handler (Handler), or nil
	sharedDefs  []string     // a definition per shared function reached, at the start of the root literal's body
	sharedDone  map[*types.Var]bool
	sharedDecls map[*types.Var]sharedDecl
	waitMemo    map[*types.Var]bool
	runMemo     map[*types.Var]bool
}

// sharedDecl is what the package's syntax says about a function variable.
type sharedDecl struct {
	lit      *ast.FuncLit   // nil when it is not declared with one name and one function literal inside a function
	again    token.Pos      // an assignment of it after its declaration
	addr     token.Pos      // a & of it
	assigned []*ast.FuncLit // the function literals assigned to it after its declaration
}

const sharesOnly = "; a handler shares only a function variable set once to a function literal of its component"

// Handler translates a handler given by name, as in on.Click(choose): the
// shared function's literal, translated as if written in place of use. Any
// other name is rejected at use. It takes the options of Expr.
func Handler(fset *token.FileSet, info *types.Info, files []*ast.File, use *ast.Ident, options ...Option) (JS, error) {
	if info == nil || use == nil {
		return JS{}, errors.Join(&Error{Msg: "an expression without type information" + notSupported})
	}
	v, ok := info.Uses[use].(*types.Var)
	if !ok {
		// A package function, a constant: what Expr says of the name.
		return Expr(fset, info, files, use, options...)
	}
	return translate(func(whole map[*types.Var]bool) (*translator, string) {
		t := newTranslator(fset, info, files, use, whole, options)
		if !isFunc(v.Type()) || v.IsField() {
			t.reject(use.Pos(), "identifier "+use.Name)
			return t, ""
		}
		lit, ok := t.sharedLit(use, v, true)
		if !ok {
			return t, ""
		}
		t.root, t.start, t.end = lit, lit.Pos(), lit.End()
		t.byName, t.callPos = use, use.Pos()
		body := t.expr(lit)
		t.checkOrder(lit)
		return t, body
	})
}

// SharedLiteral returns the function literal that use, a variable declared
// with one name and one function literal inside a function, is set to, or
// nil. It does not check that the variable keeps that value: Handler and
// Expr do.
func SharedLiteral(info *types.Info, files []*ast.File, use *ast.Ident) *ast.FuncLit {
	v, ok := info.Uses[use].(*types.Var)
	if !ok || !isFunc(v.Type()) {
		return nil
	}
	t := &translator{info: info, files: files}
	return t.sharedDecl(v).lit
}

// bodyName is the function whose body is being translated, innermost
// first: a package function, a shared function, or the shared function
// given as the handler; "" at the root expression.
func (t *translator) bodyName() string {
	switch {
	case len(t.chain) > 0:
		return t.goName(t.chain[len(t.chain)-1])
	case len(t.shared) > 0:
		return t.shared[len(t.shared)-1].Name()
	case t.byName != nil:
		return t.byName.Name
	}
	return ""
}

// sharing reports a shared body: one called, or the one given as the
// handler.
func (t *translator) sharing() bool { return len(t.shared) > 0 || t.byName != nil }

// failAt is fail for an error whose At is another place than pos.
func (t *translator) failAt(pos, at token.Pos, msg string) {
	t.fail(pos, msg)
	t.errs[len(t.errs)-1].(*Error).At = at
}

// handlerRoot reports a root that may use a shared function: a function
// literal without a result, as a handler, a trigger or an Effect function.
func (t *translator) handlerRoot() bool {
	lit, ok := ast.Unparen(t.root).(*ast.FuncLit)
	return ok && t.typeOf(lit).(*types.Signature).Results().Len() == 0
}

// sharedLit resolves v, named by id, to its shared literal, or rejects it.
// handler is false in a root that may not use one.
func (t *translator) sharedLit(id *ast.Ident, v *types.Var, handler bool) (*ast.FuncLit, bool) {
	d := t.sharedDecl(v)
	name := v.Name()
	_, named := types.Unalias(v.Type()).(*types.Named)
	switch {
	case t.recursive(v):
		t.reject(id.Pos(), "recursive function variable "+name+", which calls itself directly or through another function,")
	case d.lit == nil:
		t.rejectType(id.Pos(), "capturing "+name+" of type ", v.Type())
		if handler {
			t.errs[len(t.errs)-1].(*Error).Msg += sharesOnly
		}
	case !handler:
		t.fail(id.Pos(), name+" is a shared handler function: only handlers may use it; a reactive value may call a package function instead")
	case named:
		// A method of the type could change the variable without = or &.
		t.reject(id.Pos(), "sharing function variable "+name+" of the named type "+types.TypeString(v.Type(), nil))
		t.errs[len(t.errs)-1].(*Error).Msg += "; declare it with := and a function literal"
	case t.typeOf(d.lit).(*types.Signature).Variadic():
		t.reject(id.Pos(), "calling variadic function "+name)
	case d.again.IsValid():
		t.failAt(id.Pos(), d.again, "sharing function variable "+name+", which is assigned again,"+notSupported)
	case d.addr.IsValid():
		t.failAt(id.Pos(), d.addr, "sharing function variable "+name+", whose address is taken,"+notSupported)
	default:
		return d.lit, true
	}
	return nil, false
}

// sharedDecl finds the declaration of v and, once per variable, every
// assignment of it and every & of it in the outermost function that holds
// the declaration.
func (t *translator) sharedDecl(v *types.Var) sharedDecl {
	if d, ok := t.sharedDecls[v]; ok {
		return d
	}
	if t.sharedDecls == nil {
		t.sharedDecls = map[*types.Var]sharedDecl{}
	}
	var d sharedDecl
	path := t.pathTo(v.Pos())
	var outer ast.Node
	for _, n := range path {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			if outer == nil {
				outer = n
			}
		}
	}
	if len(path) >= 2 && outer != nil {
		d.lit = declaredLiteral(path[len(path)-2], path[len(path)-1])
	}
	if outer != nil {
		d.again, d.addr, d.assigned = t.changes(outer, v)
	}
	t.sharedDecls[v] = d
	return d
}

// declaredLiteral returns the function literal parent sets id to when it
// declares id alone: `id := func...` or `var id = func...`.
func declaredLiteral(parent, id ast.Node) *ast.FuncLit {
	var lhs []*ast.Ident
	var rhs []ast.Expr
	switch p := parent.(type) {
	case *ast.AssignStmt:
		if p.Tok != token.DEFINE {
			return nil
		}
		for _, e := range p.Lhs {
			i, _ := e.(*ast.Ident)
			lhs = append(lhs, i)
		}
		rhs = p.Rhs
	case *ast.ValueSpec:
		lhs, rhs = p.Names, p.Values
	}
	if len(lhs) != 1 || len(rhs) != 1 || lhs[0] != id {
		return nil
	}
	lit, _ := ast.Unparen(rhs[0]).(*ast.FuncLit)
	return lit
}

// pathTo returns the nodes from a file down to the identifier at pos.
func (t *translator) pathTo(pos token.Pos) []ast.Node {
	for _, f := range t.files {
		if pos < f.FileStart || pos >= f.FileEnd {
			continue
		}
		var stack, found []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			switch {
			case n == nil:
				stack = stack[:len(stack)-1]
				return true
			case found != nil || !within(pos, n):
				return false
			}
			stack = append(stack, n)
			if id, ok := n.(*ast.Ident); ok && id.Pos() == pos {
				found = append([]ast.Node(nil), stack...)
			}
			return true
		})
		return found
	}
	return nil
}

// changes returns the first assignment of v after its declaration and the
// first & of v in fn, or invalid positions: `v = ...`, `v, x = ...`,
// `v, x := ...` redeclaring it, and `for _, v = range ...`, also inside a
// function literal; and the function literals assigned to v.
func (t *translator) changes(fn ast.Node, v *types.Var) (again, addr token.Pos, assigned []*ast.FuncLit) {
	names := func(list ...ast.Expr) bool {
		for _, e := range list {
			if id, ok := ast.Unparen(e).(*ast.Ident); ok && t.info.Uses[id] == v {
				return true
			}
		}
		return false
	}
	ast.Inspect(fn, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if !again.IsValid() && names(n.Lhs...) {
				again = n.Pos()
			}
			for i, lhs := range n.Lhs {
				if len(n.Lhs) != len(n.Rhs) || !names(lhs) {
					continue
				}
				if lit, ok := ast.Unparen(n.Rhs[i]).(*ast.FuncLit); ok {
					assigned = append(assigned, lit)
				}
			}
		case *ast.RangeStmt:
			if !again.IsValid() && n.Tok == token.ASSIGN && names(n.Key, n.Value) {
				again = n.Pos()
			}
		case *ast.UnaryExpr:
			if !addr.IsValid() && n.Op == token.AND && names(n.X) {
				addr = n.Pos()
			}
		}
		return true
	})
	return again, addr, assigned
}

// recursive reports whether a function literal declared for v or assigned
// to it calls v, directly or through the literals of other function
// variables. Only a variable assigned again can, and that is refused too;
// this names the reason.
func (t *translator) recursive(v *types.Var) bool {
	seen := map[*types.Var]bool{}
	var reaches func(w *types.Var) bool
	reaches = func(w *types.Var) bool {
		if seen[w] {
			return false
		}
		seen[w] = true
		d := t.sharedDecl(w)
		found := false
		for _, lit := range append([]*ast.FuncLit{d.lit}, d.assigned...) {
			if lit == nil {
				continue
			}
			ast.Inspect(lit.Body, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok && !found {
					if id, ok := ast.Unparen(c.Fun).(*ast.Ident); ok {
						if u, ok := t.info.Uses[id].(*types.Var); ok && isFunc(u.Type()) {
							found = u == v || reaches(u)
						}
					}
				}
				return !found
			})
		}
		return found
	}
	return reaches(v)
}

// sharedValue rejects a function variable declared outside the expression
// that is used other than by a call.
func (t *translator) sharedValue(id *ast.Ident, v *types.Var) string {
	if _, ok := t.sharedLit(id, v, t.handlerRoot()); ok {
		t.reject(id.Pos(), "using shared function "+id.Name+" except to call it")
	}
	return ""
}

// sharedCall translates a call of a shared function: its definition goes to
// the start of the root literal's body, once, and a call of one that waits
// is awaited.
func (t *translator) sharedCall(c *ast.CallExpr, id *ast.Ident, v *types.Var) string {
	lit, ok := t.sharedLit(id, v, t.handlerRoot())
	if !ok {
		return ""
	}
	name, sig := v.Name(), t.typeOf(lit).(*types.Signature)
	before := len(t.errs)
	for p := range sig.Params().Variables() {
		switch {
		case isEvent(p.Type()):
			t.fail(c.Pos(), "calling "+name+", which takes an Event: give it to the handler as on.KeyDown("+name+"), or pass it what it reads, as e.Value()")
		case !kindOf(p.Type()).value():
			t.reject(c.Pos(), "parameter "+p.Name()+" of "+name+" of type "+typeName(p.Type()))
		}
	}
	switch r := sig.Results(); {
	case r.Len() > 1:
		t.reject(c.Pos(), "calling "+name+", which returns more than one result,")
	case r.Len() == 1 && r.At(0).Name() != "":
		t.reject(c.Pos(), "calling "+name+", which has a named result,")
	case r.Len() == 1 && !kindOf(r.At(0).Type()).value():
		t.reject(c.Pos(), "result of "+name+" of type "+typeName(r.At(0).Type()))
	}
	waits := t.sharedWaits(v)
	if t.literals > 1 && waits {
		t.reject(c.Pos(), "calling "+name+", which waits for a procedure call, a stream, ui.CopyText or a resource read, in a nested function literal")
	}
	if t.literals > 1 && t.sharedRun(v) {
		t.reject(c.Pos(), "calling "+name+", which sets an optimistic value, in a nested function literal")
	}
	if len(t.errs) > before {
		return ""
	}
	t.defineShared(id, v, lit, waits)
	js := t.name(v) + "(" + t.args(c.Args) + ")"
	if waits {
		t.async = true
		return "(await " + js + ")"
	}
	return js
}

// defineShared translates the body of the shared function v once per
// expression, at the level of the root literal's body, in the scope of its
// literal, and adds its definition.
func (t *translator) defineShared(use *ast.Ident, v *types.Var, lit *ast.FuncLit, waits bool) {
	if t.sharedDone[v] {
		return
	}
	if t.sharedDone == nil {
		t.sharedDone = map[*types.Var]bool{}
	}
	t.sharedDone[v] = true
	slot := len(t.sharedDefs)
	t.sharedDefs = append(t.sharedDefs, "")
	start, end, callPos, literals := t.start, t.end, t.callPos, t.literals
	if t.bodyName() == "" {
		t.callPos = use.Pos()
	}
	t.start, t.end, t.literals = lit.Pos(), lit.End(), 1
	t.shared = append(t.shared, v)
	var params []string
	for _, field := range lit.Type.Params.List {
		if len(field.Names) == 0 {
			params = append(params, t.fresh("_"))
		}
		for _, id := range field.Names {
			params = append(params, t.declare(id))
		}
	}
	body := t.block(lit.Body.List)
	t.checkOrder(lit)
	t.shared = t.shared[:len(t.shared)-1]
	t.start, t.end, t.callPos, t.literals = start, end, callPos, literals
	async := ""
	if waits {
		async = "async "
	}
	t.sharedDefs[slot] = "const " + t.name(v) + " = " + async + "(" + strings.Join(params, ", ") + ") => " + body + ";"
}

// withShared puts the definitions of the shared functions reached at the
// start of body, the root literal's body.
func (t *translator) withShared(body string) string {
	if len(t.sharedDefs) == 0 {
		return body
	}
	defs := strings.Join(t.sharedDefs, " ")
	if body == "{}" {
		return "{ " + defs + " }"
	}
	return "{ " + defs + " " + strings.TrimPrefix(body, "{ ")
}

// sharedCallee returns the shared function n calls when n is a call of a
// function variable declared outside scope with a function literal, or nil.
func (t *translator) sharedCallee(n ast.Node, scope ast.Node) *types.Var {
	c, ok := n.(*ast.CallExpr)
	if !ok {
		return nil
	}
	id, ok := ast.Unparen(c.Fun).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := t.info.Uses[id].(*types.Var)
	if !ok || !isFunc(v.Type()) || within(v.Pos(), scope) || t.sharedDecl(v).lit == nil {
		return nil
	}
	return v
}

// sharedWaits reports whether the shared function v waits: its literal
// calls a procedure, reads a stream, or calls a shared function that waits.
// It is decided from the syntax, so it is known before v is defined.
func (t *translator) sharedWaits(v *types.Var) bool {
	if t.waitMemo == nil {
		t.waitMemo = map[*types.Var]bool{}
	}
	return t.reaches(v, t.waitMemo, t.waitsHere)
}

// sharedRun reports whether the shared function v sets an optimistic
// value, itself or through a shared function it calls.
func (t *translator) sharedRun(v *types.Var) bool {
	if t.runMemo == nil {
		t.runMemo = map[*types.Var]bool{}
	}
	return t.reaches(v, t.runMemo, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return false
		}
		sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
		return ok && t.isSetOptimistic(sel)
	})
}

// reaches reports whether the literal of v holds a node for which direct
// holds, or a call of a shared function that reaches one. In progress
// counts as "no", as for panickingFunc.
func (t *translator) reaches(v *types.Var, memo map[*types.Var]bool, direct func(ast.Node) bool) bool {
	if r, ok := memo[v]; ok {
		return r
	}
	memo[v] = false
	lit := t.sharedDecl(v).lit
	if lit == nil {
		return false
	}
	found := false
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if callee := t.sharedCallee(n, lit); !found && callee != nil {
			found = t.reaches(callee, memo, direct)
		}
		found = found || n != nil && direct(n)
		return !found
	})
	memo[v] = found
	return found
}

// sameAtUse checks, in a shared body, that the first name of goExpr, a
// capture written at the handler, names want there too: the captures are
// written where the handler is. A name declared again between the shared
// function and the handler would pass another variable.
func (t *translator) sameAtUse(pos token.Pos, goExpr string, want types.Object) bool {
	if !t.sharing() {
		return true
	}
	scope, at := t.useScope()
	if scope == nil {
		t.fail(pos, "the scope of this handler is unknown, so "+goExpr+" cannot be checked there"+notSupported)
		return false
	}
	first, _, qualified := strings.Cut(goExpr, ".")
	_, got := scope.LookupParent(first, at)
	same := got == want
	if p, ok := got.(*types.PkgName); ok && qualified {
		same = p.Imported() == want.Pkg()
	}
	if !same {
		t.fail(pos, first+" names another variable at this handler; rename one of them")
	}
	return same
}

// useScope returns the scope where a handler's captures are written and
// the position to look names up at: the scope around the root literal, or
// around the name given as the handler; nil when the type information has
// no scopes.
func (t *translator) useScope() (*types.Scope, token.Pos) {
	if t.byName != nil {
		path := t.pathTo(t.byName.Pos())
		for i := len(path) - 1; i >= 0; i-- {
			n := path[i]
			switch f := n.(type) {
			case *ast.FuncLit:
				n = f.Type
			case *ast.FuncDecl:
				n = f.Type
			}
			if s := t.info.Scopes[n]; s != nil {
				return s, t.byName.Pos()
			}
		}
		return nil, token.NoPos
	}
	lit := ast.Unparen(t.root).(*ast.FuncLit)
	// The literal's own parameters and locals are declared after its
	// position, so the lookup passes them by.
	return t.info.Scopes[lit.Type], lit.Pos()
}
