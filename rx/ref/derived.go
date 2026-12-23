package ref

import (
	"context"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/internal/link"
)

// DerivedRef is rx.Derived for generated code: ref is the reference of the
// translated expression that computes the value in the browser, and
// captures are that expression's captures, in its parameter order, a form
// among them converted as every marker converts it (payloadCaptures). It
// panics on a capture of another render: the derived entry would carry its
// identity, nested where the markers' own check does not look.
func DerivedRef[T any](ctx context.Context, ref string, value T, captures ...any) rx.Computed[T] {
	if err := scriptServed(ctx, ref); err != nil {
		panic(err.Error())
	}
	if err := foreign(ctx, captures); err != nil {
		panic("rx.Derived: " + err.Error())
	}
	if err := checkCaptures(ref, captures); err != nil {
		panic("rx.Derived " + ref + ": " + err.Error())
	}
	c := rx.Derived(ctx, value)
	link.SetDerived(c, ref, payloadCaptures(ctx, ref, captures))
	return c
}
