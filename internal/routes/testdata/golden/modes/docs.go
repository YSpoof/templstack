package modes

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Docs takes an optional section: both of its routes are marked.
//
//templstack:page bare ssr=false
func Docs(section *string) templ.Component {
	if section == nil {
		return templ.Text("app.Docs nil")
	}
	return templ.Text("app.Docs " + *section)
}
