package dotted

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// AboutV2 comes from about.v2.templ: /about.v2.
//
//templstack:page
func AboutV2() templ.Component { return templ.Text("about.v2") }
