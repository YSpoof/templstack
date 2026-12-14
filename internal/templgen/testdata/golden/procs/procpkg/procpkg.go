// Package procpkg declares a procedure that another package's template
// calls.
package procpkg

import "github.com/yspoof/templstack/ui"

// Double is a procedure of another package.
var Double = ui.NewProc1("templgenTest.double", func(cx *ui.Cx, n int) int { return n * 2 })
