//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed foreignE2e.js
var foreignDriver string

// foreignKey is the script key of this test's expression table: 0 counts
// the signal n up.
const foreignKey = "e2e5f0a1"

const foreignExpressions = `[[(n) => () => { n.set($.add(n.get(), 1n)); }, "s"]]`

const foreignToken = "FOREIGNTOKENFOREIGNTOKEN01"

// foreignContent renders shard name for n, as the server would. Each shard
// sits in another parsing context of the page: dots in SVG, note in a
// foreignObject (HTML again), rows in a tbody, options in a select, digits
// in MathML, word in an mtext and span in an annotation-xml of HTML (both
// HTML again). An answer's dots carry an SVG script, which must not run.
func foreignContent(name, token string, n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		k := strconv.Itoa(i)
		switch name {
		case "e2eForeign.dots":
			b.WriteString(`<circle data-templstack-key="c` + k + `" cx="` + strconv.Itoa(10*i) + `" cy="10" r="` + strconv.Itoa(n) + `"></circle>`)
		case "e2eForeign.rows":
			b.WriteString(`<tr data-templstack-key="r` + k + `"><td>` + k + `</td></tr>`)
		case "e2eForeign.options":
			b.WriteString(`<option value="` + k + `">` + k + `</option>`)
		case "e2eForeign.digits":
			b.WriteString(`<mn>` + k + `</mn>`)
		}
	}
	switch name {
	case "e2eForeign.dots":
		if token != foreignToken {
			b.WriteString(`<script>(globalThis.e2eRan ??= []).push("svg")</script>`)
		}
	case "e2eForeign.note", "e2eForeign.span":
		b.WriteString(`<span class="note">` + strconv.Itoa(n) + `</span>`)
	case "e2eForeign.word":
		b.WriteString(`<b>` + strconv.Itoa(n) + `</b>`)
	}
	return b.String()
}

// foreignPage is the page: every shard takes the signal n, which the button
// counts up.
func foreignPage() string {
	instance := 0
	shard := func(name string) string {
		instance++
		return `<!--ts# ` + foreignToken + ` ` + name + ` ` + strconv.Itoa(instance) + ` [[0,"i","1"]]-->` + foreignContent(name, foreignToken, 1) + `<!--/ts# ` + foreignToken + `-->`
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Foreign</title><script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + foreignToken + `" data-templstack-build="foreign1"></script></head><body>` +
		`<button id="add" data-ts-` + foreignKey + `.0="` + foreignToken + ` e click [[0,&quot;i&quot;,&quot;1&quot;]]">add</button>` +
		`<svg id="pic" width="100" height="100"><g id="dots">` + shard("e2eForeign.dots") + `</g>` +
		`<foreignObject id="fo" width="100" height="50">` + shard("e2eForeign.note") +
		`<svg id="inner"><g id="innerDots">` + shard("e2eForeign.dots") + `</g></svg></foreignObject></svg>` +
		`<table><tbody id="rows">` + shard("e2eForeign.rows") + `</tbody></table>` +
		`<select id="options">` + shard("e2eForeign.options") + `</select>` +
		`<math><mrow id="digits">` + shard("e2eForeign.digits") + `</mrow><mtext id="word">` + shard("e2eForeign.word") + `</mtext>` +
		`<semantics><mi>x</mi><annotation-xml id="annotation" encoding="text/html">` + shard("e2eForeign.span") + `</annotation-xml></semantics></math>` +
		`<script type="module" src="/e2e/foreign.js"></script></body></html>`
}

// foreignShard answers every shard's requests, each with a token of its own.
func foreignShard() http.HandlerFunc {
	var mu sync.Mutex
	answers := 0
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Args [1][3]any `json:"args"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		n, _ := strconv.Atoi(fmt.Sprint(body.Args[0][2]))
		mu.Lock()
		answers++
		token := fmt.Sprintf("ANSWER%020d", answers)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Token", token)
		w.Write([]byte(foreignContent(r.PathValue("name"), token, n)))
	}
}

func foreignServer() http.Handler {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("POST "+ui.AssetsPath+"shard/{name}", foreignShard())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/foreign.js", script(foreignDriver))
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(foreignPage()))
	})
	return mux
}

// TestShardInSvgAndForeignContent updates shards placed in SVG, MathML, a
// foreignObject, a tbody and a select: each answer is parsed where the
// shard stands, as the page's own parser did.
func TestShardInSvgAndForeignContent(t *testing.T) {
	gen.RegisterScript(foreignKey, foreignExpressions)
	srv := httptest.NewServer(foreignServer())
	defer srv.Close()
	seen := reactiveDump(t, srv.URL+"/")
	svg := "http://www.w3.org/2000/svg"
	xhtml := "http://www.w3.org/1999/xhtml"
	mathml := "http://www.w3.org/1998/Math/MathML"
	want := map[string]any{
		"ready":         true,
		"dots":          []any{svg + " circle c1 10 2", svg + " circle c2 20 2"},
		"dotKept":       true,
		"innerDots":     []any{svg + " circle c1 10 2", svg + " circle c2 20 2"},
		"innerDotKept":  true,
		"picShown":      true,
		"note":          []any{xhtml + " span 2"},
		"rows":          []any{xhtml + " tr 1", xhtml + " tr 2"},
		"options":       []any{xhtml + " option 1", xhtml + " option 2"},
		"digits":        []any{mathml + " mn 1", mathml + " mn 2"},
		"digitKept":     true,
		"word":          []any{xhtml + " b 2"},
		"annotation":    []any{xhtml + " span 2"},
		"scriptsRan":    []any{},
		"consoleErrors": []any{},
	}
	for key, value := range want {
		if !reflect.DeepEqual(seen[key], value) {
			t.Errorf("%s: saw %#v, want %#v", key, seen[key], value)
		}
	}
	for key, value := range seen {
		if _, ok := want[key]; !ok {
			t.Errorf("unexpected %s: %#v", key, value)
		}
	}
}
