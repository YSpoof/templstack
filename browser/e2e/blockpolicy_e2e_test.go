//go:build e2e

package e2e_test

import (
	"context"
	"net/http"
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// blockPolicyKey is the script key of the hand-written expression table of
// the block page that runs under the policies of csp_e2e_test.go.
const blockPolicyKey = "e2eb10c0"

// blockPolicyExpressions is the table, in the form the generator writes a
// block (internal/templgen/blockjs.go); the comment on each line gives its
// index.
const blockPolicyExpressions = `[` +
	// 0: if open { <section id="panel">{ count }<button id="more">more</button></section> }
	`[(open, count) => (b) => (open.get() ? "<section id=\"panel\">" + b.text("e2eb10c0.1", [count]) + "<button id=\"more\"" + b.on("e", "click", "e2eb10c0.3", [count]) + ">more</button></section>" : ""), ["sb", "si"]],` +
	`[(n) => n.get(), ["si"]],` + // 1: the count as text
	`[(o) => () => { o.set(!o.get()); }, ["sb"]],` + // 2: the toggle button
	`[(n) => () => { n.set(n.get() + 1n); }, ["si"]]` + // 3: the more button, made by the block
	`]`

// blockPolicyDriver opens the panel, which the browser renders (its markup
// parsed through the runtime's policy), counts once with the button the
// block made, closes the panel and opens it again, and writes what it saw.
const blockPolicyDriver = `const seen = { ready: await e2eReady() };
const until = async (ok) => {
  for (let i = 0; i < 300 && !ok(); i++) {
    const { promise, resolve } = Promise.withResolvers();
    setTimeout(resolve, 10);
    await promise;
  }
  return ok();
};
const panel = () => document.querySelector("#panel");
document.querySelector("#toggle").click();
seen.opened = await until(() => panel() !== null);
document.querySelector("#more").click();
seen.counted = await until(() => panel()?.textContent === "8more");
document.querySelector("#toggle").click();
seen.closed = await until(() => panel() === null);
document.querySelector("#toggle").click();
seen.reopened = (await until(() => panel() !== null)) ? panel().textContent : null;
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
`

// blockPolicyPage has the toggle button and the block, closed, as the
// generated code writes them.
func blockPolicyPage() templ.Component {
	body := rawHTML(func(ctx context.Context) string {
		open := rx.State(ctx, false)
		count := rx.State(ctx, 7)
		var b strings.Builder
		b.WriteString(`<button id="toggle"` + attributes(ref.OnRef(ctx, "click", blockPolicyKey+".2", func() { open.Set(!open.Get()) }, open)) + `>toggle</button><div>`)
		if err := ref.BlockOpen(ctx, &b, blockPolicyKey+".0", open, count); err != nil {
			panic(err)
		}
		if err := ref.BlockClose(ctx, &b); err != nil {
			panic(err)
		}
		b.WriteString(`</div>`)
		return b.String()
	})
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Block</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(context.Context) string { return `</head><body>` }),
		body,
		rawHTML(func(context.Context) string {
			return `<script type="module" src="/e2e/block.js"></script></body></html>`
		}),
	)
}

// blockPolicyServer serves the block page and its driver.
func blockPolicyServer() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/block.js", jsScript(blockPolicyDriver))
	mux.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return blockPolicyPage() }))
	return mux
}
