package posts

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// New is a static segment beside the parameter of post.go.
//
//templstack:page
func New() templ.Component { return templ.Text("posts.New") }
