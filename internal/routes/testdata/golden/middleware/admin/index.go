package admin

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Index() templ.Component { return templ.Text("admin.Index") }
