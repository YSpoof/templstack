// Package nojsgocalls has csr=false pages that call Go functions returning
// components: the interface, templ.ComponentFunc and a pointer to a named
// type with a Render method; and one page that calls a template.
package nojsgocalls

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// Card is a component written in Go whose Render has a pointer receiver.
type Card struct{}

// Render renders a paragraph.
func (c *Card) Render(ctx context.Context, w io.Writer) error {
	_, err := io.WriteString(w, "<p>card</p>")
	return err
}

func iface() templ.Component { return templ.NopComponent }

func funcValue() templ.ComponentFunc {
	return func(ctx context.Context, w io.Writer) error { return nil }
}

func pointer() *Card { return &Card{} }
