// Package procpkg declares a procedure that other testdata packages call as
// procpkg.Double. It is type-checked only, never run: NewProc1 registers the
// procedure, which a test must not do.
package procpkg

import "github.com/yspoof/templstack/ui"

// Double returns twice its argument.
var Double = ui.NewProc1("procpkg.double", func(cx *ui.Cx, n int) int { return n * 2 })

// Latest is a resource of another package, type-checked only.
var Latest ui.Resource0[int]

// Opts holds a form, so it cannot be captured as a whole.
var Opts struct {
	Form ui.Form[struct{ Email string }]
	Name string
}

// Size can be captured as a whole.
var Size struct{ Width int }

// Limit is a variable of another package.
var Limit = 10

// Static is a file set of another package, type-checked only (FileURL).
var Static *ui.FileSet
