package slash

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func About() templ.Component { return templ.Text("slash.About") }
