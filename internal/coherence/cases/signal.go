package cases

import "github.com/yspoof/templstack/rx"

// Signals covers Get and Set, handlers that return a function and writes
// before a panic.
var Signals = map[string]any{
	"signalGet":            func(count rx.Signal[int]) int { return count.Get() },
	"signalIncrement":      func(count rx.Signal[int]) { count.Set(count.Get() + 1) },
	"signalReadAfterWrite": func(count rx.Signal[int]) int { count.Set(5); return count.Get() },
	"signalResetHandler":   func(count rx.Signal[int]) func() { return func() { count.Set(0) } },
	"signalTwoCaptures":    func(count rx.Signal[int], step int) int { return count.Get() + step },
	"signalScale":          func(level rx.Signal[float64], by float64) { level.Set(level.Get() * by) },
	"signalAppendHandler": func(name rx.Signal[string], suffix string) func() {
		return func() { name.Set(name.Get() + suffix) }
	},
	"signalSetFloatConstant": func(level rx.Signal[float64]) { level.Set(1) },
	"signalSetIntConstant":   func(count rx.Signal[int]) { count.Set(7 / 2) },
	"signalToggle":           func(open rx.Signal[bool]) { open.Set(!open.Get()) },
	// The first write stays when the division panics.
	"signalWriteBeforePanic": func(count rx.Signal[int], d int) {
		count.Set(1)
		count.Set(count.Get() / d)
	},
	"signalSwap": func(a, b rx.Signal[string]) {
		kept := a.Get()
		a.Set(b.Get())
		b.Set(kept)
	},
}
