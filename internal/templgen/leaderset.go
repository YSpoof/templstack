package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
)

// A leader signal (rx.Leader) is read-only: the browser sets it when the tab
// leads, and no code does. A Set, a SetOptimistic, a Bind or a BindGroup of
// one is an error wherever it is written, in a handler and an Effect's
// function too, unlike one of the other signals (urlstateset.go), whose
// render-time sets alone are refused.
//
// Here the signal is followed through variables and the fields of a struct a
// variable holds, not through a parameter: a component or a function that
// takes a Signal[bool] may be given any, and may ask before it sets it. So a
// handler that sets its parameter, and an input that a Bind or a BindGroup of
// its parameter binds, are refused by the runtime, when they write; the server
// renders such an input as any other bound one. A set that runs while the template renders is followed through parameters as
// any is (judge), and is refused with the same words.

// setLeader: the call as written, the name of the leader (storedKey), and
// the place of its declaration (setDeclared) when it is outside the function.
const setLeader = "%s writes a leader signal, %s%s, which is read-only: the browser sets it when this tab leads; set a State instead"

// leaderSets refuses each call of the package that sets or binds a leader
// signal, but for those judge refused.
func (s *renderSetter) leaderSets() {
	for _, f := range s.pkg.Files {
		for _, root := range f.Decls {
			ast.Inspect(root, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || s.leaders[call] {
					return true
				}
				x, name := s.written(call)
				if x == nil {
					return true
				}
				if made := s.leaderOf(x, map[any]bool{}); made != nil {
					s.refuseLeader(root, call, made, name, "")
				}
				return true
			})
		}
	}
}

// written returns the signal that call writes, now or once the visitor
// types, and the call as a message names it: a Set or a SetOptimistic, a Bind
// or a BindGroup, the bindings of a whole signal; nil for any other call.
func (s *renderSetter) written(call *ast.CallExpr) (ast.Expr, string) {
	if sel := s.write(call); sel != nil {
		return sel.X, types.ExprString(sel)
	}
	if name := rxCall(s.pkg.Info, call); (name == "Bind" || name == "BindGroup") && len(call.Args) > 0 {
		return call.Args[0], types.ExprString(call)
	}
	return nil, ""
}

// leaderOf returns the call of Leader that x may hold the signal of, or nil,
// followed back through variables and fields, no parameter (seen once each).
func (s *renderSetter) leaderOf(x ast.Expr, seen map[any]bool) *ast.CallExpr {
	if call, ok := ast.Unparen(x).(*ast.CallExpr); ok {
		if isLeader(s.pkg.Info, call) {
			return call
		}
		return nil
	}
	place := s.place(x)
	if v, ok := place.(*types.Var); place == nil || seen[place] || ok && v.Kind() == types.ParamVar {
		return nil
	}
	seen[place] = true
	for _, value := range s.values(x) {
		if made := s.leaderOf(value, seen); made != nil {
			return made
		}
	}
	return nil
}

// refuseLeader reports call, in the declaration root and written name, once,
// as writing the leader signal that made declares; tail ends the message.
func (s *renderSetter) refuseLeader(root ast.Node, call, made *ast.CallExpr, name, tail string) {
	if s.leaders[call] {
		return
	}
	s.leaders[call] = true
	e := s.placeOf(call)
	e.Msg += fmt.Sprintf(setLeader, name, s.storedKey(made), s.declaredAt(root, made)) + tail
	s.errs = append(s.errs, e)
}

// isLeader reports whether call declares a leader signal.
func isLeader(info *types.Info, call *ast.CallExpr) bool { return rxCall(info, call) == "Leader" }
