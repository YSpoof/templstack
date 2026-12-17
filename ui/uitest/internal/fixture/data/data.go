// Package data holds the fixture's pages that have a view, for the page
// data request: a layout around them, and the resources they read.
package data

import (
	"net/http"
	"strconv"

	"github.com/yspoof/templstack/ui"
)

// Row is what a page of this directory shows of a post.
type Row struct {
	ID    int
	Title string
}

// Posts is the resource of /data: the rows of page, two per page, from 1
// to 3; page 0 fails with 404, and a negative page redirects to /signin.
var Posts = ui.NewResource1("data.posts", func(cx *ui.Cx, page int) ([]Row, error) {
	switch {
	case page < 0:
		cx.Redirect("/signin")
		return nil, nil
	case page == 0 || page > 3:
		cx.Fail(http.StatusNotFound)
		return nil, nil
	}
	return []Row{{ID: 2*page - 1, Title: "post " + strconv.Itoa(2*page-1)}, {ID: 2 * page, Title: "post " + strconv.Itoa(2*page)}}, nil
})

// Where answers the path of the request it runs with, and its path value
// token: what a resource sees of the request.
var Where = ui.NewResource0("data.where", func(cx *ui.Cx) (string, error) {
	return cx.Request().URL.Path + " " + cx.Request().PathValue("token"), nil
})
