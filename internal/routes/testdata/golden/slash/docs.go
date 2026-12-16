package slash

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Docs takes an optional language.
//
//templstack:page
func Docs(lang *string) templ.Component {
	if lang == nil {
		return templ.Text("slash.Docs")
	}
	return templ.Text("slash.Docs " + *lang)
}
