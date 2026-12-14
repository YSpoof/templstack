package basic

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Notes has a hyphen in its URL.
//
//templstack:page
func Notes() templ.Component { return templ.Text("basic.Notes") }
