package main

import (
	"slices"
	"testing"
)

// The readers of TestRenderKeysAsListed know each form the generated code
// marks a render key in: the server's RenderKey around a Query or QueryFlag
// call, and around the Use of a handle (rx.NewQueryState, NewQueryFlagState)
// of this package or another, whose key its declaration gives; the view's
// $.query and $.queryFlag with render true, shared or not. A shared key
// that is no render key, and an unmarked Use, are none.
func TestRenderKeyReaders(t *testing.T) {
	handles := map[string]string{"kit.Q": "q", "app.Open": "open"}
	const server = `a := templstackref.RenderKey(Query(ctx, "page", 1))
b := templstackref.RenderKey(kit.Q.Use(ctx))
c := templstackref.RenderKey(Open.Use(ctx))
d := kit.Q.Use(ctx)`
	if got, want := serverKeys(server, "app", handles), []string{"open", "page", "q"}; !slices.Equal(got, want) {
		t.Errorf("server: %v, want %v", got, want)
	}
	const view = `$.query(b, ("page"), "i", (1n), true);
$.query(b, ("q"), "t", (""), false, true);
$.query(b, ("r"), "t", (""), true, true);
$.queryFlag(b, ("open"), false, true);
$.queryFlag(b, ("on"), true, true);
$.queryFlag(b, ("add"), true);
$.query(b, ("x"), "t", (""));`
	if got, want := keysIn(viewRenderKey, view), []string{"add", "on", "page", "r"}; !slices.Equal(got, want) {
		t.Errorf("view: %v, want %v", got, want)
	}
}
