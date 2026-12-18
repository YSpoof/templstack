package modes

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Report renders in the browser only.
//
//templstack:page ssr=false
func Report() templ.Component { return templ.Text("app.Report") }
