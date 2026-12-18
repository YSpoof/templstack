package nojsfunc

import (
	"context"
	"io"

	"github.com/a-h/templ"
)

// Card is a component written in Go whose Render has a pointer receiver.
type Card struct{}

// Render renders the clicker.
func (c *Card) Render(ctx context.Context, w io.Writer) error { return Clicker().Render(ctx, w) }

// Holder holds a component of a concrete type in a field.
type Holder struct{ Body templ.ComponentFunc }

// Pairs are attributes of a type of their own.
type Pairs struct{}

// Items returns no attribute.
func (Pairs) Items() []templ.KeyValue[string, any] { return nil }

var card Card

var holder = Holder{Body: templ.ComponentFunc(func(ctx context.Context, w io.Writer) error { return Clicker().Render(ctx, w) })}

var pairs Pairs
