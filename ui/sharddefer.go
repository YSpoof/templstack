package ui

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// deferral is how a shard placed later is placed in a page render: the word
// its start comment carries and the component shown until it loads.
type deferral struct {
	word     string
	fallback templ.Component
}

// place writes the shard's comments, marked with the deferral's word, with
// the fallback between them. The fallback renders in ctx, the scope around
// the shard: a signal it creates is never sent as state of the shard. words
// are the shard's option words, written after the deferral's.
func (d *deferral) place(ctx context.Context, w io.Writer, name, instance string, words []string, payload string) error {
	return writeShard(ctx, w, name, instance, append([]string{d.word}, words...), payload, func() error {
		if d.fallback == nil {
			return nil
		}
		return d.fallback.Render(ctx, w)
	})
}

// skip renders the fallback into nothing, in a render again where the shard
// renders in place: signal identities and shard instances after it advance
// as on the page, so a later signal keeps the identity the visitor's value
// is sent under. The fallback's work runs again on every render again of the
// enclosing shard. Its captures are not recorded in the answer's signal
// table: no marker of the answer refers to them.
func (d *deferral) skip(ctx context.Context) error {
	if d.fallback == nil {
		return nil
	}
	defer render.From(ctx).PauseTable()()
	return d.fallback.Render(ctx, io.Discard)
}

// Defer places the shard like Component, but a page renders fallback in its
// place (nil: nothing) and never calls the shard's function; the browser
// asks for the shard as soon as the page is bound and shows the answer in
// place of the fallback. Without JavaScript the fallback stays. Inside a
// shard's render again, Defer renders like Component.
func (s Shard0) Defer(fallback templ.Component) templ.Component {
	return placeShardAs(s.name, nil, s.fn, &deferral{"defer", fallback})
}

// Defer places the shard, loaded once the page is bound. See Shard0.Defer.
func (s Shard1[A]) Defer(a A, fallback templ.Component) templ.Component {
	return placeShardAs(s.name, []any{a}, func() templ.Component { return s.fn(a) }, &deferral{"defer", fallback})
}

// Defer places the shard, loaded once the page is bound. See Shard0.Defer.
func (s Shard2[A, B]) Defer(a A, b B, fallback templ.Component) templ.Component {
	return placeShardAs(s.name, []any{a, b}, func() templ.Component { return s.fn(a, b) }, &deferral{"defer", fallback})
}

// Defer places the shard, loaded once the page is bound. See Shard0.Defer.
func (s Shard3[A, B, C]) Defer(a A, b B, c C, fallback templ.Component) templ.Component {
	return placeShardAs(s.name, []any{a, b, c}, func() templ.Component { return s.fn(a, b, c) }, &deferral{"defer", fallback})
}

// Lazy places the shard as Defer does, but the browser loads it when its
// fallback comes near the viewport: give the fallback an element with the
// height the content will have. Without an element in the fallback, or in a
// browser without IntersectionObserver, it loads when the page is bound.
// Inside a shard's render again, Lazy renders like Component.
func (s Shard0) Lazy(fallback templ.Component) templ.Component {
	return placeShardAs(s.name, nil, s.fn, &deferral{"lazy", fallback})
}

// Lazy places the shard, loaded when seen. See Shard0.Lazy.
func (s Shard1[A]) Lazy(a A, fallback templ.Component) templ.Component {
	return placeShardAs(s.name, []any{a}, func() templ.Component { return s.fn(a) }, &deferral{"lazy", fallback})
}

// Lazy places the shard, loaded when seen. See Shard0.Lazy.
func (s Shard2[A, B]) Lazy(a A, b B, fallback templ.Component) templ.Component {
	return placeShardAs(s.name, []any{a, b}, func() templ.Component { return s.fn(a, b) }, &deferral{"lazy", fallback})
}

// Lazy places the shard, loaded when seen. See Shard0.Lazy.
func (s Shard3[A, B, C]) Lazy(a A, b B, c C, fallback templ.Component) templ.Component {
	return placeShardAs(s.name, []any{a, b, c}, func() templ.Component { return s.fn(a, b, c) }, &deferral{"lazy", fallback})
}
