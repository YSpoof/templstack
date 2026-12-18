package pages_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/pages/view"
)

// The recipe "Structured data (JSON-LD)" (docs/migrationrecipes.md): the
// server writes the data block its resource returns as these bytes, in
// which the hostile name can neither end the element nor open a comment
// (EscapeForHTML); U+2028 and non-ASCII stay as they are. The view writes
// the same bytes (TestPagesCoherence, /structureddata).
func TestStructuredDataBytes(t *testing.T) {
	const want = `<script type="application/ld+json">{"@context":"https://schema.org","@type":"Product",` +
		`"name":"\u003c/script\u003e\u003cscript\u003ealert(1)\u003c/script\u003e \u003c!-- \u0026amp; \"q\" 'q' ` + "\u2028" + ` é😀 \u003c/SCRIPT",` +
		`"description":"\u003cb\u003e\u0026\u003c/b\u003e"}</script>`
	doc := get(t, view.Handler(), "/structureddata")
	if !strings.Contains(doc, want) {
		t.Fatalf("no data block %q in %s", want, doc)
	}
	data := strings.TrimSuffix(strings.TrimPrefix(want, `<script type="application/ld+json">`), "</script>")
	if strings.ContainsAny(data, "<>&") {
		t.Errorf("the data holds <, > or &: %s", data)
	}
}
