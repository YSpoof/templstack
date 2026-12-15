package ui

import (
	"context"
	"net/http"
	"slices"
	"strings"
)

// refreshHeader is the header of a procedure's answer that names the shards
// the procedure made stale, joined by ",": the browser renders every
// instance of each on the page again.
const refreshHeader = "X-Templstack-Refresh"

// refreshPageHeader is the header of an answer that asks the browser to
// refresh the page on screen (cx.RefreshPage).
const refreshPageHeader = "X-Templstack-Refresh-Page"

// Shard is a shard of any argument count: Shard0 to Shard3 implement it, and
// nothing else can. It is what cx.Refresh takes.
type Shard interface {
	shardName() string
}

// Refresh names shards whose data the procedure changed: after a successful
// answer, the browser renders every instance of each on the page again, as
// a change of one of their signals does. Each shard is named once, in the
// order of its first naming. A call that fails or redirects refreshes
// nothing.
//
// A shard whose component calls a procedure that refreshes it refers to
// itself through that procedure: Go reports an initialization cycle. Assign
// such a shard in an init function.
func (cx *Cx) Refresh(shards ...Shard) {
	for _, s := range shards {
		name := s.shardName()
		if name == "" {
			panic("ui: cx.Refresh got a shard that was never created; assign it with ui.NewShard0 to ui.NewShard3 first")
		}
		if !slices.Contains(cx.refresh, name) {
			cx.refresh = append(cx.refresh, name)
		}
	}
}

// RefreshPage makes a successful answer ask the browser to refresh the page
// on screen, as ui.RefreshPage does in a handler: the page is fetched again
// and swapped in place, keeping what the visitor entered into bound
// controls with an id (see ui.RefreshPage), instead of
// rendering the shards Refresh named. In a form's function it reaches the
// stay answer only (cx.Stay): a form submitted without JavaScript loads its
// page anyway, and a form that does not stay goes to its destination. A
// call that fails or redirects refreshes nothing: the redirect wins.
func (cx *Cx) RefreshPage() { cx.refreshPage = true }

// writeRefresh adds the refresh headers to the successful answer of a call:
// the page refresh of RefreshPage, and the shards the procedure named that
// the answering handler serves.
func writeRefresh(h http.Header, cx *Cx) {
	if cx.refreshPage {
		h.Set(refreshPageHeader, "1")
	}
	if names := servedShards(cx.ctx, cx.refresh); len(names) > 0 {
		h.Set(refreshHeader, strings.Join(names, ","))
	}
}

// servedShards returns the shards of names that the handler serving the
// request of ctx serves, in order: a refresh header names no other tree's
// shard.
func servedShards(ctx context.Context, names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return !servedHere(ctx, shardEndpoint.key, name) })
}

// refreshOnServer is the panic of Refresh outside the browser.
const refreshOnServer = "ui: Refresh renders a shard again in the browser, in a handler or an Effect function; in a procedure, call cx.Refresh"

// Refresh renders every instance of the shard on the page again. It runs in
// the browser only, in an event handler or an Effect function; on the
// server it panics: a procedure calls cx.Refresh instead.
func (s Shard0) Refresh() { panic(refreshOnServer) }

// Refresh renders the shard again. See Shard0.Refresh.
func (s Shard1[A]) Refresh() { panic(refreshOnServer) }

// Refresh renders the shard again. See Shard0.Refresh.
func (s Shard2[A, B]) Refresh() { panic(refreshOnServer) }

// Refresh renders the shard again. See Shard0.Refresh.
func (s Shard3[A, B, C]) Refresh() { panic(refreshOnServer) }
