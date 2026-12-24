package models

import "github.com/yspoof/templstack/rx"

// Reset sets a signal of any kind but URL state.
func Reset[T any](p rx.Signal[T], to T) { p.Set(to) }
