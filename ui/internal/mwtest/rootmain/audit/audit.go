// Package audit is below the root package main and has no chain of its
// own: it takes the root's.
package audit

import "github.com/yspoof/templstack/ui"

// Audit is a procedure of a package below the root.
var Audit = ui.NewProc0("rootmain.audit", func(*ui.Cx) string { return "audited" })
