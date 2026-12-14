// Package products is below the group: /products.
package products

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Index() templ.Component { return templ.Text("products.Index") }
