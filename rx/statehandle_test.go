package rx_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// Handles of URL state and snapshots as a package declares them once: a
// layout and the pages under it share each key through one of them.
var (
	searchQ    = rx.NewQueryState("q", "")
	otherQ     = rx.NewQueryState("q", "")
	openFlag   = rx.NewQueryFlagState("open")
	sharedPage = rx.NewQueryState("page", 1)
	draftState = rx.NewSnapshotState("draft", "")
)

// entryOf returns the marker payload of signal s, without the marker's
// words before it.
func entryOf(t *testing.T, ctx context.Context, s any) string {
	t.Helper()
	items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", s).Items()
	if len(items) != 2 {
		t.Fatalf("items %v", items)
	}
	payload := fmt.Sprint(items[1].Value)
	return payload[strings.Index(payload, "[["):]
}

// Every Use of one handle in a render (a layout's, its page's, a
// component's) declares the key: each reads the request as Query does, and
// its entry carries the binding with the word "shared".
func TestHandleUsesShareTheKey(t *testing.T) {
	ctx := pageAt("/?q=go&open=&page=3")
	layout, page := searchQ.Use(ctx), searchQ.Use(ctx)
	if layout.Get() != "go" || page.Get() != "go" {
		t.Errorf("values %q %q", layout.Get(), page.Get())
	}
	if got, want := entryOf(t, ctx, page), `[[1,"t","go",["q","q","","shared"]]]`; got != want {
		t.Errorf("entry %s, want %s", got, want)
	}
	flag := openFlag.Use(ctx)
	openFlag.Use(ctx)
	if got, want := entryOf(t, ctx, flag), `[[2,"b",true,["q","open",false,"flag","shared"]]]`; got != want || !flag.Get() {
		t.Errorf("flag entry %s, want %s", got, want)
	}
	if n := sharedPage.Use(ctx); n.Get() != 3 {
		t.Errorf("page %d", n.Get())
	}
	draft := draftState.Use(ctx)
	draftState.Use(ctx)
	if got, want := entryOf(t, ctx, draft), `[[5,"t","",["s","draft","shared"]]]`; got != want {
		t.Errorf("snapshot entry %s, want %s", got, want)
	}
}

// A render key's binding ends with "render" after the mark.
func TestHandleRenderKey(t *testing.T) {
	ctx := pageAt("/?q=go")
	q := ref.RenderKey(searchQ.Use(ctx))
	if got, want := entryOf(t, ctx, q), `[[0,"t","go",["q","q","","shared","render"]]]`; got != want {
		t.Errorf("entry %s, want %s", got, want)
	}
}

// A handle shares only with itself: a direct call of its kind and key, in
// either order, panic as a key declared twice does, naming the handle as
// the way to share; another handle of the key panics asking for one
// handle; inside a shard Use
// panics as the direct call does.
func TestHandlePanics(t *testing.T) {
	for _, c := range []struct {
		name string
		f    func(ctx context.Context)
		want string
	}{
		{"direct then handle", func(ctx context.Context) { rx.Query(ctx, "q", ""); searchQ.Use(ctx) },
			`Query: key "q" declared twice in this page; declare it once and pass the signal, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template`},
		{"handle then direct", func(ctx context.Context) { searchQ.Use(ctx); rx.Query(ctx, "q", "") }, `Query: key "q" declared twice in this page`},
		{"flag and handle", func(ctx context.Context) { searchQ.Use(ctx); rx.QueryFlag(ctx, "q") }, "rx.NewQueryFlagState(KEY)"},
		{"two handles", func(ctx context.Context) { searchQ.Use(ctx); otherQ.Use(ctx) },
			`Query: key "q" declared twice in this page, by two handles: a key names one signal, which one handle declares; declare one handle for the key at package level and use it in each template`},
		{"snapshot", func(ctx context.Context) { draftState.Use(ctx); rx.Snapshot(ctx, "draft", "") }, "rx.NewSnapshotState(KEY, INITIAL)"},
		{"in a shard", func(ctx context.Context) {
			ctx, _, err := irender.EnterShard(ctx, "x.s")
			if err != nil {
				t.Fatal(err)
			}
			searchQ.Use(ctx)
		}, "declare it in the page and pass the signal as an argument"},
	} {
		if got := mustPanic(t, func() { c.f(pageAt("/")) }); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
	}
}

// A handle's key follows the key rule, checked when the package starts.
func TestHandleConstructorsCheckTheKey(t *testing.T) {
	for name, f := range map[string]func(){
		"NewQueryState":     func() { rx.NewQueryState("_form", "") },
		"NewQueryFlagState": func() { rx.NewQueryFlagState(strings.Repeat("a", 33)) },
		"NewSnapshotState":  func() { rx.NewSnapshotState("1x", 0) },
	} {
		if got := mustPanic(t, f); !strings.HasPrefix(got, name+": key ") || !strings.Contains(got, "is not an ASCII letter") {
			t.Errorf("%s: panic %q", name, got)
		}
	}
}
