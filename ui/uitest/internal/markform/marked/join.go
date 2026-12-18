package marked

import "github.com/yspoof/templstack/ui"

// JoinInput is what the form Join sends.
type JoinInput struct{ Name string }

// Join refuses a name shorter than 3 characters; else it redirects to /.
var Join = ui.NewForm("marked.join", func(cx *ui.Cx, in JoinInput) error {
	if len(in.Name) < 3 {
		return ui.Invalid("Name", "is at least 3 characters")
	}
	cx.Redirect("/")
	return nil
})
