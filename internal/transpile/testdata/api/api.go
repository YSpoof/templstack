// Package api holds the expressions whose translation the tests pin down.
// Package-level variables stand for values declared outside an expression.
package api

import (
	"strings"

	"github.com/yspoof/templstack/internal/transpile/testdata/procpkg"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

const limit = 10

const home = "/home"

// menuItem is a constant selector.
const menuItem = "[role=menuitem]"

// oddID is an id with characters a string literal escapes.
const oddID = "a\"b</script>\u2028"

type Celsius float64

var (
	count      rx.Signal[int]
	step, n    int
	a, b       int
	x, y       float64
	s, t       string
	open, shut bool
	c1, c2     Celsius
	items      []string
	name       string
	helper     = func() int { return 1 }
	label      rx.Signal[string]
	flag       rx.Signal[bool]
	held       rx.Signal[bool]
	field      rx.ElementRef
	opener     rx.ElementRef
	// Procedures are only type-checked here, never created.
	double ui.Proc1[int, int]
	greet  ui.Proc2[string, int, string]
	// Shares its name with procpkg.Double.
	Double ui.Proc1[int, int]
)

// Cases maps a test name to the expression under test.
var Cases = map[string]any{
	"twoCaptures":         count.Get() + step,
	"captureTwice":        n * n,
	"constantNotCaptured": n + limit,
	"functionCapture":     helper() + 1,
	"twoProblems":         strings.ToUpper(name) + items[0][1:],
	"noCaptures":          1 + 2,

	"intAdd":          a + b,
	"intArith":        (a - b) * a / b % a,
	"intNeg":          -a,
	"floatArith":      -x*y + x/2 - 0.5,
	"floatConstant":   x * 1e21,
	"stringConcat":    s + "é\n\"😀" + t,
	"equality":        (a == b) != (s != t),
	"compare":         a <= b && x > y,
	"stringCompare":   s < t,
	"logic":           open && !shut || open,
	"len":             len(s),
	"lenConstant":     len("héllo"),
	"floatConversion": float64(n) / 2,
	"namedType":       c1 + c2*2,
	"namedConversion": Celsius(x) + c1,
	"cond":            rx.If(open, "shown", "hidden"),
	"condExplicit":    rx.If[int](open, a, 0),
	"constants":       n + 1<<40 - 3,
	"negative":        n * -3,
	"condUntyped":     rx.If(open, 1, 2.5),
	"condMixed":       rx.If(open, x, 1),
	"immediate":       func() int { return 2 }() + a,

	"increment": func() { count.Set(count.Get() + 1) },
	"readAfterWrite": func() int {
		count.Set(5)
		return count.Get()
	},
	"loop": func(n int) int {
		total := 0
		for i := 0; i < n; i++ {
			if i%2 != 0 {
				continue
			}
			if i > 100 {
				break
			}
			total += i
		}
		return total
	},
	"shadow": func() int {
		v := 1
		{
			v := v + 1
			_ = v
		}
		return v
	},
	"reserved": func(class, new int) int { return class + new },
	"blank": func(_, _ int) bool {
		_ = a / b
		return true
	},
	"zeroValues": func() bool {
		var text string
		var f float64
		var i int
		var ok bool
		return len(text) == i && f == 0 && !ok
	},
	"ifInit": func() int {
		if v := a * 2; v > b {
			return v
		} else if v < 0 {
			return -v
		}
		return 0
	},
	"localFunc": func(n int) int {
		double := func(x int) int { return x * 2 }
		return double(n) + 1
	},
	"enclosed": func() int {
		total := 0
		add := func() { total += 5 }
		add()
		return total
	},
	"opAssign": func(v float64) float64 {
		v += 1
		v /= 2
		v++
		return v
	},
	"constDecl": func() int {
		const k = 4
		return k * a
	},
	"forever": func() {
		for {
			break
		}
	},
	"unicodeNames": func(é, 名前, ⸯ int) int { return é + 名前 - ⸯ },
	"orderSpecified": func() string {
		log := ""
		first := func() string { log += "a"; return "1" }
		second := func() string { log += "b"; return "2" }
		both := first() + second()
		return log + both
	},
	"orderArgument": func(n int) int {
		a := n
		bump := func(x int) int { a += x; return x * 2 }
		a = bump(a)
		return bump(a)
	},
	"sharedBase": func(éa, ບ int) int { return éa - ບ },
	"handler": func(e rx.Event) {
		label.Set(e.Value() + e.Key())
		flag.Set(e.Checked())
	},
	"codes": func() {
		count.Set(n + len(s))
		_ = x
		_ = open
	},
	"procHandler": func() { count.Set(double.Call(count.Get())) },
	"sizeHandler": func(w, h int) { count.Set(w * h) },
	"byIDHandler": func() { rx.ElementByID("loadButton").Focus(); count.Set(1) },
	"byIDEscaped": func() { rx.ElementByID(oddID).Click() },
	"byIDEffect": func(v int) {
		if v > 0 {
			rx.ElementByID("list").ScrollIntoView()
		}
	},
	"refScrollToChild":  func() { field.ScrollToChild(count.Get() + 1) },
	"byIDScrollToChild": func() { rx.ElementByID("track").ScrollToChild(2) },
	"refScrollCenter":   func() { field.ScrollIntoView(rx.AlignCenter, rx.Smooth) },
	"refScrollEnd":      func() { field.ScrollIntoView(rx.AlignEnd) },
	"byIDScrollSmooth":  func() { rx.ElementByID("list").ScrollIntoView(rx.Smooth) },
	"refFullscreen":     func() { field.RequestFullscreen(); count.Set(1) },
	"refPopoverAt":      func() { field.ShowPopoverAt(opener) },
	"refFocusFirst":     func() { field.FocusFirst("[role=menuitem]:not([hidden])") },
	"refFocusLast":      func() { field.FocusLast(menuItem) },
	"byIDFocusFirst":    func() { rx.ElementByID("menu").FocusFirst("a, button") },
	"refChildCenter":    func() { field.ScrollToChild(count.Get(), rx.AlignCenter, rx.Smooth) },
	"byIDChildSmooth":   func() { rx.ElementByID("track").ScrollToChild(2, rx.Smooth) },
	"refChildNearest":   func() { field.ScrollToChild(1, rx.AlignNearest) },
	"byIDPopoverAt":     func() { rx.ElementByID("menu").ShowPopoverAt(rx.ElementByID("open")) },
	"refHandler": func() {
		field.Focus()
		field.ScrollIntoView()
		count.Set(1)
	},
	"procSequence": func() {
		count.Set(double.Call(1))
		label.Set(greet.Call("a", count.Get()))
	},
	"procCondition": func() {
		if double.Call(step) > 2 {
			count.Set(0)
		}
	},
	"procPackage":  func() { count.Set(procpkg.Double.Call(n)) },
	"procDivision": func(d int) int { return double.Call(10 / d) },
	"procSameName": func() { count.Set(Double.Call(1) + procpkg.Double.Call(2)) },
	"navGo":        func() { ui.Go("/posts/" + label.Get()) },
	"navReplace":   func() { ui.Replace("/a") },
	"navBack":      func() { ui.Back() },
	"navBackOr":    func() { ui.BackOr("/list") },
	"navBackOrURL": func() { ui.BackOr("https://pay.example/") },
	"navBackOrTo":  func() { ui.BackOr("/posts/" + label.Get()) },
	"navExternal":  func() { ui.Replace("https://pay.example/checkout") },
	"navConstant":  func() { ui.Go(home) },
	"navThen":      func() { ui.Go("/a"); count.Set(1) },
	"navEffect": func(done bool) {
		if done {
			ui.Replace("/done")
		}
		later := func() { ui.Go(name) }
		later()
	},
	"navProc":    func() { count.Set(double.Call(1)); ui.Go("/account") },
	"navRefresh": func() { label.Set("en"); ui.RefreshPage() },
	"navRefreshEffect": func(done bool) {
		if done {
			ui.RefreshPage()
		}
	},

	"floatProducts": x*y + float64(n)*x*(y*2) + 2*3.5 + float64(a*b) + float64(Celsius(x)*c1),
}
