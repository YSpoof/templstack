package rx

import "context"

// StoredHandle is a storage signal declared once, at package level, for
// every layout, page and component that shares it: its kind, key and
// initial value. NewMemoryState, NewLocalState, NewSessionState and
// NewBroadcastState make one:
//
//	var Playing = rx.NewMemoryState("playing", "")
//
// and a template declares the signal with {{ playing := Playing.Use(ctx) }}.
// The generator writes a page's view from the handle's declaration, so its
// initial value is a constant or a literal built of constants.
type StoredHandle[T any] struct {
	fn, kind, key string
	initial       T
}

// NewMemoryState returns the handle of Memory(ctx, key, initial). It
// panics, when the package starts, for a key outside the storage key rule
// and an initial value outside the reactive vocabulary.
func NewMemoryState[T any](key string, initial T) StoredHandle[T] {
	return newStored("NewMemoryState", "Memory", "m", key, initial)
}

// NewLocalState returns the handle of LocalStorage(ctx, key, initial),
// checked as NewMemoryState's.
func NewLocalState[T any](key string, initial T) StoredHandle[T] {
	return newStored("NewLocalState", "LocalStorage", "l", key, initial)
}

// NewSessionState returns the handle of SessionStorage(ctx, key, initial),
// checked as NewMemoryState's.
func NewSessionState[T any](key string, initial T) StoredHandle[T] {
	return newStored("NewSessionState", "SessionStorage", "t", key, initial)
}

// NewBroadcastState returns the handle of Broadcast(ctx, key, initial),
// checked as NewMemoryState's.
func NewBroadcastState[T any](key string, initial T) StoredHandle[T] {
	return newStored("NewBroadcastState", "Broadcast", "b", key, initial)
}

// newStored checks key and initial for the constructor ctor and returns the
// handle of the declaration fn of kind.
func newStored[T any](ctor, fn, kind, key string, initial T) StoredHandle[T] {
	storageSignature(ctor, key, initial)
	return StoredHandle[T]{fn: fn, kind: kind, key: key, initial: initial}
}

// Use declares the handle's signal in the render of ctx: exactly the call
// of its kind with its key and initial value, Memory(ctx, key, initial) for
// one of NewMemoryState, so a direct call that agrees is the same signal.
func (s StoredHandle[T]) Use(ctx context.Context) Signal[T] {
	return storage(ctx, s.fn, s.kind, s.key, s.initial)
}
