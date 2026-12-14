// Package dotimport holds expressions that use the rx vocabulary imported
// with a dot, as templ files do. Each must translate exactly as its
// rx-qualified twin of the same key in package api.
package dotimport

import . "github.com/yspoof/templstack/rx"

var (
	count Signal[int]
	step  int
	open  bool
	label Signal[string]
	flag  Signal[bool]
	pct   Signal[float64]
)

// Cases maps a test name to the expression under test.
var Cases = map[string]any{
	"twoCaptures":   count.Get() + step,
	"cond":          If(open, "shown", "hidden"),
	"formatPercent": Format(pct.Get()) + "%",
	"parseValue":    ParseInt(label.Get()).Value,
	"parseDecimal":  ParseDecimal(label.Get(), 2).Value,
	"handler": func(e Event) {
		label.Set(e.Value() + e.Key())
		flag.Set(e.Checked())
	},
}
