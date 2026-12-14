package ui_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// Shards whose state the tests read, created once at package level: the
// registry is global.
var (
	stateShard0 = ui.NewShard0("uiShardStateTest.zero", func() templ.Component { return templ.NopComponent })
	stateShard1 = ui.NewShard1("uiShardStateTest.results", func(q rx.Signal[string]) templ.Component { return templ.NopComponent })
	stateShard2 = ui.NewShard2("uiShardStateTest.two", func(q rx.Signal[string], n int) templ.Component { return templ.NopComponent })
	stateShard3 = ui.NewShard3("uiShardStateTest.three", func(a, b, c int) templ.Component { return templ.NopComponent })
)

// Scenario "Server render" of "Request state of a shard": on the server a
// shard is never pending and has no failure, so a spinner with
// hidden?={ !results.Pending() } renders hidden and a text that shows
// Failed is empty. The expressions capture the shard by its name.
func TestShardStateOnTheServer(t *testing.T) {
	for name, state := range map[string]struct {
		pending bool
		failed  string
	}{
		"Shard0": {stateShard0.Pending(), stateShard0.Failed()},
		"Shard1": {stateShard1.Pending(), stateShard1.Failed()},
		"Shard2": {stateShard2.Pending(), stateShard2.Failed()},
		"Shard3": {stateShard3.Pending(), stateShard3.Failed()},
	} {
		if state.pending || state.failed != "" {
			t.Errorf("%s: Pending %v, Failed %q", name, state.pending, state.failed)
		}
	}
	ctx := ui.NewContext(context.Background())
	got := attrs(t, ref.AttrRef(ctx, "hidden", "0000000b.0", !stateShard1.Pending(), stateShard1))
	if want := ` hidden data-ts-0000000b.0="` + T + ` b hidden [&#34;uiShardStateTest.results&#34;]"`; got != want {
		t.Errorf("hidden?={ !results.Pending() }: %q, want %q", got, want)
	}
	if got := render(t, ref.TextRef("0000000b.1", stateShard2.Failed(), stateShard2)); got != `<!--ts$ `+T+` 0000000b.1 ["uiShardStateTest.two"]--><!--/ts$ `+T+`-->` {
		t.Errorf("text of Failed(): %q", got)
	}
}

// A shard capture is checked against the table's descriptor h: a name
// written as a plain string, or a procedure, is refused, since the browser
// would read the state of whatever the payload names.
func TestShardCaptureChecked(t *testing.T) {
	ref.RegisterCaptures("0000a5a5", [][]string{{"h"}})
	ctx := ui.NewContext(context.Background())
	if err := ref.TextRef("0000a5a5.0", "", stateShard1).Render(ctx, io.Discard); err != nil {
		t.Errorf("shard: %v", err)
	}
	for c, want := range map[any]string{
		"uiShardStateTest.results": "capture 0 is a value of type t where the expression takes a shard",
		procCall1:                  "capture 0 is a procedure where the expression takes a shard",
	} {
		if err := ref.TextRef("0000a5a5.0", "", c).Render(ctx, io.Discard); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %v, want %q", c, err, want)
		}
	}
}
