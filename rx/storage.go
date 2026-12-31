package rx

import (
	"context"
	"fmt"
	"reflect"

	"github.com/yspoof/templstack/internal/render"
)

// LocalStorage returns a signal of the render whose value lives in the
// browser's localStorage under key, as the JSON of its wire encoding:
// {{ favs := LocalStorage(ctx, "favorites", []string{}) }}. The server never
// knows it: it renders initial, and the browser shows the stored value once
// the page is bound; html[data-templstack-stored] tells CSS that it is. A
// value equal to initial removes the key. key is an ASCII letter, then
// ASCII letters, digits, ".", "_", "-" and ":", at most 64 bytes, not
// starting with "templstack"; a constant is checked at generation, a key
// computed at render ("lead:sent:" + id) by the render. It may be declared
// anywhere (page, layout, component, shard content); every declaration of
// one key in a page is one signal in the browser, and they must agree on
// type and initial value. A shard that takes it as an argument is placed
// with Defer or Lazy. Never keep a secret in one: any script of the origin
// reads it.
func LocalStorage[T any](ctx context.Context, key string, initial T) Signal[T] {
	return storage(ctx, "LocalStorage", "l", key, initial)
}

// SessionStorage is LocalStorage in the tab's sessionStorage: the value
// lasts as long as the tab.
func SessionStorage[T any](ctx context.Context, key string, initial T) Signal[T] {
	return storage(ctx, "SessionStorage", "t", key, initial)
}

// Memory is LocalStorage kept in no storage, for client-only state that a
// layout and its pages share, such as the track that plays: every
// declaration of key in a document (layouts, pages, components) is one
// signal, whose value lasts until the document loads again. It survives
// every navigation without a document load, also one whose page the server
// renders; nothing is written to localStorage or sessionStorage. The server
// renders initial, and only the browser sets it: in an event handler or an
// Effect. Its keys are not those of the two storage kinds.
func Memory[T any](ctx context.Context, key string, initial T) Signal[T] {
	return storage(ctx, "Memory", "m", key, initial)
}

// Broadcast is Memory shared by every open tab of the origin, for state that
// all of them show, such as a cart's count: {{ cart := Broadcast(ctx, "cart",
// 0) }}. The server renders initial, and only the browser sets it: in an
// event handler or an Effect; the other tabs then show the new value too. A
// tab opened later takes the value the open tabs hold. No storage
// keeps it: the value lasts while a tab that declared it stays open, and a
// document load in the only such tab starts from initial. key follows
// LocalStorage's rule, and is none of a storage kind's or of Memory's. It
// may be declared anywhere (page, layout, component, shard content); every
// declaration of one key in a page is one signal in the
// browser, and they must agree on type and initial value. A shard that takes
// it as an argument is placed with Defer or Lazy. In a browser without
// BroadcastChannel the value stays in its tab. Never keep a secret in one:
// any script of the origin reads it.
func Broadcast[T any](ctx context.Context, key string, initial T) Signal[T] {
	return storage(ctx, "Broadcast", "b", key, initial)
}

// Leader returns a signal that is true in one open tab of the origin for each
// name (the aim, not a guarantee: see the end), for what only one tab should
// do, such as playing a sound: {{ leads := Leader(ctx, "player") }}. The
// server renders false, and the browser alone sets it: true once this tab
// leads, for as long as a page on screen declares the name; then another tab
// does. A hidden tab may lead, and a hidden page runs no interval, poll or
// live connection: it is not for work that must go on while the leading tab is
// out of sight. No code sets it: on the server Set and SetOptimistic panic,
// `templstack generate` refuses them, and a Bind, on one it sees declared, and
// the browser refuses a write, reports it once and keeps the value. name
// follows LocalStorage's key rule, and names nothing but a leader. It may be
// declared anywhere (page, layout, component, shard content); every
// declaration of one name in a page is one signal in the browser. A shard that
// takes it as an argument is placed with Defer or Lazy. A tab in the
// back-forward cache does not lead. In a browser without Web Locks, which need
// HTTPS or localhost, every tab leads; another script of the origin can take
// the lock, and a tab the browser froze may keep it.
func Leader(ctx context.Context, name string) Signal[bool] {
	return storage(ctx, "Leader", "e", name, false)
}

// storage declares a storage signal for fn of kind ("l", "t", "m", "b",
// "e"): the key rule, the type and size of initial, the agreement of the
// render's declarations of key, and the binding [kind, key].
func storage[T any](ctx context.Context, fn, kind, key string, initial T) Signal[T] {
	sig := storageSignature(fn, key, initial)
	// Not State: the value is the browser's alone, so the signal is neither
	// started from a value a shard request sent nor held for the table.
	rc, id := render.NextState(ctx, reflect.TypeFor[T]())
	if !rc.DeclareStorage(kind, key, sig) {
		panic(fmt.Sprintf("%s: key %.80q declared in this render with another type or initial value; every declaration of a key must agree", fn, key))
	}
	return Signal[T]{state: &signalState[T]{id: id, rc: rc, value: initial, binding: []any{kind, key}}}
}

// storageSignature returns the signature of initial (render.StorageSignature)
// and panics, for fn, at a key outside the key rule and at an initial value
// that cannot be stored.
func storageSignature[T any](fn, key string, initial T) string {
	// %.80q: a key computed from a request may be of any length; 80 runes
	// show more than every valid key.
	if !render.ValidStorageKey(key) {
		panic(fmt.Sprintf("%s: key %.80q is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack", fn, key))
	}
	sig, err := render.StorageSignature(reflect.ValueOf(&initial).Elem())
	if err != nil {
		panic(fmt.Sprintf("%s: key %.80q: %v", fn, key, err))
	}
	return sig
}
