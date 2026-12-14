package basic

import t "github.com/yspoof/templstack/internal/routes/testdata/templ"

// About comes from about.templ, in a file that imports templ under
// another name.
//
//templstack:page
func About() t.Component { return t.Text("basic.About") }
