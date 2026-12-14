//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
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

//go:embed signalTableE2e.js
var signalTableDriver string

// signalTableKey is the script key of this test's expression table.
const signalTableKey = "e2e7ab00"

const signalTableExpressions = `[` +
	`[(s) => String(s.get().length), ["st"]],` + // 0: the length of a string
	`[(s) => () => { s.set(s.get() + "x"); }, ["st"]],` + // 1: a click that grows it
	`[(q) => () => { q.set(q.get() + 1n); }, ["si"]],` + // 2: a click that renders the shard again
	`[(text) => text, ["t"]]` + // 3: a derived value of a plain string
	`]`

// attributes writes the attributes of a, a handler marker.
func attributes(a templ.Attributer) string {
	var b strings.Builder
	for _, kv := range a.Items() {
		b.WriteString(` ` + kv.Key + `="` + html.EscapeString(kv.Value.(string)) + `"`)
	}
	return b.String()
}

// signalTableBlob is a shard whose content captures a derived value of a
// string of 2 MB and q bytes in two markers: its answer's table holds it
// once, and a request sends none of it (a derived value is not sent).
var signalTableBlob = ui.NewShard1("e2eTable.blob", func(q rx.Signal[int]) templ.Component {
	return rawHTML(func(ctx context.Context) string {
		text := strings.Repeat("b", 2<<20+q.Get())
		blob := ref.DerivedRef(ctx, signalTableKey+".3", text, text)
		var shown, again strings.Builder
		_ = ref.TextRef(signalTableKey+".0", strconv.Itoa(len(blob.Get())), blob).Render(ctx, &shown)
		_ = ref.TextRef(signalTableKey+".0", strconv.Itoa(len(blob.Get())), blob).Render(ctx, &again)
		return `<p id="blob">` + shown.String() + `</p><p id="again">` + again.String() + `</p>`
	})
})

// signalTablePage holds a string of 3 MB captured by a text and a handler,
// and the shard.
func signalTablePage() templ.Component {
	var big rx.Signal[string]
	var q rx.Signal[int]
	body := rawHTML(func(ctx context.Context) string {
		big = rx.State(ctx, strings.Repeat("a", 3<<20))
		q = rx.State(ctx, 0)
		var text strings.Builder
		_ = ref.TextRef(signalTableKey+".0", strconv.Itoa(len(big.Get())), big).Render(ctx, &text)
		return `<p id="len">` + text.String() + `</p>` +
			`<button id="grow"` + attributes(ref.OnRef(ctx, "click", signalTableKey+".1", func() {}, big)) + `>grow</button>` +
			`<button id="bump"` + attributes(ref.OnRef(ctx, "click", signalTableKey+".2", func() {}, q)) + `>bump</button>`
	})
	shard := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error { return signalTableBlob.Component(q).Render(ctx, w) })
	head := rawHTML(func(context.Context) string {
		return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Table</title><script src="/e2e/recorder.js"></script>`
	})
	open := rawHTML(func(context.Context) string { return `</head><body>` })
	end := rawHTML(func(context.Context) string {
		return `<script type="module" src="/e2e/signalTable.js"></script></body></html>`
	})
	return inOrder(head, ui.Scripts(), open, body, shard, end)
}

// TestSignalTableInTheBrowser loads a page whose signal table holds several
// megabytes, changes a signal through a handler, and renders a shard whose
// answer's table holds several megabytes too: everything binds, and no
// table stays in the document.
func TestSignalTableInTheBrowser(t *testing.T) {
	gen.RegisterScript(signalTableKey, signalTableExpressions)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/signalTable.js", script(signalTableDriver))
	mux.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return signalTablePage() }))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	want := map[string]any{
		"ready": true, "length": "3145728", "blob": "2097152", "tablesAtLoad": float64(0),
		"grown": "3145729", "blobAfter": "2097153", "again": "2097153", "tablesAfter": float64(0),
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
