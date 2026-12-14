// Package posts has a file parameter followed by an optional int.
package posts

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Post(id int, page *int) templ.Component {
	if page == nil {
		return templ.Text("posts.Post " + strconv.Itoa(id) + " nil")
	}
	return templ.Text("posts.Post " + strconv.Itoa(id) + " " + strconv.Itoa(*page))
}
