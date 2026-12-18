package ui

import (
	"context"
	"net/http"
	"slices"
	"strings"
)

// refreshHeader is the header of a procedure's or form's answer that names
// the shards the function made stale, joined by ",": the browser renders
// every instance of each on the page again.
const refreshHeader = "X-Templstack-Refresh"

// refreshPageHeader is the header of an answer that asks the browser to
// refresh the page on screen (cx.RefreshPage).
const refreshPageHeader = "X-Templstack-Refresh-Page"

// resourcesHeader is the header of a procedure's or form's answer that
// names the resources the function made stale, joined by ",": the browser
// asks again for every set of arguments of each that the page shows.
const resourcesHeader = "X-Templstack-Resources"

// Refreshable is a shard or a resource of any argument count: Shard0 to
// Shard3 and Resource0 to Resource3 implement it, and nothing else can. It
// is what cx.Refresh, ui.Refreshes, ui.Invalidate and ui.InvalidateFor
// take.
type Refreshable interface {
	refreshName() (kind, name string)
}

// Shard is a shard of any argument count: Shard0 to Shard3 implement it, and
// nothing else can. It is the type of a list of shards ([]ui.Shard), each
// of which cx.Refresh, ui.Refreshes and ui.Invalidate take.
type Shard interface {
	Refreshable
	shardName() string
}

// Refresh names shards and resources whose data the procedure or form
// changed: after a successful answer, the browser renders every instance of
// each shard on the page again, as a change of one of their signals does,
// and asks again for every set of arguments of each resource the page
// shows. Each is named once, in the order of its first naming. A call that
// fails or redirects refreshes nothing. It panics in a resource's function,
// which only reads.
//
// A shard whose component calls a procedure that refreshes it refers to
// itself through that procedure: Go reports an initialization cycle. Assign
// such a shard in an init function. A slice of shards, []ui.Shard, is
// passed one by one: for _, s := range shards { cx.Refresh(s) }.
func (cx *Cx) Refresh(items ...Refreshable) {
	cx.writes("cx.Refresh")
	for _, it := range items {
		kind, name := it.refreshName()
		list := &cx.refresh
		if kind == resourceEndpoint.key {
			list = &cx.refreshResources
		}
		switch {
		case name == "" && kind == resourceEndpoint.key:
			panic("ui: cx.Refresh got a resource that was never created; assign it with ui.NewResource0 to ui.NewResource3 first")
		case name == "":
			panic("ui: cx.Refresh got a shard that was never created; assign it with ui.NewShard0 to ui.NewShard3 first")
		case !slices.Contains(*list, name):
			*list = append(*list, name)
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
func (cx *Cx) RefreshPage() {
	cx.writes("cx.RefreshPage")
	cx.refreshPage = true
}

// writeRefresh adds the refresh headers to the successful answer of a call:
// the page refresh of RefreshPage, and the shards and resources the
// procedure named that the answering handler serves.
func writeRefresh(h http.Header, cx *Cx) {
	if cx.refreshPage {
		h.Set(refreshPageHeader, "1")
	}
	if names := servedItems(cx.ctx, shardEndpoint.key, cx.refresh); len(names) > 0 {
		h.Set(refreshHeader, strings.Join(names, ","))
	}
	if names := servedItems(cx.ctx, resourceEndpoint.key, cx.refreshResources); len(names) > 0 {
		h.Set(resourcesHeader, strings.Join(names, ","))
	}
}

// servedItems returns the shards or resources (kind) of names that the
// handler serving the request of ctx serves, in order: a refresh header
// names no other tree's.
func servedItems(ctx context.Context, kind string, names []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool { return !servedHere(ctx, kind, name) })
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
