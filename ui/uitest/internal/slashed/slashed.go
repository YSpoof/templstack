// Package slashed is a route tree for the tests of package uitest whose
// addresses end in a slash (//templstack:slash in app.templ): the guard of
// the page data request and the view navigation in such a tree. A public
// page (pub), a guarded one and the sign-in page its guard exempts by path
// (members), a parameter route (items) and a rest page (Files), each
// reading resources of its own package or of another. Regenerate its Go
// with
//
//	go run ./cmd/templstack generate ui/uitest/internal/slashed
package slashed
