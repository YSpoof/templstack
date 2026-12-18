package c

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Page is kept on the server by a mark without a reason.
//
//templstack:server
//templstack:page
func Page() templ.Component { return templ.Text("page") }
