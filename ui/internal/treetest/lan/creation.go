package lan

import (
	"sync"

	"github.com/yspoof/templstack/ui"
)

// The ways code of lan creates procedures, for the tests of what package
// initialization means: only a stack with lan's initializer on it makes a
// declaration of lan.

func answer(*ui.Cx) string { return "made" }

// newProc creates the procedure name: called from a package-level var
// below, it runs in lan's initializer.
func newProc(name string) ui.Proc0[string] { return ui.NewProc0(name, answer) }

// ViaCall is a package-level var initialized by a function call.
var ViaCall = newProc("lan.viaCall")

// GoroutineDone is closed once the goroutine started by init created
// lan.goroutine: its stack starts at the goroutine, without lan.init.
var GoroutineDone = make(chan struct{})

// Lazy creates lan.lazy when first called, which is after start.
var Lazy = sync.OnceValue(func() ui.Proc0[string] { return ui.NewProc0("lan.lazy", answer) })

func init() {
	// A closure called by the initializer: lan.init is on its stack.
	func() { ui.NewProc0("lan.closure", answer) }()
	go func() {
		defer close(GoroutineDone)
		ui.NewProc0("lan.goroutine", answer)
	}()
}

// Register creates the procedure name: what a helper of lan does for its
// caller.
func Register(name string) { ui.NewProc0(name, answer) }
