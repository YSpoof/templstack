package main

import (
	"strings"
	"unicode/utf8"

	"github.com/yspoof/templstack/ui"
)

// greet is a procedure: the page calls it from a click handler and it runs
// on the server. Its argument comes from the browser, so it is checked here.
var greet = ui.NewProc1("procedures.greet", func(cx *ui.Cx, name string) string {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "Write a name first."
	case utf8.RuneCountInString(name) > 40:
		return "That name is too long."
	}
	return "Hello, " + name + ", from the server."
})
