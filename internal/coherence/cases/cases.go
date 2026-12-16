// Package cases holds the coherence test cases: function literals that the Go
// compiler compiles and the translator reads from the same source text.
//
// Each file declares one map from a camelCase key to a function literal. The
// harness in internal/coherence finds the entries in the source, so every
// value must be written as a function literal directly in the map.
package cases

import "maps"

// All returns every case of every file in one map.
func All() map[string]any {
	all := map[string]any{}
	for _, part := range []map[string]any{
		Constant, Integer, Float, Boolean, Strings, Named,
		Cond, Names, Signals, Function, Assign, Control,
		TextForm, Events, Dot, Composite, DerivedValues, FormatCalls,
		PackageFuncs, StringFuncs, Parsing, Money, FormNames, Shared, Switch,
		CrossPackage,
	} {
		maps.Copy(all, part)
	}
	return all
}
