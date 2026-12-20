// Package link connects package rx with package rx/ref, which holds the
// forms that generated code writes. ref imports rx for its types; what it
// needs of their unexported parts, rx gives through these functions, which
// it sets when it is initialized. Nothing else may use them.
package link

import "github.com/yspoof/templstack/internal/render"

var (
	// Owner reports the render that created c, when c is a signal or a
	// derived value.
	Owner func(c any) (rc *render.Context, ok bool)
	// SetDerived gives the derived value c, made by rx.Derived, the
	// reference of its translated expression and that expression's
	// captures.
	SetDerived func(c any, ref string, captures []any)
	// RenderKey marks the URL state c, made by rx.Query or rx.QueryFlag, as
	// a render key: its binding carries "render".
	RenderKey func(c any)
)
