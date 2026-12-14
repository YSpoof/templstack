// Package dotted has a dot in the last element of its import path, which
// the runtime escapes as %2e in the names of its functions.
package dotted

import "github.com/yspoof/templstack/ui"

// Proc is created by code of this package; the tests register a chain for
// it.
var Proc = ui.NewProc0("mw.dotted.proc", func(*ui.Cx) string { return "dotted" })
