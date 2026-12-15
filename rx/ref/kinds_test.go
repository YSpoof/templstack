package ref_test

import (
	"context"
	"encoding/json/v2"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// The kinds of the attribute markers, checked against the table the
// browser's runtime reads too (browser/testdata/markers.json; the browser
// side: browser/test/shared.test.mjs). Unknown keys fail the decoding, so a key
// one side ignores is noticed.
func TestSharedMarkerKinds(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/markers.json")
	if err != nil {
		t.Fatalf("the shared table is missing: %v", err)
	}
	var table struct {
		HandlerOptions any `json:"handlerOptions"`
		ModelOptions   any `json:"modelOptions"`
		Triggers       any `json:"triggers"`
		SignalBindings any `json:"signalBindings"`
		Kinds          []struct {
			Value string `json:"value"`
			Valid bool   `json:"valid"`
		} `json:"kinds"`
	}
	if err := json.Unmarshal(data, &table, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("markers.json: %v", err)
	}
	ctx := ui.NewContext(context.Background())
	written := map[string]bool{}
	for _, a := range []templ.Attributer{
		ref.AttrRef(ctx, "title", "0000000a.0", "x"),
		ref.ClassRef(ctx, "", ref.Toggle("on", "0000000a.1", true)),
		ref.StyleRef(ctx, "", ref.Prop("color", "0000000a.2", "red")),
		ref.OnRef(ctx, "click", "0000000a.3", func() {}),
		ref.OnWindowRef(ctx, "keydown", "0000000a.4", func() {}),
		ref.OnDocumentRef(ctx, "visibilitychange", "0000000a.5", func() {}),
		ref.TriggerRef(ctx, "visible", "0000000a.6", 0, nil, func() {}),
		ref.ConfirmLeaveRef(ctx, "0000000a.7", true, "Leave?"),
	} {
		for _, item := range a.Items() {
			if !strings.HasPrefix(item.Key, "data-ts-") {
				continue
			}
			fields := strings.Fields(item.Value.(string))
			if render.MarkerTokens {
				fields = fields[1:]
			}
			written[fields[0]] = true
		}
	}
	valid := map[string]bool{}
	for _, c := range table.Kinds {
		if c.Valid {
			valid[c.Value] = true
		} else if written[c.Value] {
			t.Errorf("the server writes kind %q, which the table refuses", c.Value)
		}
	}
	if got, want := slices.Sorted(maps.Keys(written)), slices.Sorted(maps.Keys(valid)); !slices.Equal(got, want) {
		t.Errorf("the server writes the kinds %q, the table has %q", got, want)
	}
}

// A window or document handler's marker is the element handler's with
// its own kind; the element handler's stays as it was.
func TestHandlerMarkers(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, c := range []struct {
		a    templ.Attributer
		want string
	}{
		{ref.OnRef(ctx, "keydown", "0000000a.0", func() {}, 5), `e keydown ["5"]`},
		{ref.OnWindowRef(ctx, "keydown", "0000000a.0", func() {}, 5), `w keydown ["5"]`},
		{ref.OnDocumentRef(ctx, "my-event", "0000000a.0", func() {}, 5), `d my-event ["5"]`},
	} {
		items := c.a.Items()
		if len(items) != 1 || items[0].Key != "data-ts-0000000a.0" || items[0].Value != render.Marker(ctx, c.want) {
			t.Errorf("got %v, want data-ts-0000000a.0=%q", items, render.Marker(ctx, c.want))
		}
	}
	for _, form := range []func(){
		func() { ref.OnWindowRef(ctx, "key down", "0000000a.0", func() {}) },
		func() { ref.OnDocumentRef(ctx, "a<b", "0000000a.0", func() {}) },
		func() { ref.OnWindowRef(ctx, "keydown", "0000000A.0", func() {}) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			form()
		}()
	}
}

// A handler value that outlives its render, spread for the first time by
// many requests at once, builds its marker once: every spread gets the same
// attribute, and the race detector sees no write to the render's tables.
func TestDeferredMarkerConcurrentItems(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	a := ref.OnRef(ctx, "click", "0000000a.0", func() {}, rx.State(ctx, "x"), 5)
	const n = 64
	got := make([][]templ.KeyValue[string, any], n)
	var start, done sync.WaitGroup
	start.Add(1)
	for i := range n {
		done.Go(func() {
			start.Wait()
			got[i] = a.Items()
		})
	}
	start.Done()
	done.Wait()
	for i, items := range got {
		if len(items) != 1 || items[0] != got[0][0] {
			t.Fatalf("spread %d got %v, want %v", i, items, got[0])
		}
	}
}
