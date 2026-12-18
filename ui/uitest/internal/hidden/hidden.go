// Package hidden is a route tree for the tests of a hidden directory: the
// middleware of admin answers an anonymous visitor, one without the cookie
// user, with ui.ErrorPage and 404, so that its pages answer as paths that
// name none. Regenerate its Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/hidden
package hidden
