//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"html"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed detailsE2e.js
var detailsDriver string

// detailsKey is the script key of this test's hand-written expression table.
const detailsKey = "e2ede7a1"

// detailsExpressions is the table; the comment on each line gives its index.
const detailsExpressions = `[` +
	`[(o) => String(o.get()), ["sb"]],` + // 0: the panel's signal as text
	`[(o) => () => { o.set(false); }, ["sb"]],` + // 1: the close button
	`[(x) => () => { x.refresh(); }, "h"],` + // 2: the refresh button
	`[(a, b, c) => [a.get(), b.get(), c.get()].join(" "), ["sb", "sb", "sb"]]` + // 3: the group's signals as text
	`]`

// detailsOpen writes the attributes of a details bound to s, as the
// generated code does.
func detailsOpen(ctx context.Context, s rx.Signal[bool]) string {
	var b strings.Builder
	if err := templruntime.RenderAttributes(ctx, &b, &b, "details", ref.OpenRef(ref.BindRef(ctx, s))); err != nil {
		panic(err)
	}
	return b.String()
}

// textOf writes the reactive text of expression i over captures.
func textOf(ctx context.Context, i, initial string, captures ...any) string {
	var b strings.Builder
	_ = ref.TextRef(detailsKey+"."+i, initial, captures...).Render(ctx, &b)
	return b.String()
}

var (
	detailsRenders atomic.Int64
	// detailsShard holds a details bound to its own state and a stamp of
	// the render, rendered again by the refresh button.
	detailsShard = ui.NewShard0("e2eDetails.panel", func() templ.Component {
		return rawHTML(func(ctx context.Context) string {
			inner := rx.State(ctx, false)
			n := strconv.FormatInt(detailsRenders.Add(1), 10)
			return `<details id="inner"` + detailsOpen(ctx, inner) + `><summary id="innerSummary">inner</summary>inside</details><p id="stamp">` + n + `</p>`
		})
	})
)

// detailsPage has a bound details with a text of its signal and a close
// button, the shard and its refresh button, and a named group of three.
func detailsPage() templ.Component {
	body := rawHTML(func(ctx context.Context) string {
		open := rx.State(ctx, false)
		group := []rx.Signal[bool]{rx.State(ctx, true), rx.State(ctx, false), rx.State(ctx, false)}
		refresh := render.From(ctx).Marker(`e click ["e2eDetails.panel"]`)
		var b strings.Builder
		b.WriteString(`<details id="panel"` + detailsOpen(ctx, open) + `><summary id="summary">more</summary>inside</details>`)
		b.WriteString(`<p id="text">` + textOf(ctx, "0", "false", open) + `</p>`)
		b.WriteString(`<button id="close"` + attributes(ref.OnRef(ctx, "click", detailsKey+".1", func() { open.Set(false) }, open)) + `>close</button>`)
		b.WriteString(`<button id="refresh" data-ts-` + detailsKey + `.2="` + html.EscapeString(refresh) + `">refresh</button>`)
		for i, s := range group {
			n := strconv.Itoa(i)
			b.WriteString(`<details name="faq" id="g` + n + `"` + detailsOpen(ctx, s) + `><summary id="s` + n + `">` + n + `</summary>answer</details>`)
		}
		b.WriteString(`<p id="group">` + textOf(ctx, "3", "true false false", group[0], group[1], group[2]) + `</p>`)
		return b.String()
	})
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Details</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(context.Context) string { return `</head><body>` }),
		body,
		detailsShard.Component(),
		rawHTML(func(context.Context) string {
			return `<script type="module" src="/e2e/details.js"></script></body></html>`
		}),
	)
}

// TestDetailsBindingInTheBrowser drives bound details elements in Chrome
// (add-details-binding): a click on the summary writes the signal and its
// text; a handler closes the element; a details inside a shard, bound to
// the shard's state, stays as the visitor left it across three refreshes; and the signals of a named group
// follow as the browser closes the others.
func TestDetailsBindingInTheBrowser(t *testing.T) {
	gen.RegisterScript(detailsKey, detailsExpressions)
	detailsRenders.Store(0)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/details.js", jsScript(detailsDriver))
	mux.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return detailsPage() }))
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"ready":     true,
		"start":     []any{false, "false"},
		"opened":    []any{true, "true"},
		"closed":    []any{false, "false"},
		"inner":     []any{true, "1"},
		"refreshed": []any{[]any{true, true, "2"}, []any{true, true, "3"}, []any{true, true, "4"}},
		"group":     []any{[]any{true, false, false}, "true false false"},
		"second":    []any{[]any{false, true, false}, "false true false"},
		"third":     []any{[]any{false, false, true}, "false false true"},
		"errors":    []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}
