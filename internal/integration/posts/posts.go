// Package posts is the part of the application with a layout of its own and a
// page that takes a path parameter.
package posts

type post struct {
	ID          int
	Title, Body string
}

var all = []post{
	{1, "Hello", "The first post of the example."},
	{2, "Signals", "State that the browser can read and change."},
	{3, "Routes", "Files and directories give the URLs."},
}

// find returns the post with id.
func find(id int) (post, bool) {
	for _, p := range all {
		if p.ID == id {
			return p, true
		}
	}
	return post{}, false
}
