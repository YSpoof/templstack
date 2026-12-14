// Package pages has an optional int.
package pages

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func List(n *int) templ.Component {
	if n == nil {
		return templ.Text("pages.List nil")
	}
	return templ.Text("pages.List " + strconv.Itoa(*n))
}
