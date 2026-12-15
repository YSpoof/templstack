package templgen

import (
	"go/ast"
	"go/constant"
	"go/token"
	"slices"
	"strconv"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/transpile"
)

// triggers are the trigger functions of package on, with the name their
// marker carries.
var triggers = map[string]string{"Visible": "visible", "SizeChange": "size", "Interval": "interval", "Leave": "leave", "Mount": "mount", "Flash": "flash", "Failure": "failure"}

// triggerMessages say which options each trigger takes.
var triggerMessages = map[string]string{
	"visible":  "on.Visible takes the option on.Once only",
	"size":     "on.SizeChange takes the options on.Debounce and on.Throttle only",
	"interval": "on.Interval takes no options",
	"leave":    "on.Leave takes the option on.BeforeFetch only: it runs once when its page is left, with no event to act on",
	"mount":    "on.Mount takes no options: it runs once when its element is first bound, with no event to act on",
	"flash":    "on.Flash takes no options: it runs once for each flash the runtime announces, with no event to act on",
	"failure":  "on.Failure takes no options: it runs once for each failed request the runtime announces, with no event to act on",
}

// valueTriggers are the triggers whose handler takes the framework's value:
// the translator counts it as a handler (transpile.ValueHandler).
var valueTriggers = map[string]bool{"flash": true, "failure": true}

// valueTypes are the types of package on of those values.
var valueTypes = map[string]string{"flash": "FlashMessage", "failure": "RequestFailure"}

// trigger returns the generated form of call, a call of the trigger
// function goName of package on: ref.TriggerRef with the trigger's name,
// the interval as written (0 for the others) and the options as written.
func (r *rewriter) trigger(call *ast.CallExpr, goName string) (string, bool) {
	if !r.placed(call) {
		r.errorAt(call.Pos(), "a trigger of package on can only be spread directly into an element, as <div { on.Visible(...)... }>"+forwarded)
		return "", false
	}
	name := triggers[goName]
	handler, options, every := call.Args[0], call.Args[1:], "0"
	if name == "interval" {
		handler, options = call.Args[1], nil
		if !r.interval(call.Args[0]) {
			return "", false
		}
		every = r.text(call.Args[0])
	}
	opts, ok := r.triggerOptions(call, name, options)
	if !ok {
		return "", false
	}
	if _, literal := ast.Unparen(handler).(*ast.FuncLit); valueTriggers[name] && !literal {
		r.errorAt(handler.Pos(), "on."+goName+" takes a function literal, as on."+goName+"(func(f on."+valueTypes[name]+") { ... })")
		return "", false
	}
	var js transpile.JS
	if valueTriggers[name] {
		js, ok = r.translate(handler, transpile.ValueHandler)
	} else {
		js, ok = r.translateHandler(handler)
	}
	if !ok {
		return "", false
	}
	expr, ok := r.wrapped(handler, js)
	if !ok || !r.ctx(call) {
		return "", false
	}
	args := []string{"ctx", strconv.Quote(name), strconv.Quote(r.add(js)), every, opts, expr}
	return r.form("TriggerRef", "", append(args, js.CaptureExprs...)...), true
}

// interval checks the period of on.Interval: a constant from 100ms to an
// hour, in whole milliseconds.
func (r *rewriter) interval(d ast.Expr) bool {
	v := r.pkg.Info.Types[d].Value
	if v == nil {
		r.errorAt(d.Pos(), "the period of on.Interval has to be a constant, such as 5*time.Second")
		return false
	}
	ns, _ := constant.Int64Val(constant.ToInt(v))
	if _, err := render.IntervalText(time.Duration(ns)); err != nil {
		r.errorAt(d.Pos(), err.Error())
		return false
	}
	return true
}

// triggerOptions checks the options of the trigger name and returns the
// generated form that keeps them, or "nil" when there are none.
func (r *rewriter) triggerOptions(call *ast.CallExpr, name string, options []ast.Expr) (string, bool) {
	if len(options) == 0 {
		return "nil", true
	}
	if call.Ellipsis.IsValid() {
		r.errorAt(call.Ellipsis, optionsRule)
		return "", false
	}
	allowed := render.TriggerOptions(name)
	at := map[string]token.Pos{}
	for _, o := range options {
		option, valid := r.option(o)
		switch {
		case !valid:
			return "", false
		case !slices.Contains(allowed, option):
			r.errorAt(o.Pos(), triggerMessages[name])
			return "", false
		case at[option].IsValid():
			r.errorAt(o.Pos(), "on."+goOption(option)+" is given twice")
			return "", false
		}
		at[option] = o.Pos()
	}
	if at["debounce"].IsValid() && at["throttle"].IsValid() {
		r.errorAt(max(at["debounce"], at["throttle"]), "on.Debounce and on.Throttle cannot stand together: a handler is delayed one way")
		return "", false
	}
	texts := make([]string, len(options))
	for i, o := range options {
		texts[i] = r.text(o)
	}
	return r.form("Options", "", texts...), true
}
