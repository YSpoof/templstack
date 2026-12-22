package api

import (
	"context"

	"github.com/yspoof/templstack/internal/transpile/testdata/procpkg"
	"github.com/yspoof/templstack/rx"
	templstackref "github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// PostRow is the result row of the resource posts.
type PostRow struct {
	ID    int
	Title string
}

// Resources are only type-checked here, never created.
var (
	posts ui.Resource1[int, []PostRow]
	quote ui.Resource0[PostRow]
	pair  ui.Resource2[int, string, int]
	page  rx.Signal[int]
	// picks takes an optional value: nil is a literal argument too.
	picks ui.Resource2[*bool, int, int]
)

// ResourceCases are the expressions that read resources. ctx stands for the
// context of a component, as templ declares it.
func ResourceCases(ctx context.Context) map[string]any {
	load := func() { count.Set(len(posts.Get(ctx, page.Get()))) }
	return map[string]any{
		"resourceGet":       posts.Get(ctx, page.Get()),
		"resourceNil":       picks.Get(ctx, nil, 1) + picks.Get(ctx, nil, 2),
		"resourceConstant":  quote.Get(ctx).Title,
		"resourceLen":       len(posts.Get(ctx, 1)),
		"resourceConsumed":  posts.Get(templstackref.Consumed(ctx), page.Get()),
		"resourceTwo":       pair.Get(ctx, n, s) + 1,
		"resourceState":     posts.Pending() && posts.Failed() == "",
		"resourceForeign":   procpkg.Latest.Get(ctx) + procpkg.Latest.Get(templstackref.Consumed(ctx)),
		"resourceOrder":     10/n + pair.Get(ctx, 1, "a"),
		"resourceInvoked":   func() int { return len(posts.Get(ctx, 1)) }(),
		"resourceFetch":     func() { label.Set(quote.Get(ctx).Title) },
		"resourceFetchArgs": func() { count.Set(len(posts.Get(ctx, page.Get()))) },
		"resourceFetchTwo":  func() { count.Set(pair.Get(ctx, 1, "a") + pair.Get(ctx, 2, "b")) },
		"resourceMixed":     func() { count.Set(double.Call(pair.Get(ctx, count.Get(), "a"))) },
		"resourceRange": func() {
			total := 0
			for _, r := range posts.Get(ctx, page.Get()) {
				total += r.ID
			}
			count.Set(total)
		},
		"resourceRefresh":       func() { posts.Refresh(); quote.Refresh() },
		"resourceRefreshNested": func() { later := func() { posts.Refresh() }; later() },
		"resourceStateHandler":  func() { flag.Set(posts.Pending()); label.Set(quote.Failed()) },
		"resourceShared":        func() { load() },
		// An Effect: its compute expression and its function.
		"resourceEffectCompute": quote.Get(ctx).ID + page.Get(),
		"resourceEffect":        func(v int) { posts.Refresh(); count.Set(pair.Get(ctx, v, "x")) },
	}
}
