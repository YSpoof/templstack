package rx_test

import (
	"context"
	"strings"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

type draft struct {
	Title string
	Tags  []string
}

// Scenario "Draft box": a snapshot signal is a signal of the render, of any
// value type, and its entries carry the binding ["s", KEY].
func TestSnapshotEntriesCarryTheBinding(t *testing.T) {
	ctx := pageAt("/edit")
	text := rx.Snapshot(ctx, "draft", "start")
	if text.Get() != "start" {
		t.Errorf("initial %q", text.Get())
	}
	items := ref.AttrRef(ctx, "title", "00000a5f.0", "x", text).Items()
	if want := irender.Marker(ctx, `b title [[0,"t","start",["s","draft"]]]`); len(items) != 2 || items[1].Value != want {
		t.Errorf("got %v, want %q", items, want)
	}
	// Any type the codec carries; the same key as URL state is another key
	// space.
	rx.Snapshot(ctx, "post", draft{Title: "a"})
	rx.Query(ctx, "draft", "")
}

// Scenarios "Key declared twice" and "Declared in a shard".
func TestSnapshotPanics(t *testing.T) {
	for _, c := range []struct {
		name string
		f    func()
		want string
	}{
		{"twice", func() {
			ctx := pageAt("/")
			rx.Snapshot(ctx, "draft", "")
			rx.Snapshot(ctx, "draft", "")
		}, `key "draft" declared twice in this page`},
		{"in a shard", func() {
			ctx, _, err := irender.EnterShard(pageAt("/"), "x.s")
			if err != nil {
				t.Fatal(err)
			}
			rx.Snapshot(ctx, "draft", "")
		}, "declare it in the page and pass the signal as an argument"},
		{"in a shard render", func() {
			rx.Snapshot(irender.With(context.Background(), &irender.Context{ShardRender: true}), "draft", "")
		}, "declare it in the page and pass the signal as an argument"},
		{"key", func() { rx.Snapshot(pageAt("/"), "_draft", "") }, `key "_draft" is not an ASCII letter`},
	} {
		func() {
			defer func() {
				if got, _ := recover().(string); !strings.Contains(got, c.want) {
					t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
				}
			}()
			c.f()
		}()
	}
}
