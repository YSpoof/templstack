package transpile_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/transpile"
)

// Loading type-checks imports from source, so each directory is loaded once.
var (
	apiPackage      = sync.OnceValues(func() (*gosrc.Package, error) { return gosrc.Load("testdata/api") })
	rejectedPackage = sync.OnceValues(func() (*gosrc.Package, error) { return gosrc.Load("testdata/rejected") })
	dotPackage      = sync.OnceValues(func() (*gosrc.Package, error) { return gosrc.Load("testdata/dotimport") })
)

func load(t *testing.T, get func() (*gosrc.Package, error)) *gosrc.Package {
	t.Helper()
	pkg, err := get()
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

// apiCase translates the value of the entry key in testdata/api's Cases.
func apiCase(t *testing.T, key string) (transpile.JS, error) {
	t.Helper()
	return caseIn(t, apiPackage, key)
}

// caseIn translates the value of the entry key in the Cases of a package.
func caseIn(t *testing.T, loaded func() (*gosrc.Package, error), key string, options ...transpile.Option) (transpile.JS, error) {
	t.Helper()
	pkg := load(t, loaded)
	return transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, findCase(t, pkg, key), options...)
}

// findCase returns the value of the entry key, wherever it stands.
func findCase(t *testing.T, pkg *gosrc.Package, key string) ast.Expr {
	t.Helper()
	var found ast.Expr
	for _, file := range pkg.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			if lit, ok := kv.Key.(*ast.BasicLit); ok && lit.Kind == token.STRING && lit.Value == strconv.Quote(key) {
				found = kv.Value
			}
			return true
		})
	}
	if found == nil {
		t.Fatalf("no case %q in testdata/api", key)
	}
	return found
}

// errorList flattens the errors.Join tree that Expr returns.
func errorList(err error) []*transpile.Error {
	switch err := err.(type) {
	case *transpile.Error:
		return []*transpile.Error{err}
	case interface{ Unwrap() []error }:
		var list []*transpile.Error
		for _, e := range err.Unwrap() {
			list = append(list, errorList(e)...)
		}
		return list
	}
	return nil
}

// funcDecl returns the declaration of the function name of pkg.
func funcDecl(t *testing.T, pkg *gosrc.Package, name string) *ast.FuncDecl {
	t.Helper()
	for _, f := range pkg.Files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name {
				return fd
			}
		}
	}
	t.Fatalf("no function %s", name)
	return nil
}

// varNames lists the names of vars, as the captures or the Out of a JS.
func varNames(vars []*types.Var) []string {
	names := []string{}
	for _, v := range vars {
		names = append(names, v.Name())
	}
	return names
}

func TestCaptures(t *testing.T) {
	for key, want := range map[string][]string{
		"twoCaptures":         {"count", "step"},
		"captureTwice":        {"n"},
		"constantNotCaptured": {"n"},
		"noCaptures":          {},
		"increment":           {"count"},
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if got := varNames(js.Captures); !slices.Equal(got, want) {
			t.Errorf("%s: captures %v, want %v", key, got, want)
		}
	}
}

func TestSources(t *testing.T) {
	for key, want := range map[string]string{
		"twoCaptures":     "(count, step) => $.add(count.get(), step)",
		"captureTwice":    "(n) => $.mul(n, n)",
		"noCaptures":      "() => 3n",
		"intAdd":          "(a, b) => $.add(a, b)",
		"intArith":        "(a, b) => $.rem($.div($.mul($.sub(a, b), a), b), a)",
		"intNeg":          "(a) => $.neg(a)",
		"floatArith":      "(x, y) => ((((-x) * y) + (x / 2)) - 0.5)",
		"floatConstant":   "(x) => (x * 1e+21)",
		"stringConcat":    `(s, t) => ((s + "\u00e9\u000a\"\ud83d\ude00") + t)`,
		"equality":        "(a, b, s, t) => ((a === b) !== (s !== t))",
		"compare":         "(a, b, x, y) => ((a <= b) && (x > y))",
		"stringCompare":   "(s, t) => ($.cmp(s, t) < 0)",
		"logic":           "(open, shut) => ((open && (!shut)) || open)",
		"len":             "(s) => $.len(s)",
		"lenConstant":     "() => 6n",
		"floatConversion": "(n) => ($.float(n) / 2)",
		"namedType":       "(c1, c2) => (c1 + (c2 * 2))",
		"namedConversion": "(x, c1) => (x + c1)",
		"cond":            `(open) => $.cond(open, "shown", "hidden")`,
		"condExplicit":    "(open, a) => $.cond(open, a, 0n)",
		"constants":       "(n) => $.sub($.add(n, 1099511627776n), 3n)",
		"negative":        "(n) => $.mul(n, (-3n))",
		"immediate":       "(a) => $.add((() => { return 2n; })(), a)",
		"increment":       "(count) => () => { count.set($.add(count.get(), 1n)); }",
		"readAfterWrite":  "(count) => () => { count.set(5n); return count.get(); }",
		"loop": "() => (n) => { let total = 0n; " +
			"for (let i = 0n; (i < n); i = $.add(i, 1n)) { " +
			"if (($.rem(i, 2n) !== 0n)) { continue; } " +
			"if ((i > 100n)) { break; } " +
			"total = $.add(total, i); } return total; }",
		"shadow":   "() => () => { let v = 1n; { let v$1 = $.add(v, 1n); v$1; } return v; }",
		"reserved": "() => (class$, new$) => { return $.add(class$, new$); }",
		"blank":    "(a, b) => (_, _$1) => { $.div(a, b); return true; }",
		"zeroValues": `() => () => { let text = ""; let f = 0; let i = 0n; let ok = false; ` +
			"return ((($.len(text) === i) && (f === 0)) && (!ok)); }",
		"ifInit": "(a, b) => () => { { let v = $.mul(a, 2n); " +
			"if ((v > b)) { return v; } else if ((v < 0n)) { return $.neg(v); } } return 0n; }",
		"localFunc": "() => (n) => { let double = (x) => { return $.mul(x, 2n); }; " +
			"return $.add(double(n), 1n); }",
		"enclosed": "() => () => { let total = 0n; let add = () => { total = $.add(total, 5n); }; " +
			"add(); return total; }",
		"opAssign":     "() => (v) => { v = (v + 1); v = (v / 2); v = (v + 1); return v; }",
		"constDecl":    "(a) => () => { return $.mul(4n, a); }",
		"condUntyped":  "(open) => $.cond(open, 1, 2.5)",
		"condMixed":    "(open, x) => $.cond(open, x, 1)",
		"unicodeNames": "() => ($e9, $540d$524d, $2e2f) => { return $.sub($.add($e9, $540d$524d), $2e2f); }",
		"orderSpecified": `() => () => { let log = ""; let first = () => { log = (log + "a"); return "1"; }; ` +
			`let second = () => { log = (log + "b"); return "2"; }; let both = (first() + second()); return (log + both); }`,
		"orderArgument": "() => (n) => { let a = n; let bump = (x) => { a = $.add(a, x); return $.mul(x, 2n); }; " +
			"a = bump(a); return bump(a); }",
		"sharedBase":  "() => ($e9a, $e9a$1) => { return $.sub($e9a, $e9a$1); }",
		"handler":     "(label, flag) => (e) => { label.set((e.value() + e.key())); flag.set(e.checked()); }",
		"procHandler": "(count, double) => async () => { count.set((await double.call(count.get()))); }",
		"sizeHandler": "(count) => (w, h) => { count.set($.mul(w, h)); }",
		"refHandler":  "(field, count) => () => { field.focus(); field.scrollIntoView(); count.set(1n); }",
		"procSequence": "(count, double, label, greet) => async () => { count.set((await double.call(1n))); " +
			`label.set((await greet.call("a", count.get()))); }`,
		"procCondition": "(double, step, count) => async () => { if (((await double.call(step)) > 2n)) { count.set(0n); } }",
		"procPackage":   "(count, Double, n) => async () => { count.set((await Double.call(n))); }",
		"procDivision":  "(double) => async (d) => { return (await double.call($.div(10n, d))); }",
		"procSameName": "(count, Double, Double$1) => async () => " +
			"{ count.set($.add((await Double.call(1n)), (await Double$1.call(2n)))); }",
		"forever":          "() => () => { for (;;) { break; } }",
		"navGo":            `(label) => () => { $.go(("/posts/" + label.get()), false); }`,
		"navReplace":       `() => () => { $.go("/a", true); }`,
		"navBack":          "() => () => { $.back(); }",
		"navBackOr":        `() => () => { $.backOr("/list"); }`,
		"navBackOrURL":     `() => () => { $.backOr("https://pay.example/", true); }`,
		"navBackOrTo":      `(label) => () => { $.backOr(("/posts/" + label.get())); }`,
		"navExternal":      `() => () => { $.go("https://pay.example/checkout", true, true); }`,
		"navConstant":      `() => () => { $.go("/home", false); }`,
		"navThen":          `(count) => () => { $.go("/a", false); count.set(1n); }`,
		"navEffect":        `(name) => (done) => { if (done) { $.go("/done", true); } let later = () => { $.go(name, false); }; later(); }`,
		"navProc":          `(count, double) => async () => { count.set((await double.call(1n))); $.go("/account", false); }`,
		"navRefresh":       `(label) => () => { label.set("en"); $.refreshPage(); }`,
		"navRefreshEffect": "() => (done) => { if (done) { $.refreshPage(); } }",
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
}

func TestTwoProblems(t *testing.T) {
	js, err := apiCase(t, "twoProblems")
	if js.Source != "" || js.Captures != nil {
		t.Errorf("got JS %+v, want the zero value", js)
	}
	positions := map[token.Pos]bool{}
	for _, e := range errorList(err) {
		positions[e.Pos] = true
	}
	if len(positions) < 2 {
		t.Errorf("got errors at %d positions, want at least 2: %v", len(positions), err)
	}
}

func TestRepeatable(t *testing.T) {
	pkg := load(t, apiPackage)
	for _, file := range pkg.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			first, err1 := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, kv.Value)
			second, err2 := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, kv.Value)
			if first.Source != second.Source || !slices.Equal(first.Captures, second.Captures) ||
				(err1 == nil) != (err2 == nil) || (err1 != nil && err1.Error() != err2.Error()) {
				t.Errorf("%s: two translations differ", pkg.Fset.Position(kv.Pos()))
			}
			return true
		})
	}
}

func TestCodes(t *testing.T) {
	for key, want := range map[string]string{
		"codes":        "sitfb",
		"handler":      "ss",
		"refHandler":   "rs",
		"procSequence": "spsp",
		"noCaptures":   "",
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Codes != want {
			t.Errorf("%s: codes %q, want %q", key, js.Codes, want)
		}
	}
}

// TestCaptureExprs checks that a variable of another package is passed by
// its qualified name, also next to a variable of the same name.
func TestCaptureExprs(t *testing.T) {
	js, err := apiCase(t, "procSameName")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"count", "Double", "procpkg.Double"}; !slices.Equal(js.CaptureExprs, want) {
		t.Errorf("CaptureExprs %q, want %q", js.CaptureExprs, want)
	}
	if js.Codes != "spp" {
		t.Errorf("Codes %q, want %q", js.Codes, "spp")
	}
	var paths []string
	for _, v := range js.Captures {
		paths = append(paths, v.Pkg().Path()+"."+v.Name())
	}
	want := []string{
		// gosrc gives the checked package its name as its path.
		"api.count",
		"api.Double",
		"github.com/yspoof/templstack/internal/transpile/testdata/procpkg.Double",
	}
	if !slices.Equal(paths, want) {
		t.Errorf("Captures %q, want %q", paths, want)
	}
}

// TestFloatProducts pins which multiplications are reported as floating-point
// products: not the constant 2*3.5, not the int product a*b, and inner
// products before the products that contain them.
func TestFloatProducts(t *testing.T) {
	js, err := apiCase(t, "floatProducts")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range js.FloatProducts {
		got = append(got, types.ExprString(p))
	}
	want := []string{"x * y", "float64(n) * x", "y * 2", "float64(n) * x * (y * 2)", "Celsius(x) * c1"}
	if !slices.Equal(got, want) {
		t.Errorf("FloatProducts %q, want %q", got, want)
	}
	if other, err := apiCase(t, "intArith"); err != nil || len(other.FloatProducts) != 0 {
		t.Errorf("intArith: FloatProducts %v, %v; want none", other.FloatProducts, err)
	}
}

// TestDotImport checks that the vocabulary imported with a dot translates as
// rx-qualified names do: signals, If and Event are recognized by the object
// a name resolves to, not by how it is written.
func TestDotImport(t *testing.T) {
	for _, key := range []string{"twoCaptures", "cond", "handler", "formatPercent", "parseValue"} {
		dot, err := caseIn(t, dotPackage, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		qualified, err := apiCase(t, key)
		if err != nil {
			t.Fatal(err)
		}
		if dot.Source != qualified.Source || dot.Codes != qualified.Codes {
			t.Errorf("%s: dot import gives %s %q, rx-qualified %s %q", key, dot.Source, dot.Codes, qualified.Source, qualified.Codes)
		}
	}
}

func TestCompositeSources(t *testing.T) {
	for key, want := range map[string]string{
		"signalStructCopy": `(user) => () => { let u = user.get(); u = $.put("x", u, "Name"); user.set(u); }`,
		"rangeSum": "() => (items) => { let total = 0n; " +
			"for (let range$ = items, for$ = 0n; for$ < range$.length; for$++) { let it = range$[for$]; " +
			"{ total = $.add(total, it.Price); } } return total; }",
		"rangeIndex": "() => (s) => { let n = 0n; " +
			"for (let range$ = s, for$ = 0n; for$ < range$.length; for$++) { let i = for$; { n = $.add(n, i); } } " +
			"for (let range$$1 = s, for$$1 = 0n; for$$1 < range$$1.length; for$$1++) { { n = $.add(n, 1n); } } return n; }",
		"appendSignal": `(tags) => () => { tags.set($.append(tags.get(), ["new"])); }`,
		"appendSpread": "() => (a, b) => { return $.append(a, b); }",
		"withWithout":  "() => (s) => { return $.remove($.replace(s, 0n, 9n), 1n); }",
		"nestedAssign": `() => (u) => { u = $.put("x", u, "Address", "City"); ` +
			`u = $.put($.add(u.Age, 1n), u, "Age"); u = $.put($.mul(u.Age, 2n), u, "Age"); return u; }`,
		"keyedLiteral":          `() => () => { return ({Name: "a", Age: 3n, Tags: [], Address: ({City: ""})}); }`,
		"positional":            "() => () => { return ({X: 1, Y: 2.5}); }",
		"sliceLiteral":          "() => () => { return [({X: 1, Y: 0}), ({X: 0, Y: 0})]; }",
		"structEqual":           "() => (a, b) => { return ($.equal(a, b) && (!$.equal(a, ({X: 0, Y: 0})))); }",
		"index":                 "() => (s, i) => { return $.add($.index(s, i), $.length(s)); }",
		"procPending":           "(save) => save.pending()",
		"shardPending":          "(results) => results.pending()",
		"shardFailed":           "(results) => results.failed()",
		"shardInHandler":        "(label, results) => () => { label.set(results.failed()); }",
		"shardRefresh":          "(results) => () => { results.refresh(); }",
		"shardRefreshEffect":    "(results) => (v) => { if ((v > 0n)) { results.refresh(); } }",
		"shardRefreshNested":    "(results) => () => { let later = () => { results.refresh(); }; later(); }",
		"shardRefreshAfterCall": `(save, results) => async () => { (await save.call("x")); results.refresh(); }`,
		"formError":             `(signup) => signup.error("Email")`,
		"formState":             `(signup) => $.cond(signup.pending(), "sending", signup.failed())`,
		"formInHandler":         `(label, signup) => () => { label.set(signup.error("")); }`,
		"formReset":             "(signup) => () => { signup.reset(); }",
		"formProgress":          `(signup) => (((($.text(signup.progress()) + ":") + $.text(signup.sent())) + "/") + $.text(signup.total()))`,
		"formProgressIn":        "(label, signup) => () => { label.set($.text($.div(signup.sent(), 1024n))); }",
		"formCancel":            "(signup) => () => { signup.cancel(); }",
		"formResetEvent":        `(label, signup) => (e) => { label.set("x"); signup.reset(); }`,
		"formRowError":          `(order, n) => order.error(("Items" + "." + $.itoa(n) + "." + "Price"))`,
		"formRowName":           `(n) => ("Items" + "." + $.itoa(n) + "." + "Price")`,
		"procFailed":            `(save) => $.cond((save.failed() !== ""), "failed", "")`,
		"procPendingThenCall": "(save, count, label) => async () => " +
			"{ if ((!save.pending())) { count.set((await save.call(label.get()))); } }",
		"derivedRead":   "(total, n) => $.add(total.get(), n)",
		"formatPercent": `(pct) => ($.text(pct.get()) + "%")`,
		"formatKinds":   `(n, x, open, name, c1) => ((((($.text(n) + $.text(x)) + $.text(open)) + $.text(name)) + $.text(3n)) + $.text(c1))`,
		"formatInFunc":  "(label, count) => () => { label.set($.text($.add(count.get(), 1n))); }",
		"derivedStruct": "(profile) => () => { return profile.get().Name; }",
		"zeroComposite": `() => () => { let u = ({Name: "", Age: 0n, Tags: [], Address: ({City: ""})}); let s = []; ` +
			"return $.add($.add($.length(u.Tags), $.length(s)), u.Age); }",
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
}

func TestTypes(t *testing.T) {
	js, err := apiCase(t, "typesCapture")
	if err != nil {
		t.Fatal(err)
	}
	user := "{Name:t,Age:i,Tags:[t],Address:{City:t}}"
	if want := []string{"[" + user + "]", "s" + user}; !slices.Equal(js.Types, want) || js.Codes != "cs" {
		t.Errorf("Types %q, Codes %q; want %q, %q", js.Types, js.Codes, want, "cs")
	}
	js, err = apiCase(t, "derivedStruct")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"s" + user}; !slices.Equal(js.Types, want) || js.Codes != "s" {
		t.Errorf("derived: Types %q, Codes %q; want %q, %q", js.Types, js.Codes, want, "s")
	}
	js, err = apiCase(t, "codes")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"si", "i", "t", "f", "b"}; !slices.Equal(js.Types, want) {
		t.Errorf("Types %q, want %q", js.Types, want)
	}
	js, err = apiCase(t, "shardPending")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"h"}; !slices.Equal(js.Types, want) || js.Codes != "h" {
		t.Errorf("shard: Types %q, Codes %q; want %q, %q", js.Types, js.Codes, want, "h")
	}
	js, err = apiCase(t, "formError")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"F"}; !slices.Equal(js.Types, want) || js.Codes != "F" {
		t.Errorf("form: Types %q, Codes %q; want %q, %q", js.Types, js.Codes, want, "F")
	}
}

// TestDeepestCapture: a capture that nests slices and structs as deep as
// the value codec allows is translated, with the codec's descriptor; one
// level more is rejected (testdata/rejected, Types).
func TestDeepestCapture(t *testing.T) {
	js, err := apiCase(t, "deepest")
	if err != nil {
		t.Fatal(err)
	}
	want, err := render.Descriptor(reflect.TypeFor[[][][][][][][]struct{}]())
	if err != nil || !slices.Equal(js.Types, []string{want}) {
		t.Errorf("Types %q, want [%q] (%v)", js.Types, want, err)
	}
}

func TestReactive(t *testing.T) {
	for key, want := range map[string]bool{
		"noCaptures":   false, // 1 + 2
		"intAdd":       false, // scalar captures only
		"twoCaptures":  true,  // count.Get() + step
		"derivedRead":  true,
		"procPending":  true,
		"shardFailed":  true,
		"formError":    true,
		"formState":    true,
		"formRowError": true,
		"formRowName":  false, // the name alone reads no state
		"callOnly":     false,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Reactive != want {
			t.Errorf("%s: Reactive = %v, want %v", key, js.Reactive, want)
		}
	}
}

// With ui imported with a dot, CopyText is a wait as ui.CopyText is: a shared
// function that calls it waits, and e.PreventDefault() after it is refused.
func TestDotImportCopyText(t *testing.T) {
	const want = `(label, flag) => async (e$, run$) => { const copyCode = async () => { (await $.copyText(run$, label.get())); }; (await copyCode()); flag.set(true); }`
	if js, err := caseIn(t, dotPackage, "dotCopyShared"); err != nil || js.Source != want {
		t.Errorf("dotCopyShared: %v\n got %s\nwant %s", err, js.Source, want)
	}
	const late = "e.PreventDefault() would run after the event was handled"
	if _, err := caseIn(t, dotPackage, "dotCopyPrevent"); err == nil || !strings.Contains(err.Error(), late) {
		t.Errorf("dotCopyPrevent: %v, want an error containing %q", err, late)
	}
	const order = "reading a next to a call that may change it"
	if _, err := caseIn(t, dotPackage, "dotCopyOrder"); err == nil || !strings.Contains(err.Error(), order) {
		t.Errorf("dotCopyOrder: %v, want an error containing %q", err, order)
	}
}
