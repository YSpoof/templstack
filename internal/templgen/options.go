package templgen

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// optionFuncs are the functions of package on that make an option, by the
// option they make.
var optionFuncs = map[string]string{"Debounce": "debounce", "Throttle": "throttle", "Keys": "keys"}

// optionsRule is what an option of a handler has to be, for messages.
const optionsRule = "an option of a handler is written in the handler's call: a variable of package on such as on.Prevent, " +
	"or on.Debounce, on.Throttle or on.Keys with constant arguments"

// keyboardEvents are the events on.Keys filters.
var keyboardEvents = []string{"keydown", "keyup", "keypress"}

// handlerOptions checks the options of a handler call that binds event
// (custom when the call is on.Event) to t, zero for the element, and
// returns the generated form that keeps them, or "" when there are none.
// prevents is the handler's call of e.PreventDefault(), or nil.
func (r *rewriter) handlerOptions(call *ast.CallExpr, options []ast.Expr, event string, custom bool, t target, prevents *ast.CallExpr) (string, bool) {
	if len(options) == 0 {
		return "", true
	}
	if call.Ellipsis.IsValid() {
		r.errorAt(call.Ellipsis, optionsRule)
		return "", false
	}
	at := map[string]token.Pos{} // option name -> where it is written
	ok := true
	for _, o := range options {
		name, valid := r.option(o)
		switch {
		case !valid:
			ok = false
		case at[name].IsValid():
			r.errorAt(o.Pos(), "on."+goOption(name)+" is given twice")
			ok = false
		default:
			at[name] = o.Pos()
		}
	}
	if !ok || !r.optionsFit(call, at, event, custom, t) || !r.preventFits(at, prevents) {
		return "", false
	}
	texts := make([]string, len(options))
	for i, o := range options {
		texts[i] = r.text(o)
	}
	return r.form("Options", "", texts...), true
}

// option returns the name of the option o, as a marker writes it, and
// checks its arguments; it reports the error otherwise.
func (r *rewriter) option(o ast.Expr) (string, bool) {
	x := ast.Unparen(o)
	if call, ok := x.(*ast.CallExpr); ok {
		// A function that is not a plain or qualified name has no identifier.
		id, _, _ := callee(nil, nil, call.Fun)
		fn, isFunc := r.pkg.Info.Uses[id].(*types.Func)
		if id == nil || !isFunc {
			r.errorAt(o.Pos(), optionsRule)
			return "", false
		}
		if name := optionFuncs[id.Name]; isOnFunc(fn) && name != "" {
			return name, r.optionArgs(call, name)
		}
	} else if v := r.optionVar(x); v != nil {
		return strings.ToLower(v.Name()[:1]) + v.Name()[1:], true
	}
	r.errorAt(o.Pos(), optionsRule)
	return "", false
}

// optionVar returns the variable of package on of type on.Option that x
// names, or nil.
func (r *rewriter) optionVar(x ast.Expr) *types.Var {
	var id *ast.Ident
	switch x := x.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	default:
		return nil
	}
	v, ok := r.pkg.Info.Uses[id].(*types.Var)
	if !ok || v.Pkg() == nil || v.Pkg().Path() != onPath || v.Parent() != v.Pkg().Scope() {
		return nil
	}
	return v
}

// optionArgs checks the arguments of on.Debounce, on.Throttle or on.Keys.
func (r *rewriter) optionArgs(call *ast.CallExpr, name string) bool {
	if name != "keys" {
		v := r.pkg.Info.Types[call.Args[0]].Value
		if v == nil {
			r.errorAt(call.Args[0].Pos(), "the duration of on."+goOption(name)+" has to be a constant, such as 300*time.Millisecond")
			return false
		}
		ns, _ := constant.Int64Val(constant.ToInt(v))
		if _, err := render.DelayText(time.Duration(ns)); err != nil {
			r.errorAt(call.Args[0].Pos(), err.Error())
			return false
		}
		return true
	}
	if call.Ellipsis.IsValid() || len(call.Args) == 0 {
		r.errorAt(call.Pos(), "on.Keys takes the key names as constants, such as on.Keys(\"ctrl\", \"s\")")
		return false
	}
	keys := make([]string, len(call.Args))
	for i, a := range call.Args {
		if !r.constantName(a, "key name", "enter") {
			return false
		}
		keys[i] = constant.StringVal(r.pkg.Info.Types[a].Value)
	}
	if _, err := render.CanonicalKeys(keys); err != nil {
		r.errorAt(call.Pos(), err.Error())
		return false
	}
	return true
}

// optionsFit checks the options at, by name, of a handler of event bound to
// t against each other, the event and the target; it reports the error at
// the later option of a pair.
func (r *rewriter) optionsFit(call *ast.CallExpr, at map[string]token.Pos, event string, custom bool, t target) bool {
	later := func(a, b string) token.Pos { return max(at[a], at[b]) }
	pair := func(a, b string) bool { return at[a].IsValid() && at[b].IsValid() }
	outsideWith := func(names ...string) string {
		for _, n := range names {
			if pair("outside", n) {
				return n
			}
		}
		return ""
	}
	switch {
	case at["beforeFetch"].IsValid():
		r.errorAt(at["beforeFetch"], "on.BeforeFetch is an option of on.Leave only: it makes a navigation wait for a leave handler before it fetches")
	case pair("passive", "prevent"):
		r.errorAt(later("passive", "prevent"), "on.Passive and on.Prevent cannot stand together: a passive listener cannot prevent the default action")
	case pair("debounce", "throttle"):
		r.errorAt(later("debounce", "throttle"), "on.Debounce and on.Throttle cannot stand together: a handler is delayed one way")
	case outsideWith("prevent", "stop") != "":
		n := outsideWith("prevent", "stop")
		r.errorAt(later("outside", n), "on.Outside cannot stand with on."+goOption(n)+", which would act on an event meant for another element")
	case outsideWith("self", "capture") != "":
		n := outsideWith("self", "capture")
		r.errorAt(later("outside", n), "on.Outside cannot stand with on."+goOption(n)+": it listens on the document, in the capture phase")
	case t != 0 && (at["self"].IsValid() || at["outside"].IsValid()):
		if at["outside"].IsValid() {
			r.errorAt(at["outside"], "on.Outside needs an element to be outside of, but a handler of "+t.wrapper()+" listens on "+t.noun()+", which has none")
		} else {
			r.errorAt(at["self"], "on.Self compares the event's target with the element, but a handler of "+t.wrapper()+" listens on "+t.noun()+
				"; spread the handler on the element itself")
		}
	case at["keys"].IsValid() && (custom || !slices.Contains(keyboardEvents, event)):
		r.errorAt(at["keys"], "on.Keys filters keyboard events (keydown, keyup, keypress), not "+event)
	default:
		return true
	}
	return false
}

// preventFits checks the options at, by name, of a handler whose call
// prevents of e.PreventDefault() is not nil; it reports the error at the
// option.
func (r *rewriter) preventFits(at map[string]token.Pos, prevents *ast.CallExpr) bool {
	if prevents == nil {
		return true
	}
	call := r.text(prevents)
	for _, c := range []struct{ name, why string }{
		{"prevent", "on.Prevent prevents every event already; keep one of them"},
		{"passive", "a passive listener cannot prevent the default action"},
		{"outside", "it would act on an event meant for another element"},
		{"debounce", "the delayed handler would run after the event was handled"},
		{"throttle", "the delayed handler would run after the event was handled"},
	} {
		if at[c.name].IsValid() {
			r.errorAt(at[c.name], "on."+goOption(c.name)+" cannot stand with "+call+" in the handler: "+c.why)
			return false
		}
	}
	return true
}

// capturing reports whether options, a handler's, hold on.Capture or
// on.Outside, which listens in the capture phase; the options are checked
// later.
func (r *rewriter) capturing(options []ast.Expr) bool {
	for _, o := range options {
		if v := r.optionVar(ast.Unparen(o)); v != nil && (v.Name() == "Capture" || v.Name() == "Outside") {
			return true
		}
	}
	return false
}

// goOption returns the name of option name in package on: Prevent for
// prevent, BeforeFetch for beforeFetch.
func goOption(name string) string { return strings.ToUpper(name[:1]) + name[1:] }

// handlerKind returns the marker kind of a handler bound to t.
func handlerKind(t target) string {
	switch t {
	case onWindow:
		return "w"
	case onDocument:
		return "d"
	}
	return "e"
}
