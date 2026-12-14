// Package realmisc is a feature package of the real ui that no tree
// attaches: the golden tree reallan imports it as realattach imports
// realfeature, without the directive.
package realmisc

import "github.com/yspoof/templstack/ui"

// Ping is a procedure of no tree.
var Ping = ui.NewProc0("realmisc.ping", func(*ui.Cx) string { return "misc" })
