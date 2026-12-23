package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
)

// What the render keys analysis refuses and warns about (renderkeys.go): a
// Peek in markup or inside a block, and a resource read once whose argument
// reads state; and the walk that finds the writes of keys
// (renderkeywrite.go).

// peekRefused is the error for a Peek in markup or inside a block, where
// the browser renders again from what it reads. %s is the call.
const peekRefused = "%s reads the value without following it, which a {{ }} statement outside every block (a State's seed, a value computed once) and a function literal (a handler, an Effect's function) are for; in markup and inside a block, which the browser renders again from what they read, read it with Get"

// peekRun follows peekRefused for a Peek in a literal that markup or a
// block runs: %[1]s is the call that runs it, %[2]s its place.
const peekRun = " (it runs from %[1]s at %[2]s)"

// stateArgument is the warning for a resource read outside every block
// whose argument reads state the address does not hold: nothing renders
// the read again when the state changes. %[1]s is the read, %[2]s the read
// of state in its arguments.
const stateArgument = "%[1]s takes %[2]s, which is state, outside every block: it is read once per render and never follows %[2]s; read %[1]s in the markup that shows it, or pass the signal to a component that reads it there"

// allowPeeks records x, a statement outside every block, as standing where
// Peek is for: what it peeks, and what the literals it calls peek, it
// reads once on purpose.
func (p *implicitPass) allowPeeks(x ast.Node) {
	t := p.trace()
	if t.statements == nil {
		t.statements = map[ast.Node]bool{}
	}
	t.statements[x] = true
}

// isPeek reports whether call is a Peek of a signal or a derived value: a
// read its author does not want followed, which no analysis counts as a
// use of the signal.
func isPeek(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	s := info.Selections[sel]
	return s != nil && s.Kind() == types.MethodVal && s.Obj().Name() == "Peek" && isNamed(s.Recv(), rxPath, "Signal", "Computed")
}

// peekedReads returns what a Peek call reads on the way to the signal it
// is called on, an ordinary read the browser follows: its receiver, unless
// that is a variable or a selector chain of variables, which reads
// nothing (nil). Only the signal itself is not followed.
func peekedReads(call *ast.CallExpr) ast.Expr {
	x := ast.Unparen(call.Fun).(*ast.SelectorExpr).X
	for {
		switch e := ast.Unparen(x).(type) {
		case *ast.Ident:
			return nil
		case *ast.SelectorExpr:
			x = e.X
		default:
			return x
		}
	}
}

// refusePeeks reports each Peek in the template function fd that runs in
// markup or inside a block: outside the statements outside every block
// (allowPeeks), and outside the function literals the template keeps for
// later (a handler, an Effect's function, a component's argument: keeps).
// A literal that runs there, called in place or given to a helper, or a
// local literal named there (calledLits), has its body checked, the use
// that runs it named. The literals templ writes around the template's body
// are not the template's: their positions have no place in it.
func (p *implicitPass) refusePeeks(fd *ast.FuncDecl) {
	allowed := map[ast.Node]bool{}
	if p.f.renderKeys != nil {
		allowed = p.f.renderKeys.statements
	}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			_, written := p.f.sourcePosition(p.tf.Position(n.Pos()))
			return !written
		case *ast.CallExpr:
			if isPeek(p.info, n) {
				p.errorAt(n.Pos(), fmt.Sprintf(peekRefused, types.ExprString(n)))
			}
			for _, lit := range p.calledLits(n) {
				p.refuseRun(lit, n, map[*ast.FuncLit]bool{lit: true})
			}
		case ast.Node:
			return !allowed[n]
		}
		return true
	})
}

// refuseRun reports each Peek in the body of lit, which use, a call in
// markup or inside a block, runs, and in the literals the body runs in
// turn (seen once each).
func (p *implicitPass) refuseRun(lit *ast.FuncLit, use *ast.CallExpr, seen map[*ast.FuncLit]bool) {
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false // kept, or run through the call that names it
		case *ast.CallExpr:
			if isPeek(p.info, n) {
				p.errorAt(n.Pos(), fmt.Sprintf(peekRefused, types.ExprString(n))+fmt.Sprintf(peekRun, types.ExprString(use), p.where(use.Pos())))
			}
			for _, inner := range p.calledLits(n) {
				if !seen[inner] {
					seen[inner] = true
					p.refuseRun(inner, use, seen)
				}
			}
		}
		return true
	})
}

// boundAndSet records, for the template name once walked, each Set of a
// key or of a signal parameter, and each field bound to one, the writes of
// the key, or of one given to the parameter (recordKeyWrites); first it
// refuses each Peek out of place (refusePeeks).
func (p *implicitPass) boundAndSet(name string) {
	fd := findFunc([]*ast.File{p.ast}, name)
	if fd != nil {
		p.refusePeeks(fd)
	}
	if fd == nil || !p.tracing() {
		return
	}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		write := func(signal ast.Expr, text string, typed, chosen bool) {
			if v := p.signalOf(signal); v != nil && (v.key != "" || v.param) {
				at, t := p.f.errorAt(p.tf.Position(call.Pos()), ""), p.trace()
				t.writes = append(t.writes, keyWrite{v, RenderKeyWrite{text, at.File, at.Line, at.Column, typed, chosen}})
			}
		}
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && (sel.Sel.Name == "Set" || sel.Sel.Name == "SetOptimistic") {
			write(sel.X, types.ExprString(sel), false, false)
		}
		if name := rxCall(p.info, call); markers[name].kind == bindKind && len(call.Args) > 0 {
			p.framedBind(call)
			typed, chosen := p.fieldWrites(name, call, p.info.TypeOf(call.Args[0]))
			write(call.Args[0], types.ExprString(call), typed, chosen)
		}
		return true
	})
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
			if isPeek(p.info, n) {
				if x := peekedReads(n); x != nil {
					read = p.localRead(x)
				}
				return false
			}
			if _, marker := markers[rxCall(p.info, n)]; marker {
				return false
			}
			if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
				if v := p.signalOf(sel.X); v != nil && (v.key != "" || v.from != nil) {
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
