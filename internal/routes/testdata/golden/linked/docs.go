package linked

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Docs takes an optional string.
//
//templstack:page
func Docs(lang *string) templ.Component {
	if lang == nil {
		return templ.Text("Docs nil")
	}
	return templ.Text("Docs " + *lang)
}
