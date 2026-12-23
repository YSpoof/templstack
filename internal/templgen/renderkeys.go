package templgen

import (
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
// and a read inside a block that stops, which only the server renders. A
// Peek is no use at all: its author reads the value once on purpose; it
// stands only in a statement outside every block or in a function literal
// (refusePeeks). The same trace judges each State a template declares in a
// statement outside every block: one with a use the browser does not
// follow is never kept across a render key's change (statekeys.go).

// keyUse is a use of a traced signal the browser does not follow, for
// -explain: text as written (page.Get(), or why for a block that stops or a
// component the generator does not read), what it is ("a read in a
// statement", "the seed of State shown"; "" when text says it), where it
// stands, and advice, what the author can do so that a change of the key
// renders nothing, "" for none.
type keyUse struct {
	text, what, advice string
	at                 Error
}

// seedAdvice is the advice for a read in the seed of a State; %s is that
// read with Peek. unreadAdvice is that for a component the generator does
// not read.
const (
	seedAdvice   = "when an Effect keeps that State current, seed it with %s, which the browser does not follow, and a change of the key renders nothing; or seed it with a constant and show a Derived that chooses between the kept value and the live one"
	unreadAdvice = "the generator does not read that component, so the key counts as read there; a component of this package that reads it in markup is followed, and a change of the key renders nothing"
)

// seedWord starts what a State's seed is (keyUse.what).
const seedWord = "the seed of "

// inStatement is what a statement's own reads are (keyUse.what).
const inStatement = "a read in a statement"

// signalVar is a signal the analysis traces in a template: a key of URL
// state it writes (key set) in the template named template, declared in a
// statement or written where it is used (a component's or a helper's
// argument, a method's receiver), a State it declares (state set,
// statekeys.go), a value Derived from traced signals (from those but
// States; state set when it is Derived from States alone), or a signal
// parameter of a component (param set); name is its variable, "" for a
// key written where it is used; handle is the handle whose Use declares
// the key (storedHandle.handle), "" for a direct call.
// read is its first use the browser does not follow, passes the
// components it is given to, blocks the candidates that read it.
// dependents are the Derived values of it.
type signalVar struct {
	key, name, template, handle string
	at                          position
	state, param                bool
	read                        *keyUse
	from                        []*signalVar
	dependents                  []*signalVar
	passes                      []passedTo
	blocks                      []parser.Node
	// framed tells a use the browser follows that a layout's frame counts
	// all the same, blockPasses the components it is given to inside a
	// block (layoutframe.go).
	framed      bool
	blockPasses []passedTo
	// use is the resolved first use the browser does not follow
	// (rewriter.renderReason), nil when every use is followed; resolving
	// guards a cycle.
	resolved, resolving bool
	use                 *keyUse
}

// passedTo is a component a signal is given to, as written (text), at the
// call: the function's name, other when it is of another package, and the
// parameter's index; unread for a component the generator cannot read (a
// method, a component value).
type passedTo struct {
	name, text    string
	other, unread bool
	index         int
	at            Error
}

// keyWrite is a write of v, a key or a signal parameter
// (renderkeywrite.go).
type keyWrite struct {
	v     *signalVar
	write RenderKeyWrite
}

// renderKeyFile is what the analysis of a file leaves for the rewrite: its
// keys in source order, also by their Query or QueryFlag call, its
// declared States, the signal parameters of its templates by name, by
// index (nil for another parameter), and the writes of keys;
// and, for the walk itself, its statements outside every block
// (refusePeeks).
type renderKeyFile struct {
	keys   []*signalVar
	calls  map[*ast.CallExpr]*signalVar
	states []*signalVar
	params map[string][]*signalVar
	writes []keyWrite
	// statements are those outside every block, where Peek is for.
	statements map[ast.Node]bool
}

// trace returns the analysis of the pass's file, made on first use.
func (p *implicitPass) trace() *renderKeyFile {
	if p.f.renderKeys == nil {
		p.f.renderKeys = &renderKeyFile{calls: map[*ast.CallExpr]*signalVar{}, params: map[string][]*signalVar{}}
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

// traceParams records the signal parameters of the template name, and the
// keys it writes (traceKeys).
func (p *implicitPass) traceParams(name string) {
	fd := findFunc([]*ast.File{p.ast}, name)
	if fd == nil {
		return
	}
	p.traceKeys(fd)
	var params []*signalVar
	found := false
	for _, field := range fd.Type.Params.List {
		for _, id := range field.Names {
			var v *signalVar
			if obj := p.info.Defs[id]; obj != nil && isNamed(obj.Type(), rxPath, "Signal", "Computed") {
				v, found = &signalVar{name: id.Name, template: name, param: true}, true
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

// traceKeys records each key of URL state the template function fd writes,
// a Query or QueryFlag call with a constant key, or the Use of a handle of
// one (queryKey), wherever it stands: a statement declares it (declares),
// or its signal is used where it is written (keyCall).
func (p *implicitPass) traceKeys(fd *ast.FuncDecl) {
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		key, handle, ok := p.queryKey(call)
		at, written := p.f.sourcePosition(p.tf.Position(call.Pos()))
		if !ok || !written {
			return true
		}
		v, t := &signalVar{key: key, template: fd.Name.Name, handle: handle, at: at}, p.trace()
		t.keys = append(t.keys, v)
		t.calls[call] = v
		return true
	})
}

// queryKey returns the constant key of URL state that call declares: a
// Query or QueryFlag call, or the Use of a handle of one (storedhandle.go),
// with the handle.
func (p *implicitPass) queryKey(call *ast.CallExpr) (key, handle string, ok bool) {
	if name := rxCall(p.info, call); (name == "Query" || name == "QueryFlag") && len(call.Args) > 1 {
		k := p.info.Types[call.Args[1]].Value
		if k == nil || k.Kind() != constant.String {
			return "", "", false
		}
		return constant.StringVal(k), "", true
	}
	if p.r == nil {
		return "", "", false
	}
	h := p.r.stateUse(call)
	if h == nil || h.stop != "" || h.err != "" || h.name == "Snapshot" {
		return "", "", false
	}
	return h.key, h.handle, true
}

// keyCall returns the key x writes, a Query or QueryFlag call (traceKeys),
// when no statement declares it: its signal is used where it is written.
func (p *implicitPass) keyCall(x ast.Expr) *signalVar {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || p.f.renderKeys == nil {
		return nil
	}
	if v := p.f.renderKeys.calls[call]; v != nil && v.name == "" {
		return v
	}
	return nil
}

// signalOf returns the traced signal x is: a traced variable, or a key
// written where it is used (keyCall); nil for any other.
func (p *implicitPass) signalOf(x ast.Expr) *signalVar {
	if v := p.vars[p.info.Uses[identOf(x)]]; v != nil {
		return v
	}
	return p.keyCall(x)
}

// tracing reports whether the file has signals to trace.
func (p *implicitPass) tracing() bool {
	return len(p.vars) > 0 || p.f.renderKeys != nil && len(p.f.renderKeys.calls) > 0
}

// statement records, for n, a {{ }} outside every block, the signals it
// declares, the uses of traced signals the browser does not follow, and
// warns at each resource read whose arguments read other state; for one
// inside a block, the uses the frame counts (layoutframe.go).
func (p *implicitPass) statement(n *parser.GoCode) {
	pos, ok := p.target(n.Expression)
	start, end, spanned := tokenSpan(n.Expression.Value)
	if !ok || !spanned {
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
		if p.inBlock > 0 { // rendered again: what it reads there, the frame counts
			p.uses(x)
			return false
		}
		p.allowPeeks(x)
		p.declares(x)
		p.uses(x)
		p.resourceArguments(x)
		return false
	})
}

// declares records the variables that x, a statement (:= or var), declares
// with Query or QueryFlag and a constant key (traceKeys), with State or
// LiveState, or with Derived from traced signals, and those an assignment
// (=) gives a key.
func (p *implicitPass) declares(x ast.Node) {
	var names []*ast.Ident
	var values []ast.Expr
	assigned := false
	switch x := x.(type) {
	case *ast.AssignStmt:
		if x.Tok != token.DEFINE && x.Tok != token.ASSIGN {
			return
		}
		assigned = x.Tok == token.ASSIGN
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
		if assigned { // q = Query(...) declares the key only
			if v, obj := p.keyCall(value), p.info.Uses[names[i]]; v != nil && obj != nil {
				v.name, p.vars[obj] = obj.Name(), v
			}
			continue
		}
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
		if v := p.keyCall(call); v != nil { // Query, QueryFlag or a handle's Use (queryKey)
			v.name = obj.Name()
			p.vars[obj] = v
			continue
		}
		switch rxCall(p.info, call) {
		case "State", "LiveState":
			at, _ := p.f.sourcePosition(p.tf.Position(call.Pos()))
			v, t := &signalVar{name: obj.Name(), at: at, state: true}, p.trace()
			t.states = append(t.states, v)
			p.vars[obj] = v
		case "Derived":
			v, from := &signalVar{name: obj.Name(), state: true}, p.traced(call)
			for _, f := range from {
				f.dependents = append(f.dependents, v)
				if !f.state {
					v.from, v.state = append(v.from, f), false
				}
			}
			if len(from) > 0 {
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

// collect adds to out the traced signals x names or writes (keyCall),
// once each, inside function literals only when nested, and those of the body of each local
// literal it names, followed once (seen). A literal given to a call that
// keeps it for later (keeps), written or named, is not followed: the call
// does not run it. A Peek names no signal: it is not to be followed;
// what its receiver reads on the way is (peekedReads).
func (p *implicitPass) collect(x ast.Node, nested bool, out *[]*signalVar, seen map[*ast.FuncLit]bool) {
	ast.Inspect(x, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return nested
		case *ast.CallExpr:
			if isPeek(p.info, n) {
				if x := peekedReads(n); x != nil {
					p.collect(x, nested, out, seen)
				}
				return false
			}
			if v := p.keyCall(n); v != nil && !slices.Contains(*out, v) {
				*out = append(*out, v)
			}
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

// blockUses records, once the file's templates were walked, the traced
// signals each candidate for a block reads outside function literals: a
// block that stops renders them once.
func (p *implicitPass) blockUses() {
	if !p.tracing() {
		return
	}
	for n := range p.f.candidates {
		if s := structureStatement(p.f, p.tf, p.ast, n); s != nil {
			for _, v := range p.traced(s) {
				v.blocks = append(v.blocks, n)
			}
		}
	}
}
