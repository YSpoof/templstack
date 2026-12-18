package render

import "os"

// Dev reports whether the application runs in development mode: with
// TEMPLSTACK_DEV=1, as the development loop starts it. It is read once at
// start, here only, and read here by everything that depends on it: package
// ui (the build identity on the script element, the reload stream, the host
// check), package rx/ref (the record of a page's view), package rx/debug
// (the list of signals) and the signal table's member v. Tests switch it
// with SwitchDev.
var Dev = os.Getenv("TEMPLSTACK_DEV") == "1"

// SwitchDev sets Dev to on and returns the function that restores it, for
// tests: t.Cleanup(render.SwitchDev(true)). A test that switches it must not
// run in parallel.
func SwitchDev(on bool) (restore func()) {
	old := Dev
	Dev = on
	return func() { Dev = old }
}
