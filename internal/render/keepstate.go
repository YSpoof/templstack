package render

// KeepState turns on a navigation that changes a render key and keeps the
// page region's States (browser/regionState.js). Experimental: off in
// every release until its review passes; only this module's tests turn it
// on. On, a render that has a render key lists the region's States in
// member k (keepMember) and the page's script element carries
// data-templstack-keepstate (ui/head.go), which tells the browser to keep
// what member k or the page's view allows. Off, neither is written and
// the browser keeps nothing: the region's States start again from their
// seeds, as on a fresh load. Tests switch it with SwitchKeepState.
var KeepState bool

// SwitchKeepState sets KeepState to on and returns the function that
// restores it, for tests: t.Cleanup(render.SwitchKeepState(true)). A test
// that switches it must not run in parallel.
func SwitchKeepState(on bool) (restore func()) {
	old := KeepState
	KeepState = on
	return func() { KeepState = old }
}
