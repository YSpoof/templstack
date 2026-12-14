// Package procs calls procedures from templates.
package procs

import "github.com/yspoof/templstack/ui"

// Double has the same name as procpkg.Double, but lives in this package.
var Double = ui.NewProc1("templgenTest.localDouble", func(cx *ui.Cx, n int) int { return n * 2 })
