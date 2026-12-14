// Package administrators is beside admin, not below it, though its import
// path starts with admin's: it is outside every route tree.
package administrators

import "github.com/yspoof/templstack/ui"

// Open returns "open".
var Open = ui.NewProc0("mw.administrators.open", func(*ui.Cx) string { return "open" })
