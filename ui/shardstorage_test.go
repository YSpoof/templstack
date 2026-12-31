package ui

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// The shards of the tests of storage signal arguments (add-storage-signals).
var (
	storageGrid = NewShard1("uiStorageTest.grid", func(ids rx.Signal[[]string]) templ.Component {
		return text("<p>" + strings.Join(ids.Get(), ",") + "</p>")
	})
	// storageInner declares a storage signal inside a shard and places a
	// shard with it.
	storageInner = NewShard0("uiStorageTest.inner", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return storageGrid.Defer(rx.LocalStorage(ctx, "favs", []string{}), nil).Render(ctx, w)
		})
	})
	// leaderNote takes a leader signal; leaderInner declares one inside a
	// shard and places leaderNote with it.
	leaderNote = NewShard1("uiStorageTest.leader", func(leads rx.Signal[bool]) templ.Component {
		return text("<p>leader</p>")
	})
	leaderInner = NewShard0("uiStorageTest.leaderInner", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return leaderNote.Defer(rx.Leader(ctx, "sync"), nil).Render(ctx, w)
		})
	})
	// storagePassed places the grid with the argument it was given.
	storagePassed = NewShard1("uiStorageTest.passed", func(ids rx.Signal[[]string]) templ.Component {
		return storageGrid.Defer(ids, nil)
	})
)

// renderErr renders c in a page context and returns the error.
func renderErr(c func(ctx context.Context) templ.Component) error {
	ctx := NewContext(context.Background())
	return c(ctx).Render(ctx, io.Discard)
}

// Requirement "Storage signals as shard arguments", scenario "Placed with
// Component"; Defer and Lazy render the fallback.
func TestShardStorageArgument(t *testing.T) {
	withTokens(t, false)
	for _, declare := range []func(ctx context.Context) rx.Signal[[]string]{
		func(ctx context.Context) rx.Signal[[]string] { return rx.SessionStorage(ctx, "favs", []string{}) },
		func(ctx context.Context) rx.Signal[[]string] { return rx.Memory(ctx, "favs", []string{}) },
		func(ctx context.Context) rx.Signal[[]string] { return rx.Broadcast(ctx, "favs", []string{}) },
	} {
		err := renderErr(func(ctx context.Context) templ.Component { return storageGrid.Component(declare(ctx)) })
		if err == nil || !strings.Contains(err.Error(), `ui: shard "uiStorageTest.grid": argument 1 is a LocalStorage, SessionStorage, Memory, Broadcast or Leader signal, whose value only the browser knows; place the shard with Defer or Lazy`) {
			t.Errorf("Component: %v", err)
		}
	}
	ctx := NewContext(context.Background())
	favs := rx.LocalStorage(ctx, "favs", []string{})
	html := renderIn(t, ctx, templ.Join(storageGrid.Defer(favs, text("<i>wait</i>")), storageGrid.Lazy(favs, nil)))
	want := `<!--ts# uiStorageTest.grid 1 defer [[0,"[t]",[],["l","favs"]]]--><i>wait</i><!--/ts#-->` +
		`<!--ts# uiStorageTest.grid 2 lazy [[0,"[t]",[],["l","favs"]]]--><!--/ts#-->`
	if html != want {
		t.Errorf("rendered\n%s\nwant\n%s", html, want)
	}
}

// A Broadcast and a Leader signal are shard arguments as the storage signals
// are: placed with Component, or declared inside a shard, they are refused;
// Defer and Lazy carry the entry with its binding.
func TestShardTabSignalArgument(t *testing.T) {
	withTokens(t, false)
	ctx := NewContext(context.Background())
	shared, leads := rx.Broadcast(ctx, "favs", []string{}), rx.Leader(ctx, "sync")
	html := renderIn(t, ctx, templ.Join(storageGrid.Defer(shared, nil), leaderNote.Lazy(leads, text("<i>wait</i>"))))
	want := `<!--ts# uiStorageTest.grid 1 defer [[0,"[t]",[],["b","favs"]]]--><!--/ts#-->` +
		`<!--ts# uiStorageTest.leader 2 lazy [[1,"b",false,["e","sync"]]]--><i>wait</i><!--/ts#-->`
	if html != want {
		t.Errorf("rendered\n%s\nwant\n%s", html, want)
	}
	for name, c := range map[string]struct {
		place func(ctx context.Context) templ.Component
		want  string
	}{
		"Component": {func(ctx context.Context) templ.Component { return leaderNote.Component(rx.Leader(ctx, "sync")) },
			`ui: shard "uiStorageTest.leader": argument 1 is a LocalStorage, SessionStorage, Memory, Broadcast or Leader signal, whose value only the browser knows; place the shard with Defer or Lazy`},
		"declared inside": {func(ctx context.Context) templ.Component { return leaderInner.Component() },
			`argument 1 is a storage signal declared inside a shard; declare it outside every shard and pass it in`},
	} {
		if err := renderErr(c.place); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A storage signal declared inside a shard cannot be passed on: in the
// shard's render again Defer renders like Component, with the server's
// initial value. A signal rebuilt from a request carries the browser's
// value and passes.
func TestShardStorageDeclaredInAShard(t *testing.T) {
	withTokens(t, false)
	err := renderErr(func(ctx context.Context) templ.Component { return storageInner.Component() })
	if err == nil || !strings.Contains(err.Error(), `argument 1 is a storage signal declared inside a shard; declare it outside every shard and pass it in`) {
		t.Errorf("declared inside: %v", err)
	}
	rw := postShard("uiStorageTest.passed", `{"instance":"1","args":[[0,"[t]",["a","b"]]],"signals":{}}`, nil)
	if rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), `<p>a,b</p>`) {
		t.Errorf("rebuilt: status %d, body %q", rw.Code, rw.Body)
	}
}
