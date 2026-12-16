// Package codetest is a program of one route tree, written as its generated
// routes_templstack.go would be, whose sections are behind middleware: a
// public root, account behind RequireUser, account/admin behind RequireAdmin
// inside it, account/users without middleware of its own, and staff behind
// RequireStaff. Each package registers an expression table that holds a
// string constant no other table holds, so the tests can tell which code an
// answer carries.
package codetest

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// Path is the import path of this package.
const Path = "github.com/yspoof/templstack/ui/internal/codetest"

// Document returns a page: the runtime's script element in the head, then
// body in the body.
func Document(body ...templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<!DOCTYPE html><html><head><title>codetest</title>"); err != nil {
			return err
		}
		if err := ui.Scripts().Render(ctx, w); err != nil {
			return err
		}
		if _, err := io.WriteString(w, "</head><body>"); err != nil {
			return err
		}
		for _, c := range body {
			if err := c.Render(ctx, w); err != nil {
				return err
			}
		}
		_, err := io.WriteString(w, "</body></html>")
		return err
	})
}
