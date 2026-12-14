package integration

import (
	"context"
	"time"

	"github.com/yspoof/templstack/ui"
)

// ThemeInput is what the theme form sends: the value of the button
// pressed.
type ThemeInput struct{ Theme string }

// setTheme keeps the visitor's theme in a cookie for a year. A preference
// is set by a form, not while a page renders: a page renders for a
// prefetch too, without the visitor asking for anything.
var setTheme = ui.NewForm("integration.theme", func(cx *ui.Cx, in ThemeInput) error {
	if in.Theme != "light" && in.Theme != "dark" {
		return ui.Invalid("Theme", "is light or dark")
	}
	ui.SetCookie(cx, "theme", in.Theme, 365*24*time.Hour)
	return nil
})

// theme returns the visitor's theme: the cookie's, light by default.
func theme(ctx context.Context) string {
	if ui.Cookie(ctx, "theme") == "dark" {
		return "dark"
	}
	return "light"
}
