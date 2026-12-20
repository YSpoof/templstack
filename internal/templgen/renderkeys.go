package templgen

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"github.com/a-h/templ/parser/v2"
)

// Render keys (docs/urlstate.md): a key of URL state is a render key unless
// every use of its signal on the page is one the browser follows. A
// navigation that changes a render key renders the page again, as a fresh
// load of the address would show it, instead of setting the signal alone:
// the server writes the Query call as templstackref.RenderKey(Query(...)),
// whose binding then carries "render", and the page's view passes true to
// $.query (pagestate.go).
//
// The uses the browser follows: a marker (a text, an attribute, a toggle,
// Derived, Effect, Bind spread on an element), anything inside a block
// that builds, a function literal (a handler, an Effect's function: Set
// there is the handler's own change), and the signal itself given to a
// shard placement, which renders the shard again on the server whenever a
// signal argument changes, or to a component of the module whose own uses
// of the parameter are all followed (judged the same way, through the
// components it passes it on to). Any other use outside every block, in a
// {{ }} statement or a component's argument, reads it once: a Get, a
// method value (page.Get), an argument of a helper (offset(page)), a
// function literal called there (func() int { return page.Get() }() or a
// local f := func... called as f()) or given to a helper, which may call it
// (twice(f)), unless a component or a handler of package on keeps it for
// later, whose body runs during the render, as do the local literals it
// names, the signal given to a component the generator cannot read (another module, a
// method, a component value). So is a use of a value Derived from the key,
// and a read inside a block that stops, which only the server renders.

// renderKeySet is the warning for a Set of a render key: it writes the
// address and renders nothing. %[1]s is the signal, %[2]s its key, %[3]s
// the read the browser does not follow.
const renderKeySet = "%[1]s.Set changes URL state %[2]q, which this page reads where the browser does not follow it (%[3]s): the address changes but the page is not rendered again; link to the address instead (a link, a GET form or ui.Go render the page for it), or read %[1]s where the browser follows it"

// renderKeyBind is the warning for a field bound to a render key: typing
// writes the address and renders nothing. %[1]s is the signal, %[2]s its
// key, %[3]s the read the browser does not follow.
const renderKeyBind = "%[1]s is bound to a field, and URL state %[2]q is read where the browser does not follow it (%[3]s): typing changes the address but the page is not rendered again, so that read keeps the old value; read %[1]s where the browser follows it, or submit the field in a GET form (name=%[2]q), which renders the page again"

// renderKeySetUnread and renderKeyBindUnread are renderKeySet and
// renderKeyBind for a key that counts as read once only because its signal
// is given to a component the generator does not read: their advice is
// what the author can do there. unreadFormats maps each to its own.
const (
	renderKeySetUnread  = "%[1]s.Set changes URL state %[2]q, which counts as read where the browser does not follow it, %[1]s being %[3]s: the address changes but the page is not rendered again; give that component the values it shows, read from %[1]s in this page, instead of the signal, or link to the address (a link, a GET form or ui.Go render the page for it)"
	renderKeyBindUnread = "%[1]s is bound to a field, and URL state %[2]q counts as read where the browser does not follow it, %[1]s being %[3]s: typing changes the address but the page is not rendered again; give that component the values it shows, read from %[1]s in this page, instead of the signal, or submit the field in a GET form (name=%[2]q), which renders the page again"
)

var unreadFormats = map[string]string{renderKeySet: renderKeySetUnread, renderKeyBind: renderKeyBindUnread}

// stateArgument is the warning for a resource read outside every block
// whose argument reads state the address does not hold: nothing renders
// the read again when the state changes. %[1]s is the read, %[2]s the read
// of state in its arguments.
const stateArgument = "%[1]s takes %[2]s, which is state, outside every block: it is read once per render and never follows %[2]s; read %[1]s in the markup that shows it, or pass the signal to a component that reads it there"

// signalVar is a signal the analysis traces in a template: a key of URL
// state it declares (key set), a value Derived from traced signals (from),
// or a signal parameter of a component. read is its first use the browser
// does not follow, passes the components it is given to, blocks the
// candidates that read it. dependents are the Derived values of it.
type signalVar struct {
	key        string
	at         position
	read       string
	from       []*signalVar
	dependents []*signalVar
	passes     []passedTo
	blocks     []parser.Node
	// reason is the resolved first use the browser does not follow
	// (rewriter.renderReason); resolving guards a cycle.
	resolved, resolving, unread bool
	reason                      string
}

// passedTo is a component a signal is given to, as written (text): the
// function's name, other when it is of another package, and the
// parameter's index; unread for a component the generator cannot read (a
// method, a component value).
type passedTo struct {
	name, text    string
	other, unread bool
	index         int
}

// pendingWarn is a Set of, or a Bind to, a declared key, which warns once
// the key is known to be a render key.
type pendingWarn struct {
	v      *signalVar
	format string
	name   string
	at     Error
}

// renderKeyFile is what the analysis of a file leaves for the rewrite: its
// declared keys, the signal parameters of its templates by name, by index
// (nil for another parameter), and the warnings waiting on the keys.
type renderKeyFile struct {
	keys   []*signalVar
	params map[string][]*signalVar
	warns  []pendingWarn
}

// trace returns the analysis of the pass's file, made on first use.
func (p *implicitPass) trace() *renderKeyFile {
	if p.f.renderKeys == nil {
		p.f.renderKeys = &renderKeyFile{params: map[string][]*signalVar{}}
		p.vars = map[types.Object]*signalVar{}
	}
	return p.f.renderKeys
}

// self returns the package of the pass's file: that of its first
// function.
func (p *implicitPass) self() *types.Package {
	for _, d := range p.ast.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && p.info.Defs[fd.Name] != nil {
			return p.info.Defs[fd.Name].Pkg()
		}
	}
	return nil
}

// traceParams records the signal parameters of the template name.
func (p *implicitPass) traceParams(name string) {
	fd := findFunc([]*ast.File{p.ast}, name)
	if fd == nil {
		return
	}
	var params []*signalVar
	found := false
	for _, field := range fd.Type.Params.List {
		for _, id := range field.Names {
			var v *signalVar
			if obj := p.info.Defs[id]; obj != nil && isNamed(obj.Type(), rxPath, "Signal", "Computed") {
				v, found = &signalVar{}, true
				p.trace()
				p.vars[obj] = v
			}
			params = append(params, v)
		}
	}
	if found {
		p.trace().params[name] = params
	}
}

// statement records, for n, a {{ }} outside every block, the signals it
// declares, the uses of traced signals the browser does not follow, and
// warns at each resource read whose arguments read other state.
func (p *implicitPass) statement(n *parser.GoCode) {
	pos, ok := p.target(n.Expression)
	start, end, spanned := tokenSpan(n.Expression.Value)
	if p.inBlock > 0 || !ok || !spanned {
		return
	}
	from, to := pos+token.Pos(start), pos+token.Pos(end)
	ast.Inspect(p.ast, func(x ast.Node) bool {
		if x == nil || x.End() <= from || x.Pos() >= to {
			return false
		}
		if x.Pos() < from { // around the statement
			return true
		}
		p.declares(x)
		p.uses(x)
		p.resourceArguments(x)
		return false
	})
}

// declares records the variables that x, a statement (:= or var), declares
// with Query or QueryFlag and a constant key, or with Derived from traced
// signals.
func (p *implicitPass) declares(x ast.Node) {
	var names []*ast.Ident
	var values []ast.Expr
	switch x := x.(type) {
	case *ast.AssignStmt:
		if x.Tok != token.DEFINE {
			return
		}
		for _, lhs := range x.Lhs {
			names = append(names, identOf(lhs))
		}
		values = x.Rhs
	case *ast.DeclStmt:
		g, ok := x.Decl.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			return
		}
		for _, spec := range g.Specs {
			if vs, ok := spec.(*ast.ValueSpec); ok && len(vs.Names) == len(vs.Values) {
				names, values = append(names, vs.Names...), append(values, vs.Values...)
			}
		}
	}
	if len(names) != len(values) {
		return
	}
	for i, value := range values {
		obj := p.info.Defs[names[i]]
		if lit, ok := ast.Unparen(value).(*ast.FuncLit); ok && obj != nil {
			if p.lits == nil {
				p.lits = map[types.Object]*ast.FuncLit{}
			}
			p.lits[obj] = lit
		}
		call, ok := ast.Unparen(value).(*ast.CallExpr)
		if obj == nil || !ok {
			continue
		}
		switch rxCall(p.info, call) {
		case "Query", "QueryFlag":
			key := p.info.Types[call.Args[1]].Value
			if key == nil || key.Kind() != constant.String {
				continue
			}
			at, _ := p.f.sourcePosition(p.tf.Position(call.Pos()))
			v, t := &signalVar{key: constant.StringVal(key), at: at}, p.trace()
			t.keys = append(t.keys, v)
			p.vars[obj] = v
		case "Derived":
			v := &signalVar{from: p.traced(call)}
			for _, f := range v.from {
				f.dependents = append(f.dependents, v)
			}
			if len(v.from) > 0 {
				p.vars[obj] = v
			}
		}
	}
}

// traced returns the traced signals x names, once each, outside function
// literals, and those a call of each local literal it names (p.lits) may
// read (called): x may call it.
func (p *implicitPass) traced(x ast.Node) []*signalVar {
	var out []*signalVar
	p.collect(x, false, &out, map[*ast.FuncLit]bool{})
	return out
}

// called returns the traced signals a call of lit may read: those its body
// names, nested literals included, and those of the local literals it
// names.
func (p *implicitPass) called(lit *ast.FuncLit) []*signalVar {
	var out []*signalVar
	p.collect(lit.Body, true, &out, map[*ast.FuncLit]bool{lit: true})
	return out
}

// collect adds to out the traced signals x names, once each, inside
// function literals only when nested, and those of the body of each local
// literal it names, followed once (seen). A literal given to a call that
// keeps it for later (keeps), written or named, is not followed: the call
// does not run it.
func (p *implicitPass) collect(x ast.Node, nested bool, out *[]*signalVar, seen map[*ast.FuncLit]bool) {
	ast.Inspect(x, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return nested
		case *ast.CallExpr:
			if !p.keeps(n) {
				return true
			}
			p.collect(n.Fun, nested, out, seen)
			for _, arg := range n.Args {
				if p.litOf(arg) == nil {
					p.collect(arg, nested, out, seen)
				}
			}
			return false
		case *ast.Ident:
			obj := p.info.Uses[n]
			if v := p.vars[obj]; v != nil && !slices.Contains(*out, v) {
				*out = append(*out, v)
			}
			if lit := p.lits[obj]; lit != nil && !seen[lit] {
				seen[lit] = true
				p.collect(lit.Body, true, out, seen)
			}
		}
		return true
	})
}

// uses records the uses of traced signals in x, a statement or a
// component's call outside every block, that the browser does not follow:
// every one but inside a function literal or a marker, and the signal
// itself given to a component, which is judged by the component's own uses
// (passes).
func (p *implicitPass) uses(x ast.Node) {
	if len(p.vars) == 0 {
		return
	}
	ast.Inspect(x, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if _, marker := markers[rxCall(p.info, n)]; marker {
				return false
			}
			if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
				if v := p.vars[p.info.Uses[identOf(sel.X)]]; v != nil {
					p.read(v, types.ExprString(n))
					return false
				}
			}
			// A function literal called here runs during the render, and so
			// may one given to a helper: what its body uses, it uses once.
			for _, lit := range p.calledLits(n) {
				for _, v := range p.called(lit) {
					p.read(v, types.ExprString(n))
				}
			}
			if !isNamed(p.info.TypeOf(n), templPath, "Component") {
				return true
			}
			for i, arg := range n.Args {
				if v := p.vars[p.info.Uses[identOf(arg)]]; v != nil {
					p.pass(v, n, i)
				} else {
					p.uses(arg)
				}
			}
			return false
		case *ast.Ident:
			if v := p.vars[p.info.Uses[n]]; v != nil {
				p.read(v, n.Name)
			}
		}
		return true
	})
}

// calledLits returns the function literals the call n may run, each
// written or named by a local literal's variable (litOf): its callee and,
// unless n keeps them for later (keeps), its arguments.
func (p *implicitPass) calledLits(n *ast.CallExpr) []*ast.FuncLit {
	exprs := []ast.Expr{n.Fun}
	if !p.keeps(n) {
		exprs = append(exprs, n.Args...)
	}
	var lits []*ast.FuncLit
	for _, x := range exprs {
		if lit := p.litOf(x); lit != nil {
			lits = append(lits, lit)
		}
	}
	return lits
}

// keeps reports whether the call n keeps the function literals given to it
// for later instead of running them during the render: a component's call,
// or one of a function of package on (a handler).
func (p *implicitPass) keeps(n *ast.CallExpr) bool {
	fn := funcOf(p.info, n)
	return isNamed(p.info.TypeOf(n), templPath, "Component") || fn != nil && isOnFunc(fn)
}

// litOf returns the function literal x is, written or named by a local
// literal's variable (p.lits), or nil.
func (p *implicitPass) litOf(x ast.Expr) *ast.FuncLit {
	if lit, ok := ast.Unparen(x).(*ast.FuncLit); ok {
		return lit
	}
	return p.lits[p.info.Uses[identOf(x)]]
}

// read records text as v's first use the browser does not follow.
func (p *implicitPass) read(v *signalVar, text string) {
	if v.read == "" {
		v.read = text
	}
}

// pass records that v is given as argument i to the component call: a
// shard placement follows it; a function component of the module is
// judged by its parameter; any other is read once.
func (p *implicitPass) pass(v *signalVar, call *ast.CallExpr, i int) {
	fun, _, _ := genericFun(call.Fun)
	if sel, ok := ast.Unparen(fun).(*ast.SelectorExpr); ok {
		if s := p.info.Selections[sel]; s != nil && isNamed(s.Recv(), uiPath, "Shard0", "Shard1", "Shard2", "Shard3") {
			return
		}
	}
	fn, text := funcOf(p.info, call), types.ExprString(fun)
	if !isModuleComponentCall(p.info, call) || fn == nil || fn.Signature().Variadic() && i >= fn.Signature().Params().Len()-1 {
		v.passes = append(v.passes, passedTo{text: text, unread: true})
		return
	}
	v.passes = append(v.passes, passedTo{name: fn.Name(), text: text, other: fn.Pkg() != p.self(), index: i})
}

// boundAndSet records, for the template name once walked, each Set of a
// declared key, and each field bound to one, which warn once the key is a
// render key (renderKeyWarnings).
func (p *implicitPass) boundAndSet(name string) {
	fd := findFunc([]*ast.File{p.ast}, name)
	if fd == nil || len(p.vars) == 0 {
		return
	}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		at, t := p.f.errorAt(p.tf.Position(call.Pos()), ""), p.trace()
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && (sel.Sel.Name == "Set" || sel.Sel.Name == "SetOptimistic") {
			if v := p.vars[p.info.Uses[identOf(sel.X)]]; v != nil && v.key != "" {
				t.warns = append(t.warns, pendingWarn{v, renderKeySet, types.ExprString(sel.X), at})
			}
		}
		if name := rxCall(p.info, call); markers[name].kind == bindKind && len(call.Args) > 0 {
			if v := p.vars[p.info.Uses[identOf(call.Args[0])]]; v != nil && v.key != "" {
				t.warns = append(t.warns, pendingWarn{v, renderKeyBind, types.ExprString(call.Args[0]), at})
			}
		}
		return true
	})
}

// blockUses records, once the file's templates were walked, the traced
// signals each candidate for a block reads outside function literals: a
// block that stops renders them once.
func (p *implicitPass) blockUses() {
	for n := range p.f.candidates {
		if s := structureStatement(p.f, p.tf, p.ast, n); s != nil && len(p.vars) > 0 {
			for _, v := range p.traced(s) {
				v.blocks = append(v.blocks, n)
			}
		}
	}
}

// resourceArguments warns at each resource read in x, a statement outside
// every block, whose arguments read state other than a traced key or a
// value Derived from one, outside function literals and markers.
func (p *implicitPass) resourceArguments(x ast.Node) {
	ast.Inspect(x, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if _, marker := markers[rxCall(p.info, n)]; marker {
				return false
			}
			if !resourceGet(p.info, n) {
				return true
			}
			for _, arg := range n.Args[1:] {
				if read := p.localRead(arg); read != "" {
					p.warns = append(p.warns, p.f.errorAt(p.tf.Position(n.Pos()), fmt.Sprintf(stateArgument, types.ExprString(n), read)))
					return false
				}
			}
		}
		return true
	})
}

// localRead returns the first read of state in x that is not a read of a
// declared key or a value Derived from one, a render key once read there:
// a method call of state, as stateRead finds it, or "".
func (p *implicitPass) localRead(x ast.Expr) string {
	read := ""
	ast.Inspect(x, func(n ast.Node) bool {
		if read != "" {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if _, marker := markers[rxCall(p.info, n)]; marker {
				return false
			}
			if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
				if v := p.vars[p.info.Uses[identOf(sel.X)]]; v != nil && (v.key != "" || v.from != nil) {
					return false
				}
				if p.isLocalState(sel) || p.isLocalState(sel.X) {
					read = types.ExprString(n)
				}
			}
		}
		return read == ""
	})
	return read
}
