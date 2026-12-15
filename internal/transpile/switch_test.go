package transpile_test

import "testing"

// TestSwitchSources pins the output of switch statements: a switch (true)
// whose cases are the translator's own comparisons with the tag, held in a
// variable, or the conditions of a tagless switch.
func TestSwitchSources(t *testing.T) {
	for key, want := range map[string]string{
		"switchTagged": "() => (v) => { { let switch$ = v; switch (true) { " +
			`case (switch$ === "a") || (switch$ === "b"): { return 1n; } break; ` +
			"default: { return 0n; } break; " +
			`case (switch$ === "ab"): { return 2n; } break; } } }`,
		"switchTagless": `(s, t) => () => { switch (true) { case (s !== ""): { return s; } break; ` +
			`case (t !== ""): { return t; } break; } return "none"; }`,
		"switchInit": "(a) => () => { { let v = $.mul(a, 2n); let switch$ = v; " +
			"switch (true) { case (switch$ === 2n): { return v; } break; } } return 0n; }",
		"switchInitTagless": "(a, b) => () => { { let v = $.mul(a, 2n); " +
			"switch (true) { case (v > b): { return v; } break; } } return 0n; }",
		"switchFloat": "(x) => () => { { let switch$ = x; " +
			"switch (true) { case (switch$ === 1) || (switch$ === 0.5): { return 1n; } break; } } return 0n; }",
		"switchNamed": `() => (l) => { { let switch$ = l; switch (true) { case (switch$ === "x"): { return true; } break; } } return false; }`,
		"switchStruct": "() => (p) => { { let switch$ = p; " +
			"switch (true) { case $.equal(switch$, ({X: 1, Y: 0})): { return true; } break; } } return false; }",
		"switchEmpty":   "(a) => () => { { let switch$ = a; switch (true) {} } }",
		"switchNoValue": "() => () => { switch (true) {} }",
		"switchBreakInLoop": "() => () => { let total = 0n; for (let i = 0n; (i < 3n); i = $.add(i, 1n)) " +
			"{ { let switch$ = i; switch (true) { case (switch$ === 1n): { break; } break; " +
			"default: { total = $.add(total, 1n); } break; } } } return total; }",
		"switchLocals": "(open) => () => { switch (true) { case open: { let v = 1n; return v; } break; " +
			"default: { let v$1 = 2n; return v$1; } break; } }",
		"switchFunc": `(n$1) => { const grade = (n) => { { let switch$ = n; switch (true) { ` +
			`case (switch$ === 0n): { return "none"; } break; ` +
			`case (switch$ === 1n) || (switch$ === 2n): { return "few"; } break; } } return "many"; }; ` +
			"return () => { return grade(n$1); }; }",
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
