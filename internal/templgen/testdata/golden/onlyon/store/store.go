// Package store holds the state of the templates of onlyon.
package store

import (
	"context"

	"github.com/yspoof/templstack/rx"
)

// Counter returns a new signal of the render in ctx.
func Counter(ctx context.Context) rx.Signal[int] { return rx.State(ctx, 0) }
