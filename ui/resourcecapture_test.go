package ui

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx/ref"
)

// A resource capture is checked against the table's descriptor q, as a
// block's or a marker's payload writes it: the resource passes; its name
// written as a plain string, or a shard, is refused, since the browser
// would read whatever the payload names.
func TestResourceCaptureChecked(t *testing.T) {
	ref.RegisterCaptures("0000a7a7", [][]string{{"q"}})
	ctx := NewContext(context.Background())
	if err := ref.TextRef("0000a7a7.0", "", resourceRows).Render(ctx, io.Discard); err != nil {
		t.Errorf("resource: %v", err)
	}
	for _, c := range []struct {
		capture any
		want    string
	}{
		{"uiResourceTest.rows", "capture 0 is a value of type t where the expression takes a resource"},
		{resourceEmbedShard, "capture 0 is a shard where the expression takes a resource"},
	} {
		if err := ref.TextRef("0000a7a7.0", "", c.capture).Render(ctx, io.Discard); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v, want %q", c.capture, err, c.want)
		}
	}
}
