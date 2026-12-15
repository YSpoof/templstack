package stocktest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// renderPage renders c in a new page render and returns the markup, or the
// error or panic that stopped it.
func renderPage(c templ.Component) (out, failure string) {
	defer func() {
		if r := recover(); r != nil {
			failure = fmt.Sprint(r)
		}
	}()
	var b strings.Builder
	if err := c.Render(ui.NewContext(context.Background()), &b); err != nil {
		return "", err.Error()
	}
	return b.String(), ""
}

// TestStockGenerated renders each family of framework call as templ's own
// generator writes it. A marker of rx and a handler of on fail the render
// with a message that names the function and the command, a form's Attrs
// with the form's own message. A shard placement and ui.Scripts need no
// rewrite and render as they should. The reactive text and attribute that
// the implicit pass makes of plain templ expressions (ImplicitText stands
// for both), and a Derived, render
// their server value without a marker, so the page does not follow the
// state: nothing at run time tells them from templ's own expressions and
// from a Derived that reads no state, which the generator leaves as it is.
func TestStockGenerated(t *testing.T) {
	for name, c := range map[string]struct {
		component templ.Component
		failure   string // what the failure holds, or "" for a render
		out       string // the markup of a render; "" to skip the check
	}{
		"implicit text": {ImplicitText(), "", "<p>1</p>"},
		"rx.Derived":    {Derived(), "", "<p>2</p>"},
		"rx.Text":       {Text(), "rx.Text" + render.StockTempl, ""},
		"on.Click":      {Click(), "on.Click" + render.StockTempl, ""},
		"form":          {Form(), "ui: form stocktest.form: Attrs is rewritten by templstack generate", ""},
		"shard":         {Shard(), "", ""},
		"ui.Scripts":    {Scripts(), "", ""},
	} {
		out, failure := renderPage(c.component)
		switch {
		case c.failure == "" && failure != "":
			t.Errorf("%s: failed: %s", name, failure)
		case c.failure != "" && !strings.HasPrefix(failure, c.failure):
			t.Errorf("%s: failure %q, want one starting %q", name, failure, c.failure)
		case c.out != "" && out != c.out:
			t.Errorf("%s: rendered %q, want %q", name, out, c.out)
		}
	}
}
