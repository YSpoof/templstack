package main

import (
	"context"
	"time"

	"github.com/yspoof/templstack/ui"
)

// maxAge is how long the browser keeps the preference.
const maxAge = 365 * 24 * time.Hour

// themeOf returns the theme the request's cookie holds. The cookie comes
// from the browser, so anything but a known theme reads as the default.
func themeOf(ctx context.Context) string {
	switch theme := ui.Cookie(ctx, "theme"); theme {
	case "light", "dark":
		return theme
	}
	return "light"
}

// preferred reads the theme of the visitor's cookie: a resource, so that the
// browser renders the page as the server does.
var preferred = ui.NewResource0("cookies.preferred", func(cx *ui.Cx) (string, error) {
	return themeOf(cx), nil
})

// setTheme keeps the visitor's choice in a cookie: "light" or "dark" is
// remembered for a year, "" forgets the choice, anything else changes
// nothing. It answers the theme now in force. The framework gives the cookie
// its flags (HttpOnly, SameSite=Lax, and Secure with a __Host- name outside
// development mode); they are not options.
var setTheme = ui.NewProc1("cookies.setTheme", func(cx *ui.Cx, name string) string {
	switch name {
	case "light", "dark":
		ui.SetCookie(cx, "theme", name, maxAge)
	case "":
		ui.SetCookie(cx, "theme", "", -1)
	}
	return themeOf(cx)
})
