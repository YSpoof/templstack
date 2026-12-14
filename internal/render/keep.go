package render

import "strings"

// KeepAttribute is the attribute rx.Keep writes: the render's token, then
// the names of the list form, separated by single spaces.
const KeepAttribute = "data-templstack-keep"

// KeepName reports whether the list form of rx.Keep keeps the attribute
// name: presentation state a visitor changes (class, hidden, open, aria-*
// but aria-current, data-* but the framework's: every name starting with
// data-ts or data-templstack), never where a link goes, what loads or runs,
// or what a form sends. A name is lower case: letters, digits and hyphens,
// and an aria- or data- prefix needs more after it. The browser's rule is
// keepable in browser/keep.js; browser/testdata/names.json (keepNames) pins
// both.
func KeepName(name string) bool {
	if name == "" || strings.Trim(name, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
		return false
	}
	switch {
	case name == "class", name == "hidden", name == "open":
		return true
	case strings.HasPrefix(name, "aria-"):
		return len(name) > len("aria-") && name != "aria-current"
	case strings.HasPrefix(name, "data-"):
		return len(name) > len("data-") && !strings.HasPrefix(name, "data-ts") && !strings.HasPrefix(name, "data-templstack")
	}
	return false
}
