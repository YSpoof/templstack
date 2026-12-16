package ref

import (
	"context"

	"github.com/yspoof/templstack/internal/render"
)

// Consumed returns ctx marked for a resource read whose value the browser
// follows: the generator writes res.Get(templstackref.Consumed(ctx), ...)
// for a read in a reactive expression, a derived value, an Effect's value
// or a block, header or body. Such a
// read is carried, its arguments and its whole result, in the page's or
// shard answer's table, so the browser binds without asking; a read with
// the plain ctx never is.
func Consumed(ctx context.Context) context.Context { return render.WithConsumer(ctx) }
