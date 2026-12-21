package templgen

import (
	"regexp"
	"strings"
	"testing"
)

// TestStateSeedRules generates testdata/seedrules and pins, one row for each
// promise of docs/urlstate.md, "The page's State across a render key", how a
// State's seed is classified: keyed (the keys it reads, sorted and joined by
// a comma: it starts again when one of them changed), constant (no keys:
// kept) or unknown ("null": it starts again on every render-key navigation,
// never kept). A Query whose key name is not a constant has no row: the
// generator refuses it ("the key of Query has to be a constant of type
// string"), so no such seed reaches the classifier. The server's SeedKeys and
// the page's view ($.seed) must say the same for each, except where the page
// has no view (noView).
func TestStateSeedRules(t *testing.T) {
	files, _ := generateIn(t, NewRun(), "testdata/seedrules")
	src := string(files["rules_templ.go"])
	server, view := map[string]string{}, map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s*(\w+) := templstackref\.SeedKeys\((?:Live)?State\(.*\), "[0-9a-f]{8}:\d+"((?:, "\w+")*)\)$`).FindAllStringSubmatch(src, -1) {
		server[m[1]] = strings.ReplaceAll(strings.TrimPrefix(m[2], ", "), `"`, "")
		server[m[1]] = strings.ReplaceAll(server[m[1]], ", ", ",")
	}
	for _, m := range regexp.MustCompile(`(?m)^\s*(\w+) := (?:Live)?State\(`).FindAllStringSubmatch(src, -1) {
		server[m[1]] = "null"
	}
	for _, m := range regexp.MustCompile(`const v_(\w+) = \$\.seed\(b\.state\(.*?\), (null|\[[^\]]*\])`).FindAllStringSubmatch(src, -1) {
		view[m[1]] = strings.Trim(strings.NewReplacer(`\"`, ``, `"`, ``, " ", "").Replace(m[2]), "[]")
	}
	// The pages without a view: a helper given ctx, and a package variable, a
	// composite literal or a method, which the browser cannot render.
	noView := map[string]bool{"withCtx": true, "pkgVar": true, "slice": true, "composite": true, "pkgField": true, "pkgMethod": true}
	rows := []struct{ name, rule, want string }{
		{"base", "5 a State of a literal seed, read in another State's seed: unknown too (a use the browser does not follow)", "null"},
		// 1. Get and Peek of a key, directly.
		{"getID", "1 State(ctx, id.Get()): keyed by id", "id"},
		{"peekID", "1 State(ctx, id.Peek()): keyed by id", "id"},
		{"flag", "1 a QueryFlag is a key too", "open"},
		// 2. Through a package-level function with constant other arguments.
		{"viaFunc", "2 State(ctx, draftFor(id.Peek())): keyed by id", "id"},
		{"viaClamp", "2 State(ctx, clamp(page.Get(), 1, 10)): keyed by page", "page"},
		{"viaOtherPackage", "2 a function of another package of the module: keyed", "page"},
		// 3. Through a Derived of the key: the Derived's own value, whatever
		// it calls, and a Derived of a Derived.
		{"viaDerived", "3 a Derived of a key: keyed", "id"},
		{"viaDerivedFunc", "3 a Derived of a function of a key: keyed", "id"},
		{"viaDerivedOfDerived", "3 a Derived of a Derived of a key: keyed", "id"},
		{"viaDerivedTwo", "3 a Derived of two keys: both", "id,page"},
		// 4. Two keys in one seed: both are listed, once each.
		{"twoKeys", "4 two keys (Get and Peek): both", "id,page"},
		{"twoKeysInFunc", "4 two keys as the arguments of one function: both", "id,q"},
		{"twoKeysLive", "4 two keys in a LiveState: both, sorted", "page,q"},
		{"sameKeyTwice", "4 the same key twice: listed once", "id"},
		// 5. What does not count is unknown, never constant.
		{"localCopy", "5 a local copy of a key (v := id.Get()): unknown", "null"},
		{"withCtx", "5 a helper given ctx (load(ctx, id.Get())): unknown", "null"},
		{"peekOfState", "5 the Peek of a State: unknown", "null"},
		{"getOfState", "5 the Get of a State: unknown", "null"},
		{"mixed", "5 a key beside a State's Peek: unknown", "null"},
		{"param", "5 a key given as a template parameter (Get): unknown", "null"},
		{"paramPeek", "5 a key given as a template parameter (Peek): unknown", "null"},
		// 6. Constant seeds: no keys.
		{"literal", "6 a literal: constant", ""},
		{"text", "6 a string literal: constant", ""},
		{"constant", "6 a constant: constant", ""},
		{"arith", "6 an expression of constants: constant", ""},
		{"slice", "6 a composite literal of constants: constant", ""},
		{"composite", "6 a struct literal with field keys: constant", ""},
		{"constFunc", "6 a package-level function of constants: constant", ""},
		{"constOtherPackage", "6 a function of another package of the module on constants: constant", ""},
		{"viaStdlib", "6 a standard library function on a literal: constant", ""},
		{"pkgVar", "6 a package variable: constant", ""},
		{"pkgField", "6 a field of a package variable: constant", ""},
		{"pkgMethod", "6 a method of a package variable: constant", ""},
	}
	if len(server) != len(rows) {
		t.Errorf("%d States on the server, %d rows", len(server), len(rows))
	}
	for _, row := range rows {
		t.Run(row.rule, func(t *testing.T) {
			if got, ok := server[row.name]; !ok || got != row.want {
				t.Errorf("on the server: %q (found %v), want %q", got, ok, row.want)
			}
			if noView[row.name] {
				return
			}
			if got, ok := view[row.name]; !ok || got != row.want {
				t.Errorf("in the view: %q (found %v), want %q", got, ok, row.want)
			}
		})
	}
}
