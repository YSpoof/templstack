// Package posts is the directory /posts of the route tree: a page and an
// endpoint that serve the same posts.
package posts

// post is one entry of the blog.
type post struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// all is the data behind the page and the feed; a real application reads a
// database.
var all = []post{{1, "Pages"}, {2, "Endpoints"}, {3, "Links"}}
