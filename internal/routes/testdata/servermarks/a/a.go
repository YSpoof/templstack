package a

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Page is kept on the server, with the reason after the mark.
//
//templstack:page
//templstack:server  reads the session
func Page() templ.Component { return templ.Text("page") }
