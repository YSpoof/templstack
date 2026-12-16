package slash

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Feed is a file-like page: its address keeps no slash.
//
//templstack:page
func Feed() templ.Component { return templ.Text("slash.Feed") }
