package realui

import "github.com/yspoof/templstack/ui"

// probe is a form, submitted to the tree's pages by the handler tests: it
// redirects to the page of its Next.
var probe = ui.NewForm("realui.probe", func(cx *ui.Cx, in struct{ Next string }) error {
	if in.Next == "" {
		return ui.Invalid("Next", "is required")
	}
	cx.Redirect(in.Next)
	return nil
})
