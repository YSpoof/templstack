package account

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// BlockConstant is the string that only the function of Block holds.
const BlockConstant = "accountBlockConstant7a2d"

// The table of this file holds a block's function, as the generator writes
// one (internal/templgen/blockjs.go): if open { <p>BlockConstant</p> }.
func init() {
	gen.RegisterScript("a0000012", `[[(open) => (b) => (open.get() ? "<p>`+BlockConstant+`</p>" : ""), ["sb"]]]`)
}

// Block writes a block of the package over its own state, closed, as the
// generated code does.
func Block() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		open := rx.State(ctx, false)
		if err := ref.BlockOpen(ctx, w, "a0000012.0", open); err != nil {
			return err
		}
		return ref.BlockClose(ctx, w)
	})
}
