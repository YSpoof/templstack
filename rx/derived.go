package rx

import (
	"context"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/internal/link"
)

func init() {
	render.DerivedOf = func(c any) (render.ID, any, string, []any, bool) {
		d, ok := c.(derivedCapture)
		if !ok {
			return render.ID{}, nil, "", nil, false
		}
		id, value, ref, captures := d.derived()
		return id, value, ref, captures, true
	}
	link.SetDerived = func(c any, ref string, captures []any) {
		c.(derivedSetter).setRef(ref, captures)
	}
}

// derivedSetter is implemented by every Computed[T], for ref.DerivedRef.
type derivedSetter interface {
	setRef(ref string, captures []any)
}

func (c Computed[T]) setRef(ref string, captures []any) {
	c.state.ref, c.state.captures = ref, captures
}

// Computed is a value derived from signals. On the server it holds the
// value it was created with; in the browser it is recomputed from its
// expression whenever a signal the expression reads changes. Expressions can
// only read it.
type Computed[T any] struct {
	state *derivedState[T]
}

type derivedState[T any] struct {
	id       render.ID
	rc       *render.Context // the render that created it, as for a signal
	value    T
	ref      string
	captures []any
}

// Derived returns a derived value of the render that ctx belongs to,
// holding value, with an identity taken as State takes one. The generator
// rewrites Derived(ctx, expr) into ref.DerivedRef, which tells the browser how
// to recompute it; a Derived that was not rewritten is written into the page
// as a signal entry holding value, so in the browser it stays constant.
func Derived[T any](ctx context.Context, value T) Computed[T] {
	rc, id := render.NextID(ctx, "rx.Derived")
	return Computed[T]{state: &derivedState[T]{id: id, rc: rc, value: value}}
}

// Get returns the current value.
func (c Computed[T]) Get() T {
	return c.state.value
}

// Peek returns the current value, as Get does, without following it: see
// Signal.Peek. Nothing shows a later change of a peeked value unless you
// write it, with an Effect.
func (c Computed[T]) Peek() T {
	return c.state.value
}

func (c Computed[T]) owner() *render.Context { return c.state.rc }

// derivedCapture is implemented by every Computed[T], so that the payload
// writer recognizes a derived value whatever its type. Computed has no
// capture method: it must not look like a signal, or a referenced derived
// value would be written as a constant.
type derivedCapture interface {
	derived() (id render.ID, value any, ref string, captures []any)
}

// derived returns what the payload entry needs; ref is empty for a Derived
// that `templstack generate` did not rewrite.
func (c Computed[T]) derived() (id render.ID, value any, ref string, captures []any) {
	return c.state.id, c.state.value, c.state.ref, c.state.captures
}
