//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed morphE2e.js
var morphDriver string

// morphKey is the script key of this test's expression table.
const morphKey = "e2e0f17e"

// morphExpressions: 0 adds a row (counts the version up), 1 reverses the
// rows.
const morphExpressions = `[` +
	`[(v) => () => { v.set($.add(v.get(), 1n)); }, "s"],` +
	`[(r) => () => { r.set(!r.get()); }, "s"]` +
	`]`

// morphToken is the page's token; each shard answer has a token of its own.
const morphToken = "MORPHTOKENMORPHTOKENMORPH2"

// filterContent renders the shard e2eMorph.filter by hand, as the server
// would: a search field bound to its query argument, inside the shard, a
// line naming the query rendered, and a scrollable list of keyed rows, each
// with an unbound note field. version rows stand above the base rows, the
// newest first; reverse reverses them all.
func filterContent(token, query string, version int, reverse bool) string {
	var rows []string
	for i := version; i > 0; i-- {
		rows = append(rows, "new"+strconv.Itoa(i))
	}
	rows = append(rows, "b", "c", "d", "e", "f", "g")
	if reverse {
		slices.Reverse(rows)
	}
	var b strings.Builder
	payload := `[[0,"t",` + strconv.Quote(query) + `]]`
	// A label, then the field, separated by the " " that templ writes
	// between inline siblings; for the query gol a hint with its own space
	// stands between them, inserted and then removed while the field has
	// focus.
	b.WriteString(`<label for="query">Search</label> `)
	if query == "gol" {
		b.WriteString(`<span id="hint">press enter</span> `)
	}
	b.WriteString(`<input id="query" type="search" value="` + html.EscapeString(query) + `" data-ts-model="` + html.EscapeString(token+" "+payload) + `">`)
	b.WriteString(`<p id="count" data-query="` + html.EscapeString(query) + `">` + strconv.Itoa(len(rows)) + ` rows</p>`)
	b.WriteString(`<ul id="rows" style="height:50px;overflow:auto;margin:0;padding:0">`)
	for _, key := range rows {
		b.WriteString(`<li data-templstack-key="` + key + `" style="height:20px"><span>` + key + `</span><input class="note"></li>`)
	}
	b.WriteString(`</ul>`)
	// Scripts the page's parser left unstarted (a non-JavaScript type, no
	// text and no src) and an iframe whose sandbox the answers tighten
	// while they change its srcdoc: replacement runs and loads nothing of
	// the answers, so neither may the update in place.
	if token == morphToken {
		b.WriteString(`<script id="plain" type="text/plain"></script><script id="empty"></script>`)
		b.WriteString(`<iframe id="frame" sandbox="allow-scripts allow-same-origin" srcdoc="<p>old</p>"></iframe>`)
	} else {
		b.WriteString(`<script id="plain">(globalThis.e2eRan ??= []).push("type")</script><script id="empty" src="/e2e/ran.js"></script>`)
		b.WriteString(`<iframe id="frame" srcdoc="` + html.EscapeString(`<script>parent.e2eFrameRan = true</script>`) + `" sandbox="allow-same-origin"></iframe>`)
	}
	return b.String()
}

// morphPage is the page: the shard with its arguments (query 0, version 1,
// reverse 2) and the two buttons outside it. With noMove a script deletes
// moveBefore before the runtime loads, so the browser lacks it.
func morphPage(noMove bool) string {
	head := `<script src="/e2e/recorder.js"></script>`
	if noMove {
		head += `<script>delete Element.prototype.moveBefore; delete Document.prototype.moveBefore; delete DocumentFragment.prototype.moveBefore;</script>`
	}
	args := `[[0,"t",""],[1,"i","0"],[2,"b",false]]`
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Morph</title>` + head +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + morphToken + `" data-templstack-build="morph1"></script></head><body>` +
		`<button id="add" data-ts-` + morphKey + `.0="` + html.EscapeString(morphToken+` e click [[1,"i","0"]]`) + `">add</button>` +
		`<button id="reverse" data-ts-` + morphKey + `.1="` + html.EscapeString(morphToken+` e click [[2,"b",false]]`) + `">reverse</button>` +
		`<div id="shard"><!--ts# ` + morphToken + ` e2eMorph.filter 1 ` + args + `-->` + filterContent(morphToken, "", 0, false) + `<!--/ts# ` + morphToken + `--></div>` +
		`<script type="module" src="/e2e/morph.js"></script></body></html>`
}

// filterShard answers the shard's requests, each with a token of its own.
func filterShard() http.HandlerFunc {
	var mu sync.Mutex
	answers := 0
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Instance string           `json:"instance"`
			Args     [3][3]any        `json:"args"`
			Signals  map[string][]any `json:"signals"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		query, _ := body.Args[0][2].(string)
		version, _ := strconv.Atoi(fmt.Sprint(body.Args[1][2]))
		reverse, _ := body.Args[2][2].(bool)
		mu.Lock()
		answers++
		token := fmt.Sprintf("ANSWER%020d", answers)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Token", token)
		w.Write([]byte(filterContent(token, query, version, reverse)))
	}
}

func morphServer() http.Handler {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("POST "+ui.AssetsPath+"shard/e2eMorph.filter", filterShard())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/morph.js", script(morphDriver))
	mux.Handle("/e2e/ran.js", script(`(globalThis.e2eRan ??= []).push("src")`))
	mux.HandleFunc("/{page}", func(w http.ResponseWriter, r *http.Request) {
		var page string
		switch r.PathValue("page") {
		case "move":
			page = morphPage(false)
		case "nomove":
			page = morphPage(true)
		default:
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(page))
	})
	return mux
}

// TestMorphInTheBrowser runs the driver with moveBefore, which Chrome has,
// and without it, where the runtime puts focus and selection back.
func TestMorphInTheBrowser(t *testing.T) {
	gen.RegisterScript(morphKey, morphExpressions)
	srv := httptest.NewServer(morphServer())
	defer srv.Close()
	for _, page := range []string{"move", "nomove"} {
		t.Run(page, func(t *testing.T) {
			seen := reactiveDump(t, srv.URL+"/"+page)
			want := map[string]any{
				"ready":       true,
				"moveBefore":  page == "move",
				"initialRows": "6 rows",

				// Typing in the middle of the search field's text while its
				// own shard renders again: a hint with its space is inserted
				// before the field, then removed.
				"insertHint": true, "insertSameField": true, "insertFocused": true,
				"searchRendered": "goxl", "searchSameField": true, "searchFocused": true,
				"searchValue": "goxl", "searchCaret": []any{3.0, 3.0},

				// A row added above the focused row.
				"addFirstRow": "new1", "addSameRow": true, "addFocused": true,
				"addValue": "milk", "addCaret": []any{2.0, 2.0}, "scrollKept": true,

				// The rows reversed, the focused row moved.
				"reverseFirstRow": "g", "reverseSameRow": true, "reverseFocused": true,
				"reverseSelection": []any{1.0, 3.0}, "reverseValue": "milk",

				// Nothing of the answers ran: no kept script, no srcdoc
				// under the old sandbox.
				"scriptsRan": []any{}, "frameRan": false,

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
		})
	}
}
