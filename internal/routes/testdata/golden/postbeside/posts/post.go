// Package posts has a page with a parameter and POST endpoints beside it.
package posts

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Post(id int) templ.Component { return templ.Text("posts.Post " + strconv.Itoa(id)) }
