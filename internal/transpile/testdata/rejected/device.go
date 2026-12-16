package rejected

import (
	"time"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// wait is a delay that is no constant, pattern a vibration that is none,
// key a timer's key that is none.
var (
	wait    = time.Second
	pattern = []time.Duration{time.Second}
	key     = "hold"
)

// copyIt calls ui.CopyText from a package function, which is pure.
func copyIt() bool { return ui.CopyText("x") }

// post calls ui.PostToWorker from a package function, which is pure.
func post() bool { ui.PostToWorker("x"); return true }

// deviceCases call the browser calls of package ui where they cannot run.
var deviceCases = []any{
	func() { later := func() { ui.CopyText("x") }; later() }, // want "calling ui.CopyText in a nested function literal"
	ui.CopyText("x"), // want "calling ui.CopyText outside a handler"
	func() bool { return ui.CopyText("x") }(),                              // want "calling ui.CopyText outside a handler"
	func() { _ = copyIt() },                                                // want "calling ui.CopyText in a package function"
	func(e rx.Event) { ui.CopyText("x"); e.PreventDefault() },              // want "would run after the event was handled"
	func() int { a := 1; return a + rx.If(ui.CopyText("x"), 1, 0) },        // want "calling ui.CopyText outside a handler"
	func() { ui.After(wait, func() {}) },                                   // want "the delay of ui.After has to be a constant, such as 2*time.Second"
	func() { ui.After(10*time.Millisecond, func() {}) },                    // want "the delay of ui.After is a whole number of milliseconds from 100ms to 1h, not 10ms"
	func() { ui.After(2*time.Hour, func() {}) },                            // want "from 100ms to 1h, not 2h0m0s"
	func() { ui.After(1500*time.Microsecond, func() {}) },                  // want "from 100ms to 1h, not 1.5ms"
	func() { reset := func() {}; ui.After(time.Second, reset) },            // want "ui.After takes a function literal, as ui.After(2*time.Second, func() { ... })"
	func() int { ui.After(time.Second, func() {}); return 1 },              // want "calling ui.After outside a handler"
	func() { ui.After(time.Second, func() { count.Set(double.Call(1)) }) }, // want "calling a procedure in a nested function literal"
	func() { ui.After(time.Second, func() { ui.CopyText("x") }) },          // want "calling ui.CopyText in a nested function literal"
	func() { ui.AfterKeyed(key, time.Second, func() {}) },                  // want "the key of ui.AfterKeyed is a constant string that is not empty, as ui.AfterKeyed(\"hold\", 3*time.Second, func() { ... })"
	func() { ui.AfterKeyed("", time.Second, func() {}) },                   // want "the key of ui.AfterKeyed is a constant string that is not empty"
	func() { ui.AfterKeyed("hold", wait, func() {}) },                      // want "the delay of ui.AfterKeyed has to be a constant, such as 2*time.Second"
	func() { ui.AfterKeyed("hold", time.Second, nil) },                     // want "ui.AfterKeyed takes a function literal, as ui.AfterKeyed(\"hold\", 2*time.Second, func() { ... })"
	func() int { ui.AfterKeyed("hold", time.Second, func() {}); return 1 }, // want "calling ui.AfterKeyed outside a handler"
	func() { // want "ui.Vibrate takes from 1 to 16 durations"
		ui.Vibrate(1*time.Millisecond, 2*time.Millisecond, 3*time.Millisecond, 4*time.Millisecond, 5*time.Millisecond, 6*time.Millisecond,
			7*time.Millisecond, 8*time.Millisecond, 9*time.Millisecond, 10*time.Millisecond, 11*time.Millisecond, 12*time.Millisecond,
			13*time.Millisecond, 14*time.Millisecond, 15*time.Millisecond, 16*time.Millisecond, 17*time.Millisecond)
	},
	func() { ui.Vibrate() },                                 // want "ui.Vibrate takes from 1 to 16 durations"
	func() { ui.Vibrate(pattern...) },                       // want "ui.Vibrate takes from 1 to 16 durations"
	func() { ui.Vibrate(11 * time.Second) },                 // want "a duration of ui.Vibrate is a whole number of milliseconds from 0 to 10s, not 11s"
	func() { ui.Vibrate(-time.Millisecond) },                // want "from 0 to 10s, not -1ms"
	func() { ui.Vibrate(time.Millisecond, wait) },           // want "a duration of ui.Vibrate has to be a constant, such as 20*time.Millisecond"
	func() int { ui.Vibrate(time.Millisecond); return 1 }(), // want "calling ui.Vibrate outside a handler"
	func() int { ui.PostToWorker("x"); return 1 }(),         // want "calling ui.PostToWorker outside a handler"
	func() bool { return post() },                           // want "calling ui.PostToWorker in a package function"
	func() int { ui.ExitFullscreen(); return 1 }(),          // want "calling ui.ExitFullscreen outside a handler"
}
