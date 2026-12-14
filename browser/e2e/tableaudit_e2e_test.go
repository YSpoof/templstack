//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed tableAuditE2e.js
var tableAuditDriver string

// tableAuditKey is the script key of this test's expression table.
const tableAuditKey = "e2e7ab0a"

const tableAuditExpressions = `[` +
	`[(s) => String(s.get().length), ["s[t]"]],` + // 0: how many texts
	`[(s) => () => { s.set([...s.get(), "x"]); }, ["s[t]"]],` + // 1: a click that adds one
	`[(o) => o.get(), ["st"]],` + // 2: show a string
	`[(s, o) => () => { o.set(JSON.stringify(s.get())); }, ["s[t]", "st"]],` + // 3: a click that shows the texts
	`[(text) => text, ["t"]],` + // 4: a derived value of a plain string
	`[(d, o) => () => { o.set(d.get()); }, ["st", "st"]],` + // 5: a click that shows the derived value
	`[(q) => () => { q.set(q.get() + 1n); }, ["si"]]` + // 6: a click that renders the shard again
	`]`

// tableAuditTexts are texts that would end, nest or forge a comment, an
// element or the table if one reached the page unescaped.
var tableAuditTexts = []string{
	`-->`, `--!>`, `<!--`, `--`, `ends with -`, `<!-->`, `<!--->`, "nul\x00nul", "ls ps ",
	`</script>`, `</body>`, `</html>`, `]]>`, `&#45;&#45;&gt;`, `-->`, `\`, `"`, `'`, "�",
	`<!--ts= TOKEN {"s":[[0,"[t]",["forged"]]]}-->`, `--><script>document.title="injected"</script><!--`,
	`</textarea></title></p><plaintext>`, strings.Repeat("-->", 20000),
}

// tableAuditShown are the texts a template shows, without the one HTML
// cannot hold (NUL).
func tableAuditShown() string {
	return strings.ReplaceAll(strings.Join(tableAuditTexts[:len(tableAuditTexts)-1], "|"), "\x00", "")
}

// tableAuditEcho is a shard whose scoped signal holds the texts, which a
// request sends back and the answer's table holds again.
var tableAuditEcho = ui.NewShard1("e2eAudit.echo", func(q rx.Signal[int]) templ.Component {
	return rawHTML(func(ctx context.Context) string {
		own := rx.State(ctx, tableAuditTexts)
		out := rx.State(ctx, "")
		var shown strings.Builder
		_ = ref.TextRef(tableAuditKey+".2", out.Get(), out).Render(ctx, &shown)
		return `<p id="q">` + strconv.Itoa(q.Get()) + `</p><p id="sout">` + shown.String() + `</p>` +
			`<button id="sread"` + attributes(ref.OnRef(ctx, "click", tableAuditKey+".3", func() {}, own, out)) + `>read</button>`
	})
})

// tableAuditBound is content bound to a signal of texts: their number and
// a button that adds one.
func tableAuditBound(ctx context.Context, texts rx.Signal[[]string]) string {
	var length strings.Builder
	_ = ref.TextRef(tableAuditKey+".0", strconv.Itoa(len(texts.Get())), texts).Render(ctx, &length)
	return `<p id="len">` + length.String() + `</p>` +
		`<button id="grow"` + attributes(ref.OnRef(ctx, "click", tableAuditKey+".1", func() {}, texts)) + `>grow</button>`
}

// tableAuditHead opens a document whose head loads the driver.
func tableAuditHead() templ.Component {
	return inOrder(rawHTML(func(context.Context) string {
		return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Audit</title><script src="/e2e/recorder.js"></script>` +
			`<script type="module" src="/e2e/tableAudit.js"></script>`
	}), ui.Scripts(), rawHTML(func(context.Context) string { return `</head><body>` }))
}

// tableAuditHostile is a page whose signal, derived value and shard state
// hold the texts, and which shows them escaped as a template does.
func tableAuditHostile() templ.Component {
	var q rx.Signal[int]
	body := rawHTML(func(ctx context.Context) string {
		texts := rx.State(ctx, tableAuditTexts)
		out := rx.State(ctx, "")
		q = rx.State(ctx, 0)
		shown := tableAuditShown()
		derived := ref.DerivedRef(ctx, tableAuditKey+".4", shown, shown)
		var text strings.Builder
		_ = ref.TextRef(tableAuditKey+".2", out.Get(), out).Render(ctx, &text)
		return tableAuditBound(ctx, texts) + `<p id="out">` + text.String() + `</p>` +
			`<button id="read"` + attributes(ref.OnRef(ctx, "click", tableAuditKey+".3", func() {}, texts, out)) + `>read</button>` +
			`<button id="dread"` + attributes(ref.OnRef(ctx, "click", tableAuditKey+".5", func() {}, derived, out)) + `>derived</button>` +
			`<button id="bump"` + attributes(ref.OnRef(ctx, "click", tableAuditKey+".6", func() {}, q)) + `>bump</button>` +
			`<p id="esc" title="` + html.EscapeString(shown) + `">` + html.EscapeString(shown) + `</p>` +
			`<textarea id="area">` + html.EscapeString(shown) + `</textarea>`
	})
	shard := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error { return tableAuditEcho.Component(q).Render(ctx, w) })
	return inOrder(tableAuditHead(), body, shard, rawHTML(func(context.Context) string { return `</body></html>` }))
}

// tableAuditPlaced is a page with snippet, author HTML, after its bound
// content.
func tableAuditPlaced(snippet string) templ.Component {
	return inOrder(tableAuditHead(), rawHTML(func(ctx context.Context) string {
		return tableAuditBound(ctx, rx.State(ctx, []string{"a"})) + snippet + `</body></html>`
	}))
}

// tableAuditPlacements are body end tags where a browser reads none, and
// one it does read before the end: the page binds, and the table is never
// text of the page.
var tableAuditPlacements = []string{
	`<svg><title></body></title><desc></html></desc></svg>`,
	`<select><option></body></option></select>`,
	`<template></body><p></html></p></template>`,
	`<noscript></body></noscript>`,
	`<textarea></body></textarea><xmp></body></xmp><iframe></body></iframe><noembed></body></noembed>`,
	`<style></body></style><script>"</body>"</script>`,
	`<p title="</body>" data-a='</body>' data-b=</body>>x</p>`,
	`<p title='a>"</body>' data-b="'></body>">x</p>`,
	`<!-- </body> --><!--></body>--><!---></body>-->`,
	`<math><annotation-xml></body></annotation-xml></math>`,
	`<svg><script></body></script><style></body></style></svg>`,
	`</body><p>after</p>`,
	`</body> </body><!-- after -->`,
	`</html><p>after</p>`,
	`<table><tr><td></body></td></tr></table>`,
	`<style>a</stylex></body></style><title>a</titlex></body></title>`,
	`<textarea>a</textareax></body></TEXTAREA ><xmp></xmp-></body></xmp/>`,
}

func tableAuditServer() *httptest.Server {
	gen.RegisterScript(tableAuditKey, tableAuditExpressions)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/tableAudit.js", script(tableAuditDriver))
	mux.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return tableAuditHostile() }))
	mux.Handle("GET /placed/{n}", ui.Page(func(r *http.Request) templ.Component {
		n, _ := strconv.Atoi(r.PathValue("n"))
		return tableAuditPlaced(tableAuditPlacements[n])
	}))
	return httptest.NewServer(mux)
}

// TestSignalTableHostileTexts loads a page whose table holds texts that
// would end or forge a comment, in a signal, a derived value and a shard's
// state, and renders the shard again with the state the browser sends
// back: the browser's values are the server's, no element or comment is
// added, and no table stays.
func TestSignalTableHostileTexts(t *testing.T) {
	srv := tableAuditServer()
	defer srv.Close()
	seen := reactiveDump(t, srv.URL+"/")
	texts, _ := json.Marshal(tableAuditTexts)
	grown, _ := json.Marshal(append(append([]string{}, tableAuditTexts...), "x"))
	shown := tableAuditShown()
	elements := "p button p button button button p textarea p p button"
	want := map[string]any{
		"ready": true, "tables": float64(0), "asText": float64(2), "strangers": float64(0), "elements": elements,
		"length": strconv.Itoa(len(tableAuditTexts)), "grown": strconv.Itoa(len(tableAuditTexts) + 1),
		"out": string(grown), "derived": shown, "escaped": shown, "title": shown, "area": shown,
		"shard": string(texts), "q": "1", "shardAfter": string(texts),
		"tablesAfter": float64(0), "elementsAfter": elements, "strangersAfter": float64(0),
		"errors": []any{},
	}
	for name, value := range want {
		if !reflect.DeepEqual(seen[name], value) {
			t.Errorf("%s: saw %.300v, want %.300v", name, seen[name], value)
		}
	}
	if len(seen) != len(want) {
		t.Errorf("saw %d values, want %d", len(seen), len(want))
	}
}

// TestSignalTablePlacement loads pages with a body end tag where a browser
// reads none: the table is still read, and the page binds.
func TestSignalTablePlacement(t *testing.T) {
	srv := tableAuditServer()
	defer srv.Close()
	for n, snippet := range tableAuditPlacements {
		seen := reactiveDump(t, srv.URL+"/placed/"+strconv.Itoa(n))
		if seen["ready"] != true || seen["tables"] != float64(0) || seen["asText"] != float64(0) || seen["length"] != "1" || seen["grown"] != "2" || len(seen["errors"].([]any)) != 0 {
			t.Errorf("%s: saw %v", snippet, seen)
		}
	}
}
