package transpile_test

import (
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

// sharedCase translates the entry key of testdata/api: a name through
// Handler, as on.Click(name), anything else through Expr.
func sharedCase(t *testing.T, key string) (transpile.JS, error) {
	t.Helper()
	pkg := load(t, apiPackage)
	if id, ok := findCase(t, pkg, key).(*ast.Ident); ok {
		return transpile.Handler(pkg.Fset, pkg.Info, pkg.Files, id)
	}
	return transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, findCase(t, pkg, key))
}

const (
	chooseJS = `const choose = () => { chosen.set(typed.get()); typed.set(""); };`
	saveJS   = "const save = async () => { count.set((await double.call(count.get()))); };"
)

// TestSharedSources pins handlers that call shared functions
// (testdata/api/shared.go): one definition per function reached, at the
// start of the handler's body, in the order first reached; the function,
// its parameters and its locals are no captures; a shared body captures,
// dispatches and multiplies floats as the handler does.
func TestSharedSources(t *testing.T) {
	for key, want := range map[string]struct {
		source   string
		captures []string
	}{
		"sharedCall":  {"(chosen, typed) => () => { " + chooseJS + " choose(); }", []string{"chosen", "typed"}},
		"sharedTwice": {"(chosen, typed) => (e) => { " + chooseJS + ` if ((e.key() === "Enter")) { choose(); } else { choose(); } }`, []string{"chosen", "typed"}},
		// Two handlers of one component: each defines choose.
		"sharedTwoA": {"(chosen, typed) => () => { " + chooseJS + " choose(); }", []string{"chosen", "typed"}},
		"sharedTwoB": {"(chosen, typed) => (e) => { " + chooseJS + ` if ((e.key() === "Enter")) { e.preventDefault(); choose(); } }`, []string{"chosen", "typed"}},
		"sharedChain": {`(chosen, typed) => () => { const pick = () => { chosen.set(typed.get()); clear(); }; ` +
			`const clear = () => { typed.set(""); }; pick(); }`, []string{"chosen", "typed"}},
		// A package function stays at the capture level, a shared one goes
		// into the handler.
		"sharedPkgFunc": {"(count) => { " + lineTotalJS + " return () => { const priced = () => { count.set(lineTotal(count.get(), 1000n)); }; priced(); }; }",
			[]string{"count"}},
		"sharedLocal": {`(typed, chosen) => () => { const local = () => { let v = (typed.get() + "!"); chosen.set(v); }; local(); }`,
			[]string{"typed", "chosen"}},
		"sharedResult": {"(last, count) => () => { const add = (n) => { count.set($.add(count.get(), n)); return count.get(); }; last.set(add(5n)); }",
			[]string{"last", "count"}},
		"sharedDispatch": {`() => (e$) => { const announce = () => { $.dispatch(e$, "item-added"); }; announce(); }`, []string{}},
		"sharedFloat":    {"(fx, fa, fb) => () => { const scale = () => { fx.set((fa.get() * fb.get())); }; scale(); }", []string{"fx", "fa", "fb"}},
		"sharedTimes":    {"(fa, fb, fx) => () => { const times = () => { let v = fa.get(); v = (v * fb.get()); fx.set(v); }; times(); }", []string{"fa", "fb", "fx"}},
		"sharedSave":     {"(count, double, done) => async () => { " + saveJS + " (await save()); done.set(true); }", []string{"count", "double", "done"}},
		"sharedSaveChain": {"(count, double, flag) => async () => { const saveAll = async () => { (await save()); flag.set(true); }; " +
			saveJS + " (await saveAll()); }", []string{"count", "double", "flag"}},
		"sharedHold":   {"(flag) => (e$, run$) => { const hold = () => { flag.optimistic(true, run$); }; hold(); }", []string{"flag"}},
		"sharedEffect": {`(label) => (n) => { const report = () => { label.set("seen"); }; report(); }`, []string{"label"}},
		"sharedEmpty":  {"() => () => { const empty = () => {}; empty(); }", []string{}},
		// The handler's own chosen is not the one choose reads.
		"sharedOwnLocal":  {"(chosen$1, typed) => () => { " + strings.ReplaceAll(chooseJS, "chosen.", "chosen$1.") + " let chosen = 1n; chosen; choose(); }", []string{"chosen", "typed"}},
		"sharedLaterName": {"(chosen, typed) => () => { " + chooseJS + " choose(); }", []string{"chosen", "typed"}},
		"sharedInner":     {"(chosen, typed) => () => { " + chooseJS + " choose(); }", []string{"chosen", "typed"}},
		"sharedLoop":      {"(chosen, row_ID, row_Hit) => () => { const mark = () => { chosen.set(row_ID); row_Hit.set(1n); }; mark(); }", []string{"chosen", "ID", "Hit"}},
	} {
		js, err := sharedCase(t, key)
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
		if len(js.FloatProducts) != 0 {
			t.Errorf("%s: FloatProducts %v, want none", key, js.FloatProducts)
		}
	}
}

// TestNilArguments: an untyped nil given for a slice parameter is an empty
// slice at every call of a translated function, a shared function, a
// literal called in place and a function variable, as at a package
// function's (callArgsOf).
func TestNilArguments(t *testing.T) {
	for key, want := range map[string]string{
		"sharedNil":    "(last) => () => { const tally = (xs) => { last.set($.length(xs)); }; tally([]); }",
		"literalNil":   "(last) => () => { last.set(((xs) => { return $.length(xs); })([])); }",
		"localFuncNil": "(last) => () => { let size = (xs) => { return $.length(xs); }; last.set(size([])); }",
	} {
		if js, err := sharedCase(t, key); err != nil || js.Source != want {
			t.Errorf("%s:\n got %s, %v\nwant %s", key, js.Source, err, want)
		}
	}
}

// TestHandlerTimes: x *= y on floats stays accepted in a handler, which
// only the browser runs; where the server runs the code too it is refused
// (testdata/rejected, testdata/stmts), since Go may fuse the product.
func TestHandlerTimes(t *testing.T) {
	want := "(fa, fb, fx) => () => { let v = fa.get(); v = (v * fb.get()); fx.set((v + 1)); }"
	if js, err := sharedCase(t, "handlerTimes"); err != nil || js.Source != want {
		t.Errorf("handlerTimes:\n got %s, %v\nwant %s", js.Source, err, want)
	}
}

// TestSharedByName: a shared function given as the handler translates as
// its literal written in place, also for the event and PreventDefault, and
// adds no float product.
func TestSharedByName(t *testing.T) {
	byName, err := sharedCase(t, "sharedReset")
	if err != nil {
		t.Fatal(err)
	}
	inPlace, err := sharedCase(t, "sharedInPlace")
	if err != nil {
		t.Fatal(err)
	}
	if byName.Source != inPlace.Source || byName.Codes != inPlace.Codes || !slices.Equal(byName.Types, inPlace.Types) {
		t.Errorf("by name %q %q %v, in place %q %q %v", byName.Source, byName.Codes, byName.Types, inPlace.Source, inPlace.Codes, inPlace.Types)
	}
	submit, err := sharedCase(t, "sharedSubmit")
	if err != nil || !submit.PreventsDefault || submit.Source != "(count, double) => async (e) => { e.preventDefault(); count.set((await double.call($.len(e.value())))); }" {
		t.Errorf("sharedSubmit: %q PreventsDefault %v, %v", submit.Source, submit.PreventsDefault, err)
	}
	scale, err := sharedCase(t, "sharedFloatName")
	if err != nil || len(scale.FloatProducts) != 0 || scale.Source != "(fx, fa, fb) => () => { fx.set((fa.get() * fb.get())); }" {
		t.Errorf("sharedFloatName: %q FloatProducts %v, %v", scale.Source, scale.FloatProducts, err)
	}
	if _, err := transpile.Handler(nil, nil, nil, nil); err == nil {
		t.Error("Handler(nil, nil, nil, nil) succeeded, want an error")
	}
}

var handlerWant = regexp.MustCompile(`^// handler want (".*")$`)

// TestSharedRejected gives the name on each line of testdata/rejected
// holding a `// handler want` comment to Handler, as on.Click(name) does.
func TestSharedRejected(t *testing.T) {
	pkg := load(t, rejectedPackage)
	checked := wants(t, pkg, handlerWant, func(lit ast.Expr, want string) {
		id, ok := lit.(*ast.Ident)
		if !ok {
			t.Errorf("%s: a handler want needs a name", pkg.Fset.Position(lit.Pos()))
			return
		}
		js, err := transpile.Handler(pkg.Fset, pkg.Info, pkg.Files, id)
		checkRejected(t, pkg, lit, want, js, err)
	})
	if checked == 0 {
		t.Fatal("no handler want comments found in testdata/rejected")
	}
}

// TestSharedErrors: an error in a shared body stands at the handler's use
// of the function, names the innermost function, and keeps the construct
// as At; an assignment that keeps a variable from being shared is At.
func TestSharedErrors(t *testing.T) {
	pkg := load(t, rejectedPackage)
	upperA, upperB := toTitleCall(t, pkg, `"a"`), toTitleCall(t, pkg, `"b"`)
	for _, c := range []struct {
		key, prefix string
		at          token.Pos
	}{
		{"call", "in function upper: calling strings.ToTitle", upperA},
		{"byName", "in function upper: calling strings.ToTitle", upperA},
		{"chain", "in function clearText: calling strings.ToTitle", upperB},
		{"twiceA", "in function upper: calling strings.ToTitle", upperA},
		{"twiceB", "in function upper: calling strings.ToTitle", upperA},
		{"pkg", "in function readRate: using package variable rate", token.NoPos},
	} {
		e := findCase(t, pkg, c.key)
		var use ast.Expr = e
		var err error
		if id, ok := e.(*ast.Ident); ok {
			_, err = transpile.Handler(pkg.Fset, pkg.Info, pkg.Files, id)
		} else {
			_, err = transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, e)
			// The handler's call: the only statement of its body.
			use = e.(*ast.FuncLit).Body.List[0].(*ast.ExprStmt).X
		}
		list := errorList(err)
		if len(list) != 1 {
			t.Errorf("%s: errors %v, want one", c.key, err)
			continue
		}
		got := list[0]
		if got.Pos != use.Pos() {
			t.Errorf("%s: Pos %s, want the use at %s", c.key, pkg.Fset.Position(got.Pos), pkg.Fset.Position(use.Pos()))
		}
		if c.at.IsValid() && got.At != c.at {
			t.Errorf("%s: At %s, want %s", c.key, pkg.Fset.Position(got.At), pkg.Fset.Position(c.at))
		}
		if !strings.HasPrefix(got.Msg, c.prefix) {
			t.Errorf("%s: %q, want the prefix %q", c.key, got.Msg, c.prefix)
		}
	}
	// readRate's body: return rate.
	if _, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, findCase(t, pkg, "pkg")); err != nil {
		if at := pkg.Fset.Position(errorList(err)[0].At); !strings.HasSuffix(at.Filename, "funcs.go") || at.Column != 30 {
			t.Errorf("pkg: At %s, want the read of rate in readRate", at)
		}
	}
	if _, err := transpile.Expr(pkg.Fset, pkg.Info, pkg.Files, findCase(t, pkg, "valueRoot")); err == nil || strings.Contains(err.Error(), "a handler shares only") {
		t.Errorf("valueRoot: %v, want the capture refused without the handlers' hint", err)
	}
	checkAssignmentAt(t, pkg)
}

// checkAssignmentAt: the error for a variable assigned again or whose
// address is taken stands at the use, with At at the assignment or the &.
func checkAssignmentAt(t *testing.T, pkg *gosrc.Package) {
	t.Helper()
	for _, fn := range []string{"sharedAssigned", "sharedAssignedTwo", "sharedRedeclared", "sharedRange", "sharedClosure", "sharedAddress"} {
		decl := funcDecl(t, pkg, fn)
		var change ast.Node
		var use *ast.Ident
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				// x := 0 declares; choose, n := ... redeclares choose.
				if change == nil && (n.Tok == token.ASSIGN || len(n.Lhs) == 2) {
					change = n
				}
			case *ast.RangeStmt, *ast.UnaryExpr:
				if change == nil {
					change = n
				}
			case *ast.Ident:
				if n.Name == "choose" {
					use = n // the last one: the handler's
				}
			}
			return true
		})
		js, err := transpile.Handler(pkg.Fset, pkg.Info, pkg.Files, use)
		list := errorList(err)
		switch {
		case js.Source != "" || len(list) != 1:
			t.Errorf("%s: %q, errors %v; want one", fn, js.Source, err)
		case list[0].Pos != use.Pos() || list[0].At != change.Pos():
			t.Errorf("%s: Pos %s At %s, want %s and %s", fn, pkg.Fset.Position(list[0].Pos), pkg.Fset.Position(list[0].At),
				pkg.Fset.Position(use.Pos()), pkg.Fset.Position(change.Pos()))
		}
	}
}

// toTitleCall finds the call strings.ToTitle(arg) of testdata/rejected.
func toTitleCall(t *testing.T, pkg *gosrc.Package, arg string) token.Pos {
	t.Helper()
	var found token.Pos
	for _, f := range pkg.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok || len(c.Args) != 1 {
				return true
			}
			if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "ToTitle" {
				if lit, ok := c.Args[0].(*ast.BasicLit); ok && lit.Value == arg {
					found = c.Pos()
				}
			}
			return true
		})
	}
	if !found.IsValid() {
		t.Fatalf("no strings.ToTitle(%s)", arg)
	}
	return found
}

// TestSharedInValueHandlers: the function of on.Flash or on.Failure calls a
// shared function as any handler does, Reset included; a shared function
// that dispatches is refused there with the message of those handlers.
func TestSharedInValueHandlers(t *testing.T) {
	for key, want := range map[string]string{
		"sharedInFlash":       "(label, signup) => (f) => { const push = (text) => { label.set(text); signup.reset(); }; push(f.Text); }",
		"sharedSaveInFailure": "(count, double) => async (f) => { " + saveJS + " (await save()); }",
	} {
		js, err := caseIn(t, apiPackage, key, transpile.ValueHandler)
		if err != nil || js.Source != want {
			t.Errorf("%s: %v\n got %s\nwant %s", key, err, js.Source, want)
		}
	}
	const refused = "in function announce: rx.Dispatch needs the event of an element; on.Flash and on.Failure have none"
	if _, err := caseIn(t, apiPackage, "sharedDispatchInFlash", transpile.ValueHandler); err == nil || err.Error() != refused {
		t.Errorf("sharedDispatchInFlash: %v, want %q", err, refused)
	}
}
