// Package widgets is another module: components written in Go that only
// seed a signal with their parameter, which the generator cannot read.
package widgets

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// Seed seeds a signal with start and shows only the signal.
func Seed(start int) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		s := rx.State(ctx, start)
		_, err := io.WriteString(w, "<i>"+string(rune('0'+s.Get()))+"</i>")
		return err
	})
}

// Panel is a component with a method that seeds a signal with its parameter.
type Panel struct{}

// Seed seeds a signal with start and shows only the signal.
func (Panel) Seed(start int) templ.Component {
	return Seed(start)
}
