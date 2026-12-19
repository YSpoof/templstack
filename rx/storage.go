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

// storage declares a storage signal for fn of kind ("l", "t", "m"): the key
// rule, the type and size of initial, the agreement of the render's
// declarations of key, and the binding [kind, key].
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
