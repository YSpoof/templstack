package staff

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Dashboard() templ.Component { return templ.Text("staff.Dashboard") }
