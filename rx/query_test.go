package rx_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// pageAt returns the context of a page render for the request target.
func pageAt(target string) context.Context {
	return irender.With(context.Background(), &irender.Context{Request: httptest.NewRequest("GET", target, nil)})
}

// Scenarios "Value in the URL", "Invalid value" and "Repeated key".
func TestQueryStartsFromTheRequest(t *testing.T) {
	ctx := pageAt("/search?q=go+lang&page=2")
	if q, page := rx.Query(ctx, "q", ""), rx.Query(ctx, "page", 1); q.Get() != "go lang" || page.Get() != 2 {
		t.Errorf("q %q, page %d", q.Get(), page.Get())
	}
	if page := rx.Query(pageAt("/search?page=02"), "page", 1); page.Get() != 1 {
		t.Errorf("page=02: %d", page.Get())
	}
	if q := rx.Query(pageAt("/search?q=a&q=b"), "q", "x"); q.Get() != "x" {
		t.Errorf("a repeated key: %q", q.Get())
	}
	if on := rx.Query(pageAt("/?on=true&x=1.5"), "on", false); !on.Get() {
		t.Error("bool")
	}
	if x := rx.Query(pageAt("/?x=1.5"), "x", 0.0); x.Get() != 1.5 {
		t.Errorf("float: %v", x.Get())
	}
	// Without a request: the initial value.
	if q := rx.Query(ui.NewContext(context.Background()), "q", "start"); q.Get() != "start" {
		t.Errorf("without a request: %q", q.Get())
	}
}

// Every entry of the signal carries the binding: the key and the initial
// value, encoded as the value is.
func TestQueryEntriesCarryTheBinding(t *testing.T) {
	ctx := pageAt("/?page=3")
	page := rx.Query(ctx, "page", 1)
	items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", page).Items()
	want := irender.Marker(ctx, `b title [[0,"i","3",["q","page","1"]]]`)
	if len(items) != 2 || items[1].Value != want {
		t.Errorf("got %v, want %q", items, want)
	}
	plain := rx.State(ctx, 1)
	if items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", plain).Items(); strings.Contains(items[1].Value.(string), `"q"`) {
		t.Errorf("a plain signal carries a binding: %v", items)
	}
}

// Scenarios "Key declared twice" and "Declared in a shard", and the key
// rule.
func TestQueryPanics(t *testing.T) {
	inShard := func() {
		ctx, _, err := irender.EnterShard(pageAt("/"), "x.s")
		if err != nil {
			t.Fatal(err)
		}
		rx.Query(ctx, "q", "")
	}
	twice := func() {
		ctx := pageAt("/")
		rx.Query(ctx, "q", "")
		rx.Query(ctx, "q", "")
	}
	for _, c := range []struct {
		name string
		f    func()
		want string
	}{
		{"twice", twice, `key "q" declared twice in this page`},
		{"in a shard", inShard, "declare it in the page and pass the signal as an argument"},
		// A shard rendered again on its own: the render of the shard endpoint.
		{"in a shard render", func() {
			rx.Query(irender.With(context.Background(), &irender.Context{Request: httptest.NewRequest("POST", "/_templstack/shard/x", nil), ShardRender: true}), "q", "")
		}, "declare it in the page and pass the signal as an argument"},
		{"reserved", func() { rx.Query(pageAt("/"), "_form", "") }, `key "_form" is not an ASCII letter`},
		{"long", func() { rx.Query(pageAt("/"), strings.Repeat("a", 33), "") }, "at most 32 bytes"},
	} {
		if got := mustPanic(t, c.f); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
	}
}

// A flag starts from the page request's query; the cases of the presence
// rule are browser/testdata/query.json's, which QueryHas runs.
func TestQueryFlagStartsFromTheRequest(t *testing.T) {
	for target, want := range map[string]bool{"/?add=": true, "/": false} {
		if got := rx.QueryFlag(pageAt(target), "add").Get(); got != want {
			t.Errorf("%.40s: got %v", target, got)
		}
	}
	if rx.QueryFlag(ui.NewContext(context.Background()), "add").Get() {
		t.Error("without a request: true")
	}
}

// A flag's entries carry Query's binding with the member "flag".
func TestQueryFlagEntriesCarryTheBinding(t *testing.T) {
	ctx := pageAt("/?add=")
	add := rx.QueryFlag(ctx, "add")
	items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", add).Items()
	want := irender.Marker(ctx, `b title [[0,"b",true,["q","add",false,"flag"]]]`)
	if len(items) != 2 || items[1].Value != want {
		t.Errorf("got %v, want %q", items, want)
	}
}

// Scenario "A flag and a value on one key", and a flag in a shard.
func TestQueryFlagPanics(t *testing.T) {
	for _, c := range []struct {
		name string
		f    func(ctx context.Context)
		want string
	}{
		{"flag then value", func(ctx context.Context) { rx.QueryFlag(ctx, "add"); rx.Query(ctx, "add", "") }, `Query: key "add" declared twice`},
		{"value then flag", func(ctx context.Context) { rx.Query(ctx, "add", ""); rx.QueryFlag(ctx, "add") }, `QueryFlag: key "add" declared twice`},
		{"flag twice", func(ctx context.Context) { rx.QueryFlag(ctx, "add"); rx.QueryFlag(ctx, "add") }, `QueryFlag: key "add" declared twice`},
		{"in a shard", func(ctx context.Context) {
			ctx, _, err := irender.EnterShard(ctx, "x.s")
			if err != nil {
				t.Fatal(err)
			}
			rx.QueryFlag(ctx, "add")
		}, "QueryFlag declares URL state \"add\" inside shard instance"},
		{"reserved", func(ctx context.Context) { rx.QueryFlag(ctx, "_form") }, `QueryFlag: key "_form" is not an ASCII letter`},
	} {
		if got := mustPanic(t, func() { c.f(pageAt("/")) }); !strings.Contains(got, c.want) {
			t.Errorf("%s: panic %q, want %q", c.name, got, c.want)
		}
	}
}

// A render key's entries carry "render" after the binding's other members,
// a flag's after "flag"; a signal that is not URL state is left as it is.
func TestRenderKeyEntriesCarryRender(t *testing.T) {
	ctx := pageAt("/?page=3")
	for _, c := range []struct {
		entry any
		want  string
	}{
		{ref.RenderKey(rx.Query(ctx, "page", 1)), `[[0,"i","3",["q","page","1","render"]]]`},
		{ref.RenderKey(rx.QueryFlag(ctx, "add")), `[[1,"b",false,["q","add",false,"flag","render"]]]`},
		{ref.RenderKey(rx.State(ctx, 1)), `[[2,"i","1"]]`},
	} {
		items := ref.AttrRef(ctx, "title", "00000a5e.0", "x", c.entry).Items()
		if want := irender.Marker(ctx, "b title "+c.want); len(items) != 2 || items[1].Value != want {
			t.Errorf("got %v, want %q", items, want)
		}
	}
}

// A render key's signal is written in the page's signal table although no
// marker captures it, with the binding and "render", so the browser binds
// it on a page the server rendered; a plain key nothing captures leaves the
// table as it was: empty.
func TestRenderKeyInTheTable(t *testing.T) {
	table := func(render bool) string {
		rc := &irender.Context{Request: httptest.NewRequest("GET", "/?page=3", nil)}
		rc.KeepTable()
		ctx := irender.With(context.Background(), rc)
		if page := rx.Query(ctx, "page", 1); render {
			ref.RenderKey(page)
		}
		return rc.SignalTable()
	}
	if got, want := table(true), `"s":[[0,"i","3",["q","page","1","render"]]]`; !strings.Contains(got, want) {
		t.Errorf("a render key: %s, want %s", got, want)
	}
	if got := table(false); got != "" {
		t.Errorf("a plain key: %q", got)
	}
}
