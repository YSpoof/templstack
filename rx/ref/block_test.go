package ref_test

import (
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// renderBlock writes a block of ref with captures whose body runs body.
func renderBlock(t *testing.T, ctx context.Context, body func(), captures ...any) string {
	t.Helper()
	var b strings.Builder
	if err := ref.BlockOpen(ctx, &b, "0000000b.0", captures...); err != nil {
		t.Fatal(err)
	}
	body()
	if err := ref.BlockClose(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestBlockComments(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	token := render.From(ctx).Token()
	got := renderBlock(t, ctx, func() {}, "a-<b>&")
	payload := render.CommentEscaper.Replace(`["a-<b>&"]`)
	if want := "<!--ts% " + token + " 0000000b.0 " + payload + "--><!--/ts% " + token + "-->"; got != want || strings.ContainsAny(payload, "-<>&") {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	got = renderBlock(t, ctx, func() { rx.State(ctx, 1); rx.State(ctx, "x") })
	if want := "<!--ts% " + token + " 0000000b.0 []--><!--/ts% " + token + " [0,1]-->"; got != want {
		t.Errorf("with state: got  %s\nwant %s", got, want)
	}
}

func TestBlockCommentsWithoutTokens(t *testing.T) {
	render.MarkerTokens = false
	defer func() { render.MarkerTokens = true }()
	ctx := ui.NewContext(context.Background())
	if got, want := renderBlock(t, ctx, func() {}, 3), "<!--ts% 0000000b.0 [\"3\"]--><!--/ts%-->"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if got, want := renderBlock(t, ctx, func() { rx.State(ctx, false) }), "<!--ts% 0000000b.0 []--><!--/ts% [0]-->"; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// The comments around a list of rows: 78 bytes with a token, none per row.
func TestRowsComments(t *testing.T) {
	rows := func(ctx context.Context) string {
		var b strings.Builder
		if err := ref.RowsOpen(ctx, &b); err != nil {
			t.Fatal(err)
		}
		if err := ref.RowsClose(ctx, &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	ctx := ui.NewContext(context.Background())
	token := render.From(ctx).Token()
	if got, want := rows(ctx), "<!--ts%r "+token+" --><!--/ts%r "+token+"-->"; got != want || len(got) != 78 {
		t.Errorf("got  %s (%d bytes)\nwant %s", got, len(got), want)
	}
	render.MarkerTokens = false
	defer func() { render.MarkerTokens = true }()
	if got, want := rows(ui.NewContext(context.Background())), "<!--ts%r --><!--/ts%r-->"; got != want {
		t.Errorf("without tokens: got %s, want %s", got, want)
	}
}

// State records into the innermost open block only, and outside any block
// nowhere.
func TestBlockStateRecords(t *testing.T) {
	render.MarkerTokens = false
	defer func() { render.MarkerTokens = true }()
	ctx := ui.NewContext(context.Background())
	rx.State(ctx, 0) // 0, outside
	var inner string
	outer := renderBlock(t, ctx, func() {
		rx.State(ctx, 0)                                         // 1
		inner = renderBlock(t, ctx, func() { rx.State(ctx, 0) }) // 2
		rx.State(ctx, 0)                                         // 3
	})
	if want := "<!--ts% 0000000b.0 []--><!--/ts% [2]-->"; inner != want {
		t.Errorf("inner: got %s, want %s", inner, want)
	}
	if !strings.HasSuffix(outer, "<!--/ts% [1,3]-->") {
		t.Errorf("outer: got %s", outer)
	}
	if ids := render.From(ctx).CloseBlock(); ids != nil {
		t.Errorf("no block is open, got %v", ids)
	}
}

// A Ref records its identity in the open block as State does, in call
// order, so that the browser's render of the body adopts both; a Derived
// does not (the browser recomputes it).
func TestBlockRefRecords(t *testing.T) {
	render.MarkerTokens = false
	defer func() { render.MarkerTokens = true }()
	ctx := ui.NewContext(context.Background())
	rx.Ref(ctx) // 0, outside
	got := renderBlock(t, ctx, func() {
		rx.Ref(ctx)        // 1
		rx.State(ctx, 0)   // 2
		rx.Derived(ctx, 0) // 3
		rx.Ref(ctx).Attr() // 4
	})
	if want := "<!--ts% 0000000b.0 []--><!--/ts% [1,2,4]-->"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// A capture the payload cannot carry fails the block's render.
func TestBlockBadCapture(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	if err := ref.BlockOpen(ctx, &b, "0000000b.0", make(chan int)); err == nil || b.Len() != 0 {
		t.Errorf("got %v, wrote %q", err, b.String())
	}
}
