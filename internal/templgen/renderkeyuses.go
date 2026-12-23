package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// The uses of traced signals (renderkeys.go): the walk of a statement that
// records the first use the browser does not follow, and the components and
// function literals it follows a signal through.

// seedFuncs are the functions of package rx whose initial value is a seed:
// what a read there gives is kept, and the browser does not follow it.
var seedFuncs = map[string]bool{"State": true, "LiveState": true}

// uses records the uses of traced signals in x, a statement or a
// component's call, that the browser does not follow (read tells one inside
// a block apart):
// every one but inside a function literal, a marker or a Peek (but what
// a Peek's receiver reads on the way: peekedReads), and the
// signal itself given to a component, which is judged by the component's
// own uses (passes). A key written where it is used (keyCall) is used
// there as a variable of it would be.
func (p *implicitPass) uses(x ast.Node) {
	if !p.tracing() {
		return
	}
	p.usesAt(x, inStatement)
}

// usesAt is uses, for x standing at where (keyUse.what): inside the seed of a State,
// the argument of a helper or of a component, which a use inside keeps.
func (p *implicitPass) usesAt(x ast.Node, where string) {
	seeds := map[ast.Expr]string{}    // the State calls x assigns, with their variable
	assigned := map[*ast.Ident]bool{} // the variables an assignment (=) sets: no read
	ast.Inspect(x, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ExprStmt: // a key written alone, used nowhere
			if p.keyCall(n.X) != nil {
				return false
			}
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				assigned[identOf(lhs)] = n.Tok == token.ASSIGN
			}
			for i, rhs := range n.Rhs {
				if len(n.Lhs) == len(n.Rhs) {
					seeds[ast.Unparen(rhs)] = types.ExprString(n.Lhs[i])
				}
			}
		case *ast.ValueSpec:
			for i, value := range n.Values {
				if len(n.Names) == len(n.Values) {
					seeds[ast.Unparen(value)] = n.Names[i].Name
				}
			}
		case *ast.CallExpr:
			name := rxCall(p.info, n)
			if isPeek(p.info, n) {
				if x := peekedReads(n); x != nil {
					p.usesAt(x, where)
				}
				return false
			}
			if _, marker := markers[name]; marker {
				return false
			}
			if v := p.keyCall(n); v != nil {
				p.read(v, types.ExprString(n), n, where)
			}
			if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
				if v := p.signalOf(sel.X); v != nil {
					p.read(v, types.ExprString(n), n, where)
					return false
				}
			}
			// A function literal called here runs during the render, and so
			// may one given to a helper: what its body uses, it uses once.
			for _, lit := range p.calledLits(n) {
				for _, v := range p.called(lit) {
					p.read(v, types.ExprString(n), n, where)
				}
			}
			isComponent := isNamed(p.info.TypeOf(n), templPath, "Component")
			inner := where
			switch {
			case where != inStatement:
			case seedFuncs[name]:
				inner = seedWord + strings.TrimSpace(name+" "+seeds[n])
			case isComponent:
				inner = "an argument of component " + types.ExprString(n.Fun)
			case resourceGet(p.info, n):
				inner = "an argument of the resource read " + types.ExprString(n.Fun)
			case name == "":
				inner = "an argument of helper " + types.ExprString(n.Fun)
			}
			if !isComponent {
				p.usesAt(n.Fun, where)
			}
			for i, arg := range n.Args {
				if v := p.signalOf(arg); isComponent && v != nil {
					p.pass(v, n, i)
				} else {
					p.usesAt(arg, inner)
				}
			}
			return false
		case *ast.Ident:
			if v := p.vars[p.info.Uses[n]]; v != nil && !assigned[n] {
				p.read(v, n.Name, n, where)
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

// read records text, the use n standing at where, as v's first use the
// browser does not follow; inside a block, which the browser renders again,
// as one the frame counts.
func (p *implicitPass) read(v *signalVar, text string, n ast.Node, where string) {
	if p.inBlock > 0 {
		v.framed = true
		return
	}
	if v.read != nil {
		return
	}
	v.read = &keyUse{text: text, what: where, at: p.f.errorAt(p.tf.Position(n.Pos()), "")}
	if strings.HasPrefix(where, seedWord) {
		peek := "Peek()"
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Get" && len(call.Args) == 0 {
				peek = types.ExprString(sel.X) + ".Peek()"
			}
		}
		v.read.advice = fmt.Sprintf(seedAdvice, peek)
	}
}

// pass records that v is given as argument i to the component call: a
// shard placement follows it, its argument the frame's; a function
// component of the module is judged by its parameter; any other is read
// once. Inside a block it is the frame's alone (blockPasses).
func (p *implicitPass) pass(v *signalVar, call *ast.CallExpr, i int) {
	fun, _, _ := genericFun(call.Fun)
	if sel, ok := ast.Unparen(fun).(*ast.SelectorExpr); ok {
		if s := p.info.Selections[sel]; s != nil && isNamed(s.Recv(), uiPath, "Shard0", "Shard1", "Shard2", "Shard3") {
			v.framed = true
			return
		}
	}
	fn, text, at := funcOf(p.info, call), types.ExprString(fun), p.f.errorAt(p.tf.Position(call.Pos()), "")
	to := passedTo{text: text, unread: true, at: at}
	if isModuleComponentCall(p.info, call) && fn != nil && !(fn.Signature().Variadic() && i >= fn.Signature().Params().Len()-1) {
		to = passedTo{name: fn.Name(), text: text, other: fn.Pkg() != p.self(), index: i, at: at}
	}
	if p.inBlock > 0 {
		v.blockPasses = append(v.blockPasses, to)
		return
	}
	v.passes = append(v.passes, to)
}
