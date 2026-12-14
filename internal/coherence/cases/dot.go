package cases

import . "github.com/yspoof/templstack/rx"

// Dot covers the vocabulary imported with a dot, as templ files import it.
// Bare names resolve to the same objects as rx.Signal, rx.If and rx.Event,
// so translation and results are the same. A dot import puts every name of
// rx in this file's scope, which is why the maps of this package are not
// named Text, Signal or Event: the compiler rejects a name declared in both.
var Dot = map[string]any{
	"dotSignal":  func(count Signal[int]) { count.Set(count.Get() + 1) },
	"dotCond":    func(c bool, n int) int { return If(c, n, -n) },
	"dotParse":   func(s string) int { return ParseInt(s).Value },
	"dotDecimal": func(s string) ParsedInt { return ParseDecimal(s, 2) },
	"dotEvent":   func(e Event, name Signal[string]) { name.Set(e.Value() + e.Key()) },
	"dotState": func(n Signal[int]) func() {
		return func() { n.Set(If(n.Get() > 2, 0, n.Get()+1)) }
	},
}
