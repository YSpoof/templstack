package templgen

import (
	"strings"
	"testing"
)

// Rule: a row's constant key is the text the browser reads from its
// attribute (keep.js keyOf), its character references decoded: written raw,
// the key the block gives a row differs from its element's, and the block
// does not take the server's rows over (blockRows.js attach).
func TestBlockConstantRowKeyDecoded(t *testing.T) {
	const page = `package p

import "github.com/yspoof/templstack/rx"

templ Page() {
	{{ list := rx.State(ctx, []string{"x"}) }}
	<ul>
		for _, x := range list.Get() {
			<li ATTR><b>{ x }</b></li>
		}
	</ul>
}
`
	for attr, want := range map[string]string{
		`id="a&amp;b"`:                   `b.row(o.length, \"a&b\")`,
		`data-templstack-key="a&#38;b"`:  `b.row(o.length, \"a&b\")`,
		`data-templstack-key="a&copy=b"`: `b.row(o.length, \"a&copy=b\")`,
		`data-templstack-key="plain"`:    `b.row(o.length, \"plain\")`,
	} {
		out := generatedGo(t, "key.templ", strings.Replace(page, "ATTR", attr, 1))
		if !strings.Contains(out, want) {
			i := strings.Index(out, "b.row(")
			t.Errorf("%s: want %s in %.60q", attr, want, out[max(i, 0):])
		}
	}
}
