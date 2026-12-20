package ref

import (
	"context"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/internal/link"
)

// SeedKeys is the generated form around a call of rx.State or rx.LiveState
// whose seed the generator classified (internal/templgen/statekeys.go): a
// constant seed (no keys) or one that reads the keys of URL state keys;
// site is the call's place, "HASH:N" (a hash of its package's import path
// and its template's name, and its order among that template's State
// calls): a State keeps a value only from one declared at the same site.
// With render.KeepState on, a State of the page region keeps its value
// across a navigation that changes a render key unless its seed reads a
// key that changed; one without this form starts again from its seed on
// every such navigation (browser/regionState.js). Off, it records only.
func SeedKeys[T any](s rx.Signal[T], site string, keys ...string) rx.Signal[T] {
	if rc, ok := link.Owner(s); ok {
		if id, _, ok := render.SignalOf(s); ok {
			rc.SeedKeys(id, site, keys)
		}
	}
	return s
}

// VaryIn is the generated statement at the start of a body of a template's
// if, else, for or switch case that holds a State, a component call, the
// children or a component value, and VaryOut the one at its end: a State
// made in between is unknown in member k (render.Context.Vary).
func VaryIn(ctx context.Context) { render.From(ctx).Vary(1) }

// VaryOut ends what VaryIn began.
func VaryOut(ctx context.Context) { render.From(ctx).Vary(-1) }
