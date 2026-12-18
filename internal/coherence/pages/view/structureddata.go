package view

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/yspoof/templstack/ui"
)

// productLD is a product's structured data (schema.org).
type productLD struct {
	Context     string `json:"@context"`
	Type        string `json:"@type"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Product is what the page StructuredDataCase shows of a product: its name
// and its structured data, a whole data block.
type Product struct {
	Name string
	LD   string
}

// hostileName holds what could end the data block or open a comment in it,
// a character reference, quotes, U+2028 and non-ASCII.
const hostileName = "</script><script>alert(1)</script> <!-- &amp; \"q\" 'q' \u2028 é😀 </SCRIPT"

// Products is a product with hostile data (docs/migrationrecipes.md,
// "Structured data (JSON-LD)").
var Products = ui.NewResource0("pages.product", func(cx *ui.Cx) (Product, error) {
	ld, err := jsonLD(productLD{Context: "https://schema.org", Type: "Product", Name: hostileName, Description: "<b>&</b>"})
	return Product{Name: hostileName, LD: ld}, err
})

// jsonLD returns a data block of type application/ld+json holding data, for
// @templ.Raw in a page: EscapeForHTML writes <, > and & as \u003c, \u003e
// and \u0026, so the data cannot end the element or open a comment in it.
func jsonLD(data any) (string, error) {
	b, err := json.Marshal(data, jsontext.EscapeForHTML(true))
	if err != nil {
		return "", err
	}
	return `<script type="application/ld+json">` + string(b) + `</script>`, nil
}
