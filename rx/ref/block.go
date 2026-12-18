package ref

import (
	"context"
	"encoding/json/v2"
	"io"

	"github.com/yspoof/templstack/internal/render"
)

// BlockOpen writes the start comment of a block, an if, a for or a switch
// that the browser renders again with the function ref, whose captures are
// captures: <!--ts% REF PAYLOAD-->, with the render's token. It opens the
// block's record of State and Ref identities in the render. Generated code calls it
// right before templ's code of the block.
func BlockOpen(ctx context.Context, w io.Writer, ref string, captures ...any) error {
	payload, err := bindingPayload(ctx, ref, captures)
	if err != nil {
		return err
	}
	start := render.CommentStart(ctx, "ts%", ref+" "+render.CommentEscaper.Replace(payload))
	render.Must(ctx, "rx").OpenBlock(liveBlock(ctx, start, captures))
	_, err = io.WriteString(w, start)
	return err
}

// BlockClose writes the end comment of the innermost block, with the JSON
// array of the identities of the State and Ref calls its body made, in call
// order, when there are any: <!--/ts%-->, or <!--/ts% [4,"2:1"]-->. Generated code calls it right
// after templ's code of the block.
func BlockClose(ctx context.Context, w io.Writer) error {
	end := render.CommentEnd(ctx, "ts%")
	if ids := render.Must(ctx, "rx").CloseBlock(); len(ids) > 0 {
		states, err := json.Marshal(ids)
		if err != nil {
			return err
		}
		end = end[:len(end)-len("-->")] + " " + render.CommentEscaper.Replace(string(states)) + "-->"
	}
	_, err := io.WriteString(w, end)
	return err
}

// RowsOpen writes the comment before a block's list of rows, the rows of a
// for loop the browser renders again one by one: <!--ts%r TOKEN -->.
// Generated code calls it right before templ's code of the loop.
func RowsOpen(ctx context.Context, w io.Writer) error {
	_, err := io.WriteString(w, render.CommentStart(ctx, "ts%r", ""))
	return err
}

// RowsClose writes the comment after a block's list of rows:
// <!--/ts%r TOKEN-->. Generated code calls it right after templ's code of
// the loop.
func RowsClose(ctx context.Context, w io.Writer) error {
	_, err := io.WriteString(w, render.CommentEnd(ctx, "ts%r"))
	return err
}
