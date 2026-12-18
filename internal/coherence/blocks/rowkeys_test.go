package blocks_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// TestPackageRowsCoherence renders PackageRows, rows of another package's
// components, for a list and the list after a row inserted before the
// others, one removed and the rows reordered: the browser's markup and the
// identities of each row's state equal the server's after each change.
func TestPackageRowsCoherence(t *testing.T) {
	var plan []region
	for _, names := range [][]string{{"a", "b", "c"}, {"x", "a", "b", "c"}, {"a", "c"}, {"c", "a", "b"}, nil} {
		ctx := ui.NewContext(context.Background())
		var b bytes.Buffer
		if err := view.PackageRows(names).Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		found := regions(t, "PackageRows", b.String(), render.From(ctx).Token())
		if len(found) != 1 {
			t.Fatalf("%v: %d blocks in %s", names, len(found), b.String())
		}
		plan = append(plan, found...)
	}
	for i, got := range runNode(t, plan) {
		r := plan[i]
		switch {
		case got.Error != "":
			t.Errorf("block %d failed in the browser: %s", i, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("block %d:\nserver  %q\nbrowser %q", i, normalized(r.Body), normalized(got.HTML))
		case !signalsMatch(r.Body, got.Signals):
			t.Errorf("block %d: the signals of its markers: browser %s, server %s", i, got.Signals, serverSignalsText(r.Body))
		}
	}
}
