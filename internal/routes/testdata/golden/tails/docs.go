package tails

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Docs takes an optional language.
//
//templstack:page
func Docs(lang *string) templ.Component {
	if lang == nil {
		return templ.Text("app.Docs nil")
	}
	return templ.Text("app.Docs " + *lang)
}
