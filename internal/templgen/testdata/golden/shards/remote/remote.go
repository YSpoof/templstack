// Package remote has a shard that package shards refreshes from a handler.
package remote

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// Board is a shard of another package.
var Board = ui.NewShard0("templgenTest.board", func() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error { return nil })
})
