// Package posts takes an int: a value that does not parse is a 404 that
// only a request the middleware passed reaches.
package posts

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Post(id int) templ.Component { return templ.Text("posts.Post " + strconv.Itoa(id)) }
