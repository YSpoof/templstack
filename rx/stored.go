package rx

import "context"

// Stored is a storage signal declared once, at package level, for every
// layout, page and component that shares it: its kind, key and initial
// value. NewMemory, NewLocal and NewSession make one:
//
//	var Playing = rx.NewMemory("playing", "")
//
// and a template declares the signal with {{ playing := Playing.Use(ctx) }}.
// The generator writes a page's view from the handle's declaration, so its
// initial value is a constant or a literal built of constants.
type Stored[T any] struct {
	fn, kind, key string
	initial       T
}

// NewMemory returns the handle of Memory(ctx, key, initial). It panics,
// when the package starts, for a key outside the storage key rule and an
// initial value outside the reactive vocabulary.
func NewMemory[T any](key string, initial T) Stored[T] {
	return newStored("NewMemory", "Memory", "m", key, initial)
}

// NewLocal returns the handle of LocalStorage(ctx, key, initial), checked
// as NewMemory's.
func NewLocal[T any](key string, initial T) Stored[T] {
	return newStored("NewLocal", "LocalStorage", "l", key, initial)
}

// NewSession returns the handle of SessionStorage(ctx, key, initial),
// checked as NewMemory's.
func NewSession[T any](key string, initial T) Stored[T] {
	return newStored("NewSession", "SessionStorage", "t", key, initial)
}

// newStored checks key and initial for the constructor ctor and returns the
// handle of the declaration fn of kind.
func newStored[T any](ctor, fn, kind, key string, initial T) Stored[T] {
	storageSignature(ctor, key, initial)
	return Stored[T]{fn: fn, kind: kind, key: key, initial: initial}
}

// Use declares the handle's signal in the render of ctx: exactly the call
// of its kind with its key and initial value, Memory(ctx, key, initial) for
// one of NewMemory, so a direct call that agrees is the same signal.
func (s Stored[T]) Use(ctx context.Context) Signal[T] {
	return storage(ctx, s.fn, s.kind, s.key, s.initial)
}
