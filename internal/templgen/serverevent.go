package templgen

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Server events in views and blocks (docs/serverevents.md): a window
// handler of a server event, on.Window(on.Event(ev, handler, options...))
// with ev a ui.Event, is written as the server writes it (ServerEventRef):
//
//	o += b.on("w", "app:arrived/server", "feb7a976.3", [v_toast]);
//
// The marker's option server makes the binding list the event on the
// page's live connection (browser/handlers.js listen), after a navigation
// the browser renders as after the server's. The name is the handle's
// value: a constant ui.Event, or a package variable of the page's package
// set by ui.NewEvent with a constant name, in its declaration or in its
// one assignment in a func init (declaredCall).

// stopEventName is the stop of a server event whose name the generator
// cannot read.
const stopEventName = "listens to the server event %s, whose name the generator cannot read: declare it in the page's package as var %s = ui.NewEvent(\"name\", options), with a constant name, or set it so in a func init"

// eventStop returns the stop of ev, a server event whose name the
// generator cannot read.
func eventStop(ev ast.Expr) string {
	name := types.ExprString(ev)
	if sel, ok := ast.Unparen(ev).(*ast.SelectorExpr); ok {
		name = sel.Sel.Name
	}
	return fmt.Sprintf(stopEventName, types.ExprString(ev), name)
}

// eventName returns the name of the server event ev names, and whether the
// generator can read it.
func (r *rewriter) eventName(ev ast.Expr) (string, bool) {
	if name, ok := r.constString(ev); ok {
		return name, true
	}
	v, ok := r.pkg.Info.Uses[identOf(ev)].(*types.Var)
	if !ok {
		return "", false
	}
	return r.declaredName(v, 1, "NewEvent")
}
