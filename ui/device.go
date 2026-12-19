package ui

import (
	"time"

	"github.com/yspoof/templstack/rx"
)

// The browser calls of a handler (docs/browsercalls.md):
// the generator translates each into a call of the browser's runtime, in an
// event handler, a trigger or the function of an Effect. On the server they
// panic, as Go does.

// CopyText copies text to the clipboard and reports whether the browser
// did. The handler waits for it, as for a procedure call, so it stands in
// the handler's own body, not in a nested function literal:
//
//	on.Click(func() { if ui.CopyText(code.Get()) { copied.Set(true) } else { failed.Set(true) } })
//
// It is false when the page has no clipboard (a page that is not a secure
// context: plain HTTP to a host other than localhost) and when the browser
// refuses the write. Browsers want the click's activation, which a wait
// for the server can outlast: call it before any procedure call of the
// handler. It panics on the server.
func CopyText(text string) bool {
	browserCall("ui.CopyText")
	return false
}

// CopyTextOf copies the text of r's element to the clipboard, as CopyText
// copies a string, so text the page shows is not written a second time in
// the handler:
//
//	on.Click(func() { copied.Set(ui.CopyTextOf(link)) })
//
// The browser reads the element when the call runs: the value of an input
// or a textarea, else its text without the white space around it. It is
// false, as for CopyText, when the element is not in the page. It stands
// where CopyText does, and is the one read of an element a handler makes:
// a reactive expression reads signals, never an element. It panics on the
// server.
func CopyTextOf(r rx.ElementRef) bool {
	browserCall("ui.CopyTextOf")
	return false
}

// After runs fn once, d from now, in the browser: a check that a copy
// button shows goes away after a moment:
//
//	on.Click(func() { copied.Set(true); ui.After(2500*time.Millisecond, func() { copied.Set(false) }) })
//
// d is a constant whole number of milliseconds from 100ms to an hour, as for
// on.Interval, and fn a function literal written in the call, with the
// limits of a nested function literal: it can set signals, not call a
// procedure. It stands in a handler, a trigger or the function of an
// Effect. The timer belongs to that handler's part of the page and is
// cancelled when the part is released or the page is left. A second call
// from the same place of the same handler, made before the first ran,
// replaces it, so a second click restarts the delay; other calls are not
// affected. It panics on the server.
func After(d time.Duration, fn func()) { browserCall("ui.After") }

// AfterKeyed runs fn once, d from now, in the browser, as After does, but
// with one timer per key that every handler of the page shares: a call
// replaces the pending timer of the same key from any handler, any element
// and any call site, so "3 seconds after the last scroll of any kind" is
//
//	hold := func() { held.Set(true); ui.AfterKeyed("hold", 3*time.Second, func() { held.Set(false) }) }
//
// given to on.Wheel, on.TouchMove and on.KeyDown alike; After would keep one
// timer per binding. key is a constant string that is not empty. The timers
// of event handlers, on.Mount, on.Flash and on.Failure belong to the page:
// leaving it cancels them. Those of an Effect and of the triggers its
// content runs again belong to their part of the page, which shares keys
// among its own calls only and cancels them when released. It panics on the
// server.
func AfterKeyed(key string, d time.Duration, fn func()) { browserCall("ui.AfterKeyed") }

// Vibrate vibrates the device with pattern: a vibration, then a pause, a
// vibration and so on, as navigator.vibrate takes it:
//
//	on.Click(func() { ui.Vibrate(20 * time.Millisecond) })
//	on.Flash(func(f on.FlashMessage) { ui.Vibrate(100*time.Millisecond, 50*time.Millisecond, 100*time.Millisecond) })
//
// Each step is a constant whole number of milliseconds from 0 to 10s, from
// 1 to 16 of them, written as arguments. It stands in a handler, the
// handler of on.Flash included, a trigger or the function of an Effect.
// Where the browser cannot vibrate, or refuses (a page the visitor has not
// touched yet), nothing happens. It panics on the server.
func Vibrate(pattern ...time.Duration) { browserCall("ui.Vibrate") }

// PostToWorker posts message to the page's service worker, the
// application's own (Worker.Source), which receives it as the data of a
// message event. It waits in the browser until the worker is active, so it
// works from on.Mount on the first load too, before the worker controls the
// page; without service workers (a page that is not a secure context)
// nothing happens:
//
//	<main { on.Mount(func() { ui.PostToWorker("warm:" + section) })... }>
//
// It stands in a handler, a trigger or the function of an Effect. It panics
// on the server.
func PostToWorker(message string) { browserCall("ui.PostToWorker") }

// ExitFullscreen leaves fullscreen, which an element entered through its
// reference's RequestFullscreen, or does nothing when no element is in
// fullscreen. A refusal of the browser is swallowed. It stands in a
// handler, a trigger or the function of an Effect. It panics on the server.
func ExitFullscreen() { browserCall("ui.ExitFullscreen") }

// browserCall panics with the message of a browser call made on the server.
func browserCall(name string) {
	panic(name + ": runs in the browser only, from an event handler, a trigger or the function of an Effect")
}
