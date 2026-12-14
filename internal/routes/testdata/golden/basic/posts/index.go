// Package posts is a subdirectory with its own layout.
package posts

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Layout wraps the pages of posts, inside the root layout.
//
//templstack:layout
func Layout() templ.Component { return templ.Layout("posts.Layout") }

// Index is the page of the directory.
//
//templstack:page
func Index() templ.Component { return templ.Text("posts.Index") }
