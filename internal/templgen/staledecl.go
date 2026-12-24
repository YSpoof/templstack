package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// Stale declarations: a {{ x := expr }} outside every block runs once per
// render of its template, on the server or in a page's view, so a value it
// declares from state keeps the first render's value. Read where the
// markup is rendered once, that is the way to keep the first value
// (docs/resources.md); read in a block or a binding the browser renders
// again, it shows the first value beside the current state, and the
// generator warns at the declaration, unless the block stops, and so
// renders on the server alone. A value declared inside a block is computed
// again at each render of the block, the state itself (a signal, a derived
// value) follows, and a signal's initial value, also given to a component
// that only seeds a signal with it, is meant to be the first value: none
// warns.

// staleDeclaration is the warning for a value declared from state outside
// every block and read where the browser renders again; %[1]s is the value,
// %[2]s the read of state it comes from.
const staleDeclaration = "%[1]s is declared from %[2]s, which is state: where the browser renders %[1]s again it keeps the first render's value and does not follow %[2]s; read %[2]s where %[1]s is used, or declare %[1]s inside the block that uses it"

// staleLocals are the values a file declares from state outside every
// block, by variable: the read of state each comes from, and where a block
// or a binding reads it.
type staleLocals struct {
	from map[types.Object]string
	uses map[types.Object]*staleRead
}

// staleRead is the warning for a value declared from state, and where the
// browser reads it again: in a binding, or in the statements of
// candidates, of which the rewrite warns only when one builds (warnStale).
type staleRead struct {
	warn    Error
	binding bool
	blocks  []parser.Node
}

// declaration records the values that the {{ }} of n declares from state,
// directly or through another such value, when n stands outside every
// block.
func (p *implicitPass) declaration(n *parser.GoCode) {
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
		as, ok := x.(*ast.AssignStmt)
		if !ok || as.Tok != token.DEFINE || as.Pos() < from {
			return true
		}
		for i, lhs := range as.Lhs {
			id, _ := lhs.(*ast.Ident)
			obj := p.info.Defs[id]
			if id == nil || obj == nil || isNamed(obj.Type(), rxPath, "Signal", "Computed") {
				continue
			}
			if read := p.stateRead(as.Rhs[min(i, len(as.Rhs)-1)]); read != "" {
				if p.stale.from == nil {
					p.stale = staleLocals{from: map[types.Object]string{}, uses: map[types.Object]*staleRead{}}
				}
				p.stale.from[obj] = read
			}
		}
		return false
	})
}

// stateRead returns the text of the first read of state in x, a method
// call of state (count.Get(), res.Get(ctx), f.Pending()), or the read of a
// value x uses that is declared from state, or "". A signal itself is no
// read; function literals run later, markers follow their state
// themselves, and the signal a Peek is called on is not to be followed
// (what its receiver reads on the way counts: peekedReads): none counts.
func (p *implicitPass) stateRead(x ast.Expr) string {
	read := ""
	ast.Inspect(x, func(n ast.Node) bool {
		if read != "" { // found: siblings of the read are not visited
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if isPeek(p.info, n) {
				if x := peekedReads(n); x != nil {
					read = p.stateRead(x)
				}
				return false
			}
			if _, marker := markers[rxCall(p.info, n)]; marker {
				return false
			}
			if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && (p.isLocalState(sel) || p.isLocalState(sel.X)) {
				read = types.ExprString(n)
			}
		case *ast.Ident:
			read = p.stale.from[p.info.Uses[n]]
		}
		return read == ""
	})
	return read
}

// readAgain records the values declared from state that x, a binding or
// the statement of the candidate block, reads outside function literals,
// the calls that make signals (State, Query, ...), whose argument is an
// initial value, and the arguments of components that only seed signals
// with them (seedArg).
func (p *implicitPass) readAgain(x ast.Node, block parser.Node) {
	if len(p.stale.from) == 0 {
		return
	}
	ast.Inspect(x, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if isNamed(p.info.TypeOf(n), rxPath, "Signal") {
				return false
			}
			if isModuleComponentCall(p.info, n) {
				for i, arg := range n.Args {
					if !p.seedArg(p.info, n, i, map[string]bool{}) {
						p.readAgain(arg, block)
					}
				}
				return false
			}
		case *ast.Ident:
			obj := p.info.Uses[n]
			if p.stale.from[obj] == "" {
				break
			}
			u := p.stale.uses[obj]
			if u == nil {
				clause, said := p.readOnce(obj.Pos(), noRenderAgain)
				if !said {
					break
				}
				msg := fmt.Sprintf(staleDeclaration, obj.Name(), p.stale.from[obj]) + clause
				u = &staleRead{warn: p.f.errorAt(p.tf.Position(obj.Pos()), msg)}
				p.stale.uses[obj] = u
			}
			u.binding = u.binding || block == nil
			if block != nil && !slices.Contains(u.blocks, block) {
				u.blocks = append(u.blocks, block)
			}
		}
		return true
	})
}

// markersReadAgain records the values declared from state that the markers
// of the template name read when they read state too: the browser follows
// them (a text, an attribute, a toggle, a derived value, an Effect's value,
// a leave guard's condition).
func (p *implicitPass) markersReadAgain(name string) {
	for _, d := range p.ast.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == name && len(p.stale.from) > 0 {
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if m, marker := markers[rxCall(p.info, call)]; marker && m.kind != bindKind && m.kind != keepKind && p.readsState(call) {
						p.readAgain(call, nil)
					}
				}
				return true
			})
		}
	}
}

// staleReads records, for the rewrite, the warning of each value declared
// from state that a binding or a candidate block reads (readAgain,
// markersReadAgain).
func (p *implicitPass) staleReads() {
	p.f.staleReads = nil
	if len(p.stale.from) == 0 {
		return
	}
	for n := range p.f.candidates {
		if s := structureStatement(p.f, p.tf, p.ast, n); s != nil {
			p.readAgain(s, n)
		}
	}
	for _, u := range p.stale.uses {
		p.f.staleReads = append(p.f.staleReads, *u)
	}
}

// warnStale warns of each value declared from state that a binding reads,
// or a block that builds: a block that stops renders on the server alone,
// which warns of it, and holds nothing stale.
func (r *rewriter) warnStale() {
	for _, u := range r.f.staleReads {
		if u.binding || slices.ContainsFunc(u.blocks, func(n parser.Node) bool {
			pb := r.pageBlocks[n]
			return pb != nil && pb.stop == nil
		}) {
			r.warns = append(r.warns, u.warn)
		}
	}
}

// seedArg reports whether argument i of call, a call of a function
// component (isModuleComponentCall), only seeds signals: the component
// reads its parameter nowhere but in the initial value of a signal it makes
// (State, LiveState, Query, LocalStorage, SessionStorage, Snapshot) or in an
// argument of a component it calls that seeds the same way. A component
// whose body the generator cannot read (a variadic parameter, a package
// without sources) reads it, as passedFields counts every field of a struct
// handed to one: the warning stays. A component of another module, or a
// method, stops the block that calls it, which renders on the server alone:
// nothing is stale there (warnStale). seen holds the components being read,
// by qualified name, which a cycle reads: the body of a component of
// another package is read in that package's own check, whose objects are
// not the importer's.
func (p *implicitPass) seedArg(info *types.Info, call *ast.CallExpr, i int, seen map[string]bool) bool {
	fn := funcOf(info, call)
	key := fn.FullName()
	if seen[key] {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if i >= sig.Params().Len() || sig.Variadic() && i == sig.Params().Len()-1 {
		return false
	}
	finfo, fd := p.funcSyntax(fn)
	if fd == nil {
		return false
	}
	var param types.Object
	for _, field := range fd.Type.Params.List {
		for _, name := range field.Names {
			if i == 0 {
				param = finfo.Defs[name]
			}
			i--
		}
	}
	seen[key] = true
	defer delete(seen, key)
	seeds := param != nil
	var walk func(n ast.Node) bool
	walk = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if f := funcOf(finfo, n); f != nil && f.Pkg() != nil && strings.HasPrefix(f.Pkg().Path(), rxPath) && isNamed(finfo.TypeOf(n), rxPath, "Signal") && len(n.Args) > 0 {
				for _, arg := range n.Args[:len(n.Args)-1] {
					ast.Inspect(arg, walk)
				}
				return false
			}
			if isModuleComponentCall(finfo, n) {
				for j, arg := range n.Args {
					if !p.seedArg(finfo, n, j, seen) {
						ast.Inspect(arg, walk)
					}
				}
				return false
			}
		case *ast.Ident:
			seeds = seeds && finfo.Uses[n] != param
		}
		return seeds
	}
	ast.Inspect(fd.Body, walk)
	return seeds
}

// funcSyntax returns the type information and the declaration of fn, a
// function of this package or, through the module's sources, of another
// package of the module, or nil.
func (p *implicitPass) funcSyntax(fn *types.Func) (*types.Info, *ast.FuncDecl) {
	if fd := findFunc(p.files, fn.Name()); fd != nil && p.info.Defs[fd.Name] == fn {
		return p.info, fd
	}
	if p.f.sources == nil || fn.Pkg() == nil {
		return nil, nil
	}
	info, files, err := p.f.sources(fn.Pkg())
	if err != nil || info == nil {
		return nil, nil
	}
	if fd := findFunc(files, fn.Name()); fd != nil {
		return info, fd
	}
	return nil, nil
}

// findFunc returns the declaration of the function name among files, or
// nil.
func findFunc(files []*ast.File, name string) *ast.FuncDecl {
	for _, f := range files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == name {
				return fd
			}
		}
	}
	return nil
}
