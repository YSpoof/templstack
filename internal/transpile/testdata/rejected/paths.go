package rejected

import (
	"github.com/yspoof/templstack/internal/transpile/testdata/procpkg"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// FieldOptions cannot be captured as a whole, so its field paths are
// captured one by one; these are the paths that still cannot be.
type FieldOptions struct {
	Form   ui.Form[struct{ Email string }]
	Value  rx.Signal[string]
	Save   ui.Proc1[string, int]
	Nested Nested
	Ptr    *Nested
	Fn     func() int
	Count  int
	secret string
}

// Nested holds a form: no value either.
type Nested struct {
	Form ui.Form[struct{ Email string }]
	Name string
}

// EmbeddedPointer promotes the fields of Nested through a pointer.
type EmbeddedPointer struct {
	*Nested
	Value rx.Signal[string]
}

// Size could be captured as a whole, but not through a pointer.
type Size struct{ Width int }

var (
	opts  FieldOptions
	popts *FieldOptions
	eptr  EmbeddedPointer
	psize *Size
	// peekRows are signals a Peek's receiver would index.
	peekRows []rx.Signal[int]
)

func options() FieldOptions { return opts }

// Paths lists field paths that cannot be captured.
var Paths = []any{
	func() string { return popts.Value.Get() },                          // want "reading popts.Value through a pointer is not supported in a reactive expression; pass the struct by value, or the field itself as a parameter"
	func() int { return peekRows[count.Get()].Peek() },                  // want "indexing a []rx.Signal[int] is not supported in a reactive expression"
	func() string { return popts.Value.Peek() },                         // want "reading popts.Value through a pointer is not supported in a reactive expression; pass the struct by value, or the field itself as a parameter"
	func() string { return opts.Ptr.Name },                              // want "reading opts.Ptr.Name through a pointer"
	func() bool { return opts.Nested == opts.Nested },                   // want "capturing opts.Nested of type rejected.Nested with the field Form of type ui.Form[struct{Email string}] is not supported in a reactive expression; read a field of it"
	func() any { return opts.Form },                                     // want "using the form opts.Form except to read Error, Pending, Failed, Progress, Sent or Total"
	func() any { return opts.Save },                                     // want "using the procedure opts.Save except to call Call"
	func() int { return opts.Fn() },                                     // want "calling opts.Fn"
	func() string { return opts.secret },                                // want "reading a field of rejected.FieldOptions with the unexported field secret of rejected.FieldOptions"
	func() string { return options().Form.Error("Email") },              // want "reading options().Form, which is no field path of a variable, is not supported in a reactive expression; read it from a parameter or a variable, as o.Form"
	func() { opts.Value = rx.Signal[string]{} },                         // want "assigning to captured variable opts"
	func() { opts.Count++ },                                             // want "assigning to captured variable opts"
	func() { opts.Count += 2 },                                          // want "assigning to captured variable opts"
	func() string { return eptr.Name },                                  // want "reading eptr.Name through a pointer is not supported in a reactive expression; pass the struct by value, or the field itself as a parameter"
	func() int { return psize.Width },                                   // want "reading psize.Width through a pointer is not supported in a reactive expression; pass the struct by value, or the field itself as a parameter"
	func() string { return procpkg.Opts.Form.Error(procpkg.Opts.Name) }, // want "reading procpkg.Opts.Form, a field of a variable of another package, is not supported in a reactive expression; pass it as a parameter or read it through a variable of this package"
	func() int { return procpkg.Size.Width },                            // want "reading procpkg.Size.Width, a field of a variable of another package"
}
