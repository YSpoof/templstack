// Package indirectstate reaches signals through a method and a slice.
package indirectstate

import (
	"context"

	"github.com/yspoof/templstack/rx"
)

type store struct{ count rx.Signal[int] }

// Count returns the store's signal.
func (s store) Count() rx.Signal[int] { return s.count }

func newStore(ctx context.Context) store { return store{rx.State(ctx, 1)} }
