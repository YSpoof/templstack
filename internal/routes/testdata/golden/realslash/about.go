package realslash

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// Probe is a form that succeeds: its submission redirects to the page it
// was posted to.
var Probe = ui.NewForm("realslash.probe", func(cx *ui.Cx, in struct{ Text string }) error { return nil })

// About renders the action of the form, the page's address as sent.
//
//templstack:page
func About() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, a := range ref.FormRef(ctx, Probe).Items() {
			if a.Key == "action" {
				_, err := io.WriteString(w, "action "+a.Value.(string))
				return err
			}
		}
		return nil
	})
}
