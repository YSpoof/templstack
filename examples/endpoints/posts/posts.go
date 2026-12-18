// Package posts is the directory /posts of the route tree: a page and an
// endpoint that serve the same posts.
package posts

import "github.com/yspoof/templstack/ui"

// post is one entry of the blog.
type post struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// all is the data behind the page and the feed; a real application reads a
// database.
var all = []post{{1, "Pages"}, {2, "Endpoints"}, {3, "Links"}}

// title is the title of post id, read by the page through a resource so the
// server and the browser render it alike; an id without a post fails with
// 404 in the resource.
var title = ui.NewResource1("posts.title", func(cx *ui.Cx, id int) (string, error) {
	if id < 1 || id > len(all) {
		cx.Fail(404)
		return "", nil
	}
	return all[id-1].Title, nil
})
