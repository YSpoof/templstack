// Package public is a directory of the tree with middleware other than
// admin's.
package public

import "github.com/yspoof/templstack/ui"

// Create creates a procedure, for whichever package calls it.
func Create(name string) { ui.NewProc0(name, func(*ui.Cx) string { return "created" }) }
