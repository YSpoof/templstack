package transpile

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"
	"strings"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// deviceCalls translate the browser calls of package ui, by name. init
// sets them: they translate their arguments, which leads back here.
var deviceCalls map[string]func(*translator, *ast.CallExpr) string

func init() {
	deviceCalls = map[string]func(*translator, *ast.CallExpr) string{
		"CopyText":       (*translator).copyText,
		"CopyTextOf":     (*translator).copyText,
		"After":          (*translator).after,
		"AfterKeyed":     (*translator).afterKeyed,
		"Vibrate":        (*translator).vibrate,
		"PostToWorker":   func(t *translator, c *ast.CallExpr) string { return "$.postToWorker(" + t.args(c.Args) + ")" },
		"ExitFullscreen": func(*translator, *ast.CallExpr) string { return "$.exitFullscreen()" },
	}
}

// deviceCall translates a browser call of package ui to a call of the
// helper module (browser/device.js), or returns false for any other call.
func (t *translator) deviceCall(c *ast.CallExpr, obj types.Object) (string, bool) {
	fn, ok := obj.(*types.Func)
	if !ok || fn.Signature().Recv() != nil || fn.Pkg() == nil || fn.Pkg().Path() != uiPath || deviceCalls[fn.Name()] == nil {
		return "", false
	}
	if !t.deviceRoot(c, fn.Name()) {
		return "", true
	}
	return deviceCalls[fn.Name()](t, c), true
}

// copyText translates ui.CopyText(text) to $.copyText(run$, text), and
// ui.CopyTextOf(r) to $.copyText(run$, r) with the ref's object (refValue),
// whose element's text the browser reads. The browser waits for the
// clipboard, as for a procedure: the root literal becomes async, and a
// nested literal cannot wait. The run stops the code after the wait when
// its page was left meanwhile (browser/device.js awaitRun).
func (t *translator) copyText(c *ast.CallExpr) string {
	name := t.callee(ast.Unparen(c.Fun)).Name()
	if t.literals > 1 {
		t.reject(c.Pos(), "calling ui."+name+" in a nested function literal")
		return ""
	}
	t.async = true
	t.run = true
	if name == "CopyTextOf" {
		return "(await $.copyText(" + runParam + ", " + t.refValue(c.Args[0]) + "))"
	}
	return "(await $.copyText(" + runParam + ", " + t.args(c.Args) + "))"
}

// after translates ui.After(d, fn) to $.after(run$, SITE, MS, fn): the run
// the runtime passes the root literal, which knows the binding the timers
// belong to; the number of the call site in the root literal, so that a
// second call from the same site replaces the first; the delay, a constant
// in the bounds of on.Interval; and the function, a literal written there.
func (t *translator) after(c *ast.CallExpr) string {
	// Numbered before the function, whose own calls come after it.
	site := t.site(c)
	timer, ok := t.timer("ui.After", "", c.Args[0], c.Args[1])
	if !ok {
		return ""
	}
	return "$.after(" + runParam + ", " + site + ", " + timer + ")"
}

// afterKeyed translates ui.AfterKeyed(key, d, fn) to $.afterKeyed(run$,
// KEY, MS, fn): the key is a constant string that is not empty, the delay
// and the function those of ui.After.
func (t *translator) afterKeyed(c *ast.CallExpr) string {
	if key, ok := constString(t.info, c.Args[0]); !ok || key == "" {
		t.fail(c.Args[0].Pos(), `the key of ui.AfterKeyed is a constant string that is not empty, as ui.AfterKeyed("hold", 3*time.Second, func() { ... })`)
		return ""
	}
	timer, ok := t.timer("ui.AfterKeyed", `"hold", `, c.Args[1], c.Args[2])
	if !ok {
		return ""
	}
	return "$.afterKeyed(" + runParam + ", " + t.expr(c.Args[0]) + ", " + timer + ")"
}

// timer translates the delay d and the function fn of name, a timer of
// package ui whose example call starts with first, to "MS, fn", and marks
// the root literal as taking the run.
func (t *translator) timer(name, first string, d, fn ast.Expr) (string, bool) {
	ms, ok := t.millis(d, "the delay of "+name, "2*time.Second", render.MinInterval, render.MaxDelay, "100ms to 1h")
	if !ok {
		return "", false
	}
	lit, ok := ast.Unparen(fn).(*ast.FuncLit)
	if !ok {
		t.fail(fn.Pos(), name+" takes a function literal, as "+name+"("+first+"2*time.Second, func() { ... })")
		return "", false
	}
	t.run = true
	return ms + ", " + t.expr(lit), true
}

// maxVibrationSteps is the longest vibration pattern.
const maxVibrationSteps = 16

// vibrate translates ui.Vibrate(d...) to $.vibrate([MS, ...]): from 1 to
// 16 constant durations written as arguments, each a whole number of
// milliseconds from 0 to 10s.
func (t *translator) vibrate(c *ast.CallExpr) string {
	if c.Ellipsis.IsValid() || len(c.Args) == 0 || len(c.Args) > maxVibrationSteps {
		t.fail(c.Pos(), "ui.Vibrate takes from 1 to 16 durations, written as arguments, as ui.Vibrate(20*time.Millisecond)")
		return ""
	}
	steps := make([]string, len(c.Args))
	for i, arg := range c.Args {
		ms, ok := t.millis(arg, "a duration of ui.Vibrate", "20*time.Millisecond", 0, 10*time.Second, "0 to 10s")
		if !ok {
			return ""
		}
		steps[i] = ms
	}
	return "$.vibrate([" + strings.Join(steps, ", ") + "])"
}

// millis returns the milliseconds of d, a constant whole number of them
// from least to most. Otherwise it reports the error, naming what d is,
// an example and the bounds, and returns false.
func (t *translator) millis(d ast.Expr, what, example string, least, most time.Duration, bounds string) (string, bool) {
	v := t.info.Types[d].Value
	if v == nil {
		t.fail(d.Pos(), what+" has to be a constant, such as "+example)
		return "", false
	}
	if !t.sameEverywhere(d) {
		return "", false
	}
	ns, _ := constant.Int64Val(constant.ToInt(v))
	if delay := time.Duration(ns); delay%time.Millisecond != 0 || delay < least || delay > most {
		t.fail(d.Pos(), what+" is a whole number of milliseconds from "+bounds+", not "+delay.String())
		return "", false
	}
	return strconv.FormatInt(ns/int64(time.Millisecond), 10), true
}

// site returns the number of the call c among the calls that need one in
// the root literal, from 1, the same each time c is translated.
func (t *translator) site(c *ast.CallExpr) string {
	if t.sites == nil {
		t.sites = map[*ast.CallExpr]int{}
	}
	if _, ok := t.sites[c]; !ok {
		t.sites[c] = len(t.sites) + 1
	}
	return strconv.Itoa(t.sites[c])
}

// deviceRoot reports whether a browser call of ui.name may stand here: in a
// handler, a trigger or an Effect function, whose root is a function
// literal without a result, and not in a package function, which is pure.
// It reports the error otherwise.
func (t *translator) deviceRoot(c *ast.CallExpr, name string) bool {
	switch {
	case t.current() != nil:
		t.reject(c.Pos(), "calling ui."+name+" in a package function")
	case !t.handlerRoot():
		t.reject(c.Pos(), "calling ui."+name+" outside a handler")
	default:
		return true
	}
	return false
}

// isCopyText reports a call of ui.CopyText or ui.CopyTextOf, which the
// browser awaits.
func (t *translator) isCopyText(c *ast.CallExpr) bool {
	fn, ok := t.callee(ast.Unparen(c.Fun)).(*types.Func)
	return ok && inPackage(fn, uiPath, "CopyText", "CopyTextOf")
}
