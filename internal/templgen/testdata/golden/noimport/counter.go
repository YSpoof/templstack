// Package noimport has a template that reads a signal without importing
// github.com/yspoof/templstack/rx.
package noimport

import (
	"context"

	"github.com/yspoof/templstack/rx"
)

func counter(ctx context.Context) rx.Signal[int] { return rx.State(ctx, 1) }
