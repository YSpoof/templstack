package templgen

import (
	"strings"
	"testing"
)

// Rule: an attribute whose name an expression computes stops the block, with
// a value or without: { name }="x" and { name } were written in the browser
// as they stand in the template, braces included.
func TestBlockComputedAttributeNames(t *testing.T) {
	const page = `package p

import "github.com/yspoof/templstack/rx"

templ Page(name string, on bool) {
	{{ n := rx.State(ctx, 1) }}
	if n.Get() == 1 {
		<p ATTR>y</p>
	}
}
`
	for _, attr := range []string{`{ name }="x"`, `{ name }`, `{ name }={ name }`, `{ name }?={ on }`} {
		_, files, warnings := generateSource(t, "p.templ", strings.Replace(page, "ATTR", attr, 1))
		if built := strings.Contains(string(files["p_templ.go"]), "BlockOpen("); built || len(warnings) != 1 || !strings.Contains(warnings[0].Msg, "its body "+stopKey+" (at p.templ:8:6)") {
			t.Errorf("%s: built %v, warnings %v, want one stop: %s", attr, built, warnings, stopKey)
		}
	}
}
