package ui

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// Placing a shard left at its zero value fails with a message that names
// the mistake, for each way of placing, instead of a nil dereference.
func TestZeroShardPlaced(t *testing.T) {
	var (
		none Shard0
		one  Shard1[int]
	)
	ctx := render.With(context.Background(), &render.Context{})
	for name, c := range map[string]interface {
		Render(context.Context, io.Writer) error
	}{
		"Component":  none.Component(),
		"Component1": one.Component(1),
		"Defer":      none.Defer(nil),
		"Lazy":       none.Lazy(nil),
	} {
		err := c.Render(ctx, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "a zero ui.Shard was placed") ||
			!strings.Contains(err.Error(), "assign it with ui.NewShard0 to ui.NewShard3 first") {
			t.Errorf("%s of a zero shard: %v", name, err)
		}
	}
}
