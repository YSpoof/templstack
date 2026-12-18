package transpile_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/transpile"
)

const (
	labelJS = `const Money$Label = (m) => { return ("$" + Money$Units(m)); };`
	unitsJS = "const Money$Units = (m$1) => { return units(m$1.Cents); }; " +
		`const units = (c) => { return ("u" + $.text($.div(c, 100n))); };`
	moneyJS  = labelJS + " " + unitsJS
	doubleJS = "const Amount$Double = (a) => { return $.mul(a, 2n); };"
)

// TestMethodSources pins the output of method calls: a method is a function
// whose first parameter is the receiver, named after its type, defined once
// per expression as a function is; the receiver is the call's first
// argument, a field path or a promoted field captured on its own.
func TestMethodSources(t *testing.T) {
	for key, want := range map[string]struct {
		source   string
		captures []string
		exprs    []string
	}{
		"methodCall":  {"(money) => { " + moneyJS + " return Money$Label(money); }", []string{"money"}, []string{"money"}},
		"methodExpr":  {"(money) => { " + moneyJS + " return Money$Label(money); }", []string{"money"}, []string{"money"}},
		"methodField": {"(priced_Price) => { " + moneyJS + " return Money$Label(priced_Price); }", []string{"Price"}, []string{"priced.Price"}},
		"methodIndex": {"(monies, at) => { " + moneyJS + " return Money$Label($.index(monies, at)); }", []string{"monies", "at"}, []string{"monies", "at"}},
		"methodChain": {"(amount) => { " + doubleJS + " return Amount$Double(Amount$Double(amount)); }", []string{"amount"}, []string{"amount"}},
		// Two methods named Label, of two types, are two functions.
		"methodSameName": {"(money, phase) => { " + moneyJS + ` const Phase$Label = (s) => { return (("[" + s) + "]"); };` +
			" return (Money$Label(money) + Phase$Label(phase)); }", []string{"money", "phase"}, []string{"money", "phase"}},
		// The method Wallet.Total and the function Total are two functions.
		"methodAndFunc": {"(wallet) => { const Wallet$Total = (w) => { let sum = 0n; " +
			"for (let range$ = w, for$ = 0n; for$ < range$.length; for$++) { let m = range$[for$]; { sum = $.add(sum, m.Cents); } } return sum; }; " +
			"const Total = (w$1) => { return $.length(w$1); }; return $.add(Wallet$Total(wallet), Total(wallet)); }", []string{"wallet"}, []string{"wallet"}},
		// The receiver of a promoted method is the embedded field.
		"methodPromoted": {"(labeled_Money) => { " + moneyJS + " return Money$Label(labeled_Money); }", []string{"Money"}, []string{"labeled.Money"}},
		"methodSignal":   {"(count) => { " + doubleJS + " return Amount$Double(count.get()); }", []string{"count"}, []string{"count"}},
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want.source {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want.source)
		}
		if got := varNames(js.Captures); !slices.Equal(got, want.captures) {
			t.Errorf("%s: captures %v, want %v", key, got, want.captures)
		}
		if !slices.Equal(js.CaptureExprs, want.exprs) {
			t.Errorf("%s: capture expressions %v, want %v", key, js.CaptureExprs, want.exprs)
		}
	}
}

// TestCrossMethods pins methods of a type of another package of the module:
// named after the package and the type, as masks$Mask$Apply.
func TestCrossMethods(t *testing.T) {
	loaded := loadCross(t)
	const applyJS = "const masks$Mask$Apply = (m, s) => { return s; };"
	for key, want := range map[string]string{
		"crossMethod":     "(m$1, s$1) => { " + applyJS + " return masks$Mask$Apply(m$1, s$1); }",
		"crossMethodExpr": "(m$1, s$1) => { " + applyJS + " return masks$Mask$Apply(m$1, s$1); }",
		"crossMethodItem": "(item) => { const masks$Item$Label = (it) => { return masks$Tag(it); }; " +
			strings.ReplaceAll(tagJS, "it", "it$1") + " return masks$Item$Label(item); }",
	} {
		js, err := transpile.Expr(loaded.pkg.Fset, loaded.pkg.Info, loaded.pkg.Files, findCase(t, loaded.pkg, key), loaded.sources)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
}
