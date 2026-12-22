package rx

import (
	"context"
	"fmt"

	"github.com/yspoof/templstack/internal/render"
)

// QueryHandle is URL state declared once, at package level, for a layout
// and the pages, error pages, inner layouts and components under it that
// share its key: a search box in a layout's header and the list a page
// filters by it. NewQueryState and NewQueryFlagState make one:
//
//	var Q = rx.NewQueryState("q", "")
//
// and each template declares the signal with {{ q := Q.Use(ctx) }}. Every
// Use of the handle in a render is the key's one declaration: the server
// starts each from the request as Query does, and the browser binds them
// all to one signal, which any of them may Get and Set. A direct Query or
// QueryFlag of the key, or another handle of it, in the same render panics
// as a key declared twice does. The generator writes a page's view from
// the handle's declaration, so its initial value is a constant.
type QueryHandle[T int | float64 | string | bool] struct{ *stateHandle[T] }

// SnapshotHandle is a snapshot (Snapshot) declared once, at package level,
// for a layout and the templates under it, as QueryHandle is URL state:
// var Draft = rx.NewSnapshotState("draft", ""), and {{ d := Draft.Use(ctx) }}.
type SnapshotHandle[T any] struct{ *stateHandle[T] }

// stateHandle is what a handle declares: the direct call it stands for,
// its key and initial value, and for a flag the presence rule. Its address
// is the handle's identity, which every copy of the handle shares.
type stateHandle[T any] struct {
	fn, key string
	initial T
	flag    bool
}

// NewQueryState returns the handle of Query(ctx, key, initial). It panics,
// when the package starts, for a key outside Query's key rule.
func NewQueryState[T int | float64 | string | bool](key string, initial T) QueryHandle[T] {
	return QueryHandle[T]{newHandle("NewQueryState", "Query", key, initial)}
}

// NewQueryFlagState returns the handle of QueryFlag(ctx, key), checked as
// NewQueryState's.
func NewQueryFlagState(key string) QueryHandle[bool] {
	h := newHandle("NewQueryFlagState", "QueryFlag", key, false)
	h.flag = true
	return QueryHandle[bool]{h}
}

// NewSnapshotState returns the handle of Snapshot(ctx, key, initial),
// checked as NewQueryState's.
func NewSnapshotState[T any](key string, initial T) SnapshotHandle[T] {
	return SnapshotHandle[T]{newHandle("NewSnapshotState", "Snapshot", key, initial)}
}

// newHandle checks key for the constructor ctor and returns the handle of
// the direct call fn.
func newHandle[T any](ctor, fn, key string, initial T) *stateHandle[T] {
	if !render.ValidStateKey(key) {
		panic(fmt.Sprintf("%s: key %q is not an ASCII letter followed by ASCII letters, digits, -, _ and ., at most 32 bytes", ctor, key))
	}
	return &stateHandle[T]{fn: fn, key: key, initial: initial}
}

// Use declares the handle's URL state in the render of ctx: Query's (or
// QueryFlag's) signal, whose binding is marked as the handle's.
func (h QueryHandle[T]) Use(ctx context.Context) Signal[T] {
	if h.flag {
		return urlState(ctx, h.fn, h.key, h.initial, func(raw string) T { return any(render.QueryHas(raw, h.key)).(T) }, h.stateHandle, "flag")
	}
	return urlState(ctx, h.fn, h.key, h.initial, func(raw string) T { return render.ReadQuery(raw, h.key, h.initial) }, h.stateHandle)
}

// Use declares the handle's snapshot in the render of ctx: Snapshot's
// signal, whose binding is marked as the handle's.
func (h SnapshotHandle[T]) Use(ctx context.Context) Signal[T] {
	return snapshot(ctx, h.key, h.initial, h.stateHandle)
}
