package transpile_test

import (
	"slices"
	"testing"
)

// Requirement "Translating resource reads": q.Get(ctx, args) is a reactive
// read, q.get(args), in an expression, an Effect's compute expression and
// a literal called in place; in the root literal of a handler or an Effect
// function it is an awaited q.fetch(run$, args), which makes the literal
// async and takes the run. The context argument, ctx or
// templstackref.Consumed(ctx), is checked and dropped. Refresh, Pending
// and Failed translate as for shards and procedures.
func TestResourceSources(t *testing.T) {
	for key, want := range map[string]struct {
		source   string
		reactive bool
	}{
		"resourceGet":       {`(posts, page) => posts.get(page.get())`, true},
		"resourceNil":       {`(picks) => $.add(picks.get(null, 1n), picks.get(null, 2n))`, true},
		"resourceConstant":  {`(quote) => quote.get().Title`, true},
		"resourceLen":       {`(posts) => $.length(posts.get(1n))`, true},
		"resourceConsumed":  {`(posts, page) => posts.get(page.get())`, true},
		"resourceTwo":       {`(pair, n, s) => $.add(pair.get(n, s), 1n)`, true},
		"resourceState":     {`(posts) => (posts.pending() && (posts.failed() === ""))`, true},
		"resourceForeign":   {`(Latest) => $.add(Latest.get(), Latest.get())`, true},
		"resourceOrder":     {`(n, pair) => $.add($.div(10n, n), pair.get(1n, "a"))`, true},
		"resourceInvoked":   {`(posts) => (() => { return $.length(posts.get(1n)); })()`, true},
		"resourceFetch":     {`(label, quote) => async (e$, run$) => { label.set((await quote.fetch(run$)).Title); }`, false},
		"resourceFetchArgs": {`(count, posts, page) => async (e$, run$) => { count.set($.length((await posts.fetch(run$, page.get())))); }`, true},
		"resourceFetchTwo":  {`(count, pair) => async (e$, run$) => { count.set($.add((await pair.fetch(run$, 1n, "a")), (await pair.fetch(run$, 2n, "b")))); }`, false},
		"resourceMixed":     {`(count, double, pair) => async (e$, run$) => { count.set((await double.call((await pair.fetch(run$, count.get(), "a"))))); }`, true},
		"resourceRange": {`(posts, page, count) => async (e$, run$) => { let total = 0n; ` +
			`for (let range$ = (await posts.fetch(run$, page.get())), for$ = 0n; for$ < range$.length; for$++) { let r = range$[for$]; { total = $.add(total, r.ID); } } ` +
			`count.set(total); }`, true},
		"resourceRefresh":       {`(posts, quote) => () => { posts.refresh(); quote.refresh(); }`, false},
		"resourceRefreshNested": {`(posts) => () => { let later = () => { posts.refresh(); }; later(); }`, false},
		"resourceStateHandler":  {`(flag, posts, label, quote) => () => { flag.set(posts.pending()); label.set(quote.failed()); }`, true},
		"resourceShared": {`(count, posts, page) => async (e$, run$) => { const load = async () => { count.set($.length((await posts.fetch(run$, page.get())))); }; ` +
			`(await load()); }`, true},
		"resourceEffectCompute": {`(quote, page) => $.add(quote.get().ID, page.get())`, true},
		"resourceEffect":        {`(posts, count, pair) => async (v, run$) => { posts.refresh(); count.set((await pair.fetch(run$, v, "x"))); }`, false},
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want.source {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want.source)
		}
		if js.Reactive != want.reactive {
			t.Errorf("%s: Reactive %v, want %v", key, js.Reactive, want.reactive)
		}
	}
}

// Requirement "Resource captures": a resource travels as a capture of code
// and descriptor q, beside the signals of its arguments; ctx is never
// captured; a resource of another package is written pkg.Name.
func TestResourceCaptures(t *testing.T) {
	for key, want := range map[string]struct {
		codes string
		types []string
		exprs []string
	}{
		"resourceGet":     {"qs", []string{"q", "si"}, []string{"posts", "page"}},
		"resourceForeign": {"q", []string{"q"}, []string{"procpkg.Latest"}},
		"resourceMixed":   {"spq", []string{"si", "p", "q"}, []string{"count", "double", "pair"}},
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Codes != want.codes || !slices.Equal(js.Types, want.types) || !slices.Equal(js.CaptureExprs, want.exprs) {
			t.Errorf("%s: codes %q types %v exprs %v, want %q %v %v", key, js.Codes, js.Types, js.CaptureExprs, want.codes, want.types, want.exprs)
		}
	}
}
