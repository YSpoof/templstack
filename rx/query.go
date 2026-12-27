package rx

import (
	"context"
	"fmt"
	"reflect"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/internal/link"
)

func init() {
	render.BindingOf = func(c any) []any {
		if s, ok := c.(interface{ binding() []any }); ok {
			return s.binding()
		}
		return nil
	}
	link.RenderKey = func(c any) {
		if s, ok := c.(interface{ renderKey() }); ok {
			s.renderKey()
		}
	}
}

func (s Signal[T]) binding() []any { return s.state.binding }

// renderKey adds "render" to the binding of URL state (link.RenderKey) and
// holds the signal for the page's table, which then carries its entry
// although no marker reads it.
func (s Signal[T]) renderKey() {
	if len(s.state.binding) > 0 && s.state.binding[0] == "q" {
		s.state.binding = append(s.state.binding, "render")
		s.state.rc.HoldRenderKey(s)
	}
}

// Query returns a signal of the render, like State, whose value lives in the
// page URL's query under key: {{ q := Query(ctx, "q", "") }}. The server
// starts it from the page request's URL when exactly one pair carries key
// and its value is in the type's text form (an int or a float64 in
// canonical form, a bool as true or false), else from initial; the browser
// writes changes back to the address, replacing the entry, and back and
// forward set it again. A Set while the server renders panics: the address
// would not follow (docs/expressions.md). key is an ASCII letter, then ASCII letters, digits,
// "-", "_" and ".", at most 32 bytes, declared once per page; a layout and
// its pages share one through a handle (NewQueryState). URL state
// belongs to the page render: inside a shard Query panics; declare it in
// the page and pass the signal to the shard as an argument.
func Query[T int | float64 | string | bool](ctx context.Context, key string, initial T) Signal[T] {
	return urlState(ctx, "Query", key, initial, func(raw string) T { return render.ReadQuery(raw, key, initial) }, nil)
}

// QueryFlag returns a bool signal of URL state, like Query, read by the
// presence of key: {{ add := QueryFlag(ctx, "add") }} is true on /?add=,
// /?add, /?add=1 and /?add=false, false on /. A key Query would not read
// (several pairs, a value over 1024 bytes) reads false. Set(true) writes
// key= unless the address already reads true (/?add=1 stays); Set(false)
// removes every pair of key. Its key and place follow Query's rules, and one key is
// declared once, by Query or by QueryFlag.
func QueryFlag(ctx context.Context, key string) Signal[bool] {
	return urlState(ctx, "QueryFlag", key, false, func(raw string) bool { return render.QueryHas(raw, key) }, nil, "flag")
}

// urlState declares URL state for fn (Query, QueryFlag), or for the
// handle by (QueryHandle, nil for a direct call): the checks of pageState,
// the value read from the page request's raw query, and the binding
// ["q", key, initial, extra...], with "shared" after for a handle's.
func urlState[T int | float64 | string | bool](ctx context.Context, fn, key string, initial T, read func(raw string) T, by any, extra ...any) Signal[T] {
	s := pageState(ctx, fn, "URL state", "q", key, initial, by)
	if r := s.state.rc.Request; r != nil {
		s.state.value = read(r.URL.RawQuery)
		s.state.rc.MarkURL(s.state.id) // the frame digest leaves it out
	}
	entry, _, _ := render.ScalarEntry(reflect.ValueOf(initial))
	s.state.binding = shared(append([]any{"q", key, entry}, extra...), by)
	return s
}

// shared returns binding with the word "shared" after it when a handle
// declares it (by not nil): the browser binds every such binding of one
// kind and key to one signal.
func shared(binding []any, by any) []any {
	if by == nil {
		return binding
	}
	return append(binding, "shared")
}

// checkStateKey panics, for fn, a declaration or a handle's constructor, at
// a key outside the rule of render.ValidStateKey.
func checkStateKey(fn, key string) {
	if !render.ValidStateKey(key) {
		panic(fmt.Sprintf("%s: key %q is not an ASCII letter followed by ASCII letters, digits, -, _ and ., at most 32 bytes", fn, key))
	}
}

// sharedWith names, for fn, the constructor of the handle a key is shared
// through.
var sharedWith = map[string]string{"Query": "NewQueryState(KEY, INITIAL)", "QueryFlag": "NewQueryFlagState(KEY)", "Snapshot": "NewSnapshotState(KEY, INITIAL)"}

// pageState returns a signal, as State, for the state fn declares under key
// in the page render, of kind ("q" URL state, "s" a snapshot), which what
// names in the message, through the handle by (nil for a direct call): it
// panics on a key outside the rule of render.ValidStateKey, inside a shard,
// and on a key the page declared already for the kind, unless by declared
// it: another handle asks for one handle, a direct call for one
// declaration or one handle.
func pageState[T any](ctx context.Context, fn, what, kind, key string, initial T, by any) Signal[T] {
	checkStateKey(fn, key)
	s := State(ctx, initial)
	rc := s.state.rc
	if s.state.id.InShard() || rc.ShardRender {
		panic(fmt.Sprintf("%s declares %s %q inside shard instance %s; declare it in the page and pass the signal as an argument", fn, what, key, s.state.id.Instance))
	}
	switch ok, first := rc.DeclareStateBy(kind, key, by); {
	case ok:
	case by != nil && first != nil:
		panic(fmt.Sprintf("%s: key %q declared twice in this page, by two handles: a key names one signal, which one handle declares; declare one handle for the key at package level and use it in each template", fn, key))
	default:
		panic(fmt.Sprintf("%s: key %q declared twice in this page; declare it once and pass the signal, or share it through one handle: var H = rx.%s at package level, and H.Use(ctx) in each template", fn, key, sharedWith[fn]))
	}
	return s
}
