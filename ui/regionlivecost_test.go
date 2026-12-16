package ui

import (
	"context"
	"io"
	"strconv"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// liveRows is a layout's block over live state with n rows, each with a
// reactive text over the live state; cuts gets the number of cuts the
// render noted once the block closed.
func liveRows(n int, cuts *int) templ.Component {
	return part(func(ctx context.Context, w io.Writer) error {
		pos := rx.LiveState(ctx, strconv.Itoa(n))
		if err := ref.BlockOpen(ctx, w, "0000000a.9", pos); err != nil {
			return err
		}
		for i := range n {
			if err := ref.TextRef("0000000a.5", pos.Get()+strconv.Itoa(i), pos, i).Render(ctx, w); err != nil {
				return err
			}
		}
		err := ref.BlockClose(ctx, w)
		*cuts = len(render.From(ctx).Cuts())
		return err
	})
}

// Finding G4 of the live-frames audit: a marker inside a block whose body
// the frame leaves out notes no cut of its own: the cuts of a render do not
// grow with the block's rows, and the frame is the same.
func TestLiveBlockRowsNoteOneCut(t *testing.T) {
	var few, many int
	a := frameOf(liveStatePage(t, "v1", liveRows(2, &few), regionPage(0, "")))
	b := frameOf(liveStatePage(t, "v1", liveRows(200, &many), regionPage(0, "")))
	if few != 1 || many != 1 {
		t.Errorf("cuts noted: %d for 2 rows, %d for 200, want 1 each", few, many)
	}
	if a == "" || a != b {
		t.Errorf("frames %q %q", a, b)
	}
}

// BenchmarkLiveBlockRows renders a page whose layout holds a block over
// live state with 200 rows.
func BenchmarkLiveBlockRows(b *testing.B) {
	var cuts int
	for b.Loop() {
		liveStatePage(b, "v1", liveRows(200, &cuts), regionPage(0, ""))
	}
}

// BenchmarkLiveTextRows renders a page whose layout holds 200 reactive
// texts over live state outside any block: 200 cuts, each of its own
// marker text, which the frame digest looks for in the page.
func BenchmarkLiveTextRows(b *testing.B) {
	rows := part(func(ctx context.Context, w io.Writer) error {
		pos := rx.LiveState(ctx, "3")
		for i := range 200 {
			if err := ref.TextRef("0000000a.5", pos.Get()+strconv.Itoa(i), pos, i).Render(ctx, w); err != nil {
				return err
			}
		}
		return nil
	})
	for b.Loop() {
		liveStatePage(b, "v1", rows, regionPage(0, ""))
	}
}
