//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed mountE2e.js
var mountDriver string

// mountKey is the script key of this test's expression table: 0 counts a
// signal up (the buttons add and again), 1 is a row's mount handler, which
// notes its row and focuses the row's heading through its element
// reference.
const mountKey = "e2e3a047"

const mountExpressions = `[` +
	`[(n) => () => { n.set($.add(n.get(), 1n)); }, "s"],` +
	`[(heading, key) => () => { (globalThis.e2eMounts ??= []).push(key); heading.focus(); }, ["r", "t"]]` +
	`]`

const mountToken = "MOUNTTOKENMOUNTTOKENMOUNT1"

// mountContent renders the shard e2eMount.rows by hand, as the server would:
// a line with the arguments rendered, then rows keyed r1..rN, each a heading
// with an element reference and a mount handler that focuses it.
func mountContent(token string, rows, again int) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<p id="state" data-rows="%d" data-again="%d"></p><ul>`, rows, again)
	for i := 1; i <= rows; i++ {
		key := "r" + strconv.Itoa(i)
		id := `"1:` + strconv.Itoa(i) + `"`
		mount := ` data-ts-` + mountKey + `.1="` + html.EscapeString(token+` t mount [`+id+`,"`+key+`"]`) + `"`
		b.WriteString(`<li data-templstack-key="` + key + `"` + mount + `><h3 id="h` + key + `" tabindex="-1" data-ts-ref="` + html.EscapeString(token+" 1:"+strconv.Itoa(i)) + `">` + key + `</h3></li>`)
	}
	b.WriteString(`</ul>`)
	return b.String()
}

// mountPage is the page: a field outside the shard, the buttons add (rows,
// argument 0) and again (argument 1), and the shard with one row.
func mountPage() string {
	click := func(index, payload string) string {
		return ` data-ts-` + mountKey + `.` + index + `="` + html.EscapeString(mountToken+` e click `+payload) + `"`
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Mount</title><script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + mountToken + `" data-templstack-build="mount1"></script></head><body>` +
		`<input id="other">` +
		`<button id="add"` + click("0", `[[0,"i","1"]]`) + `>add</button>` +
		`<button id="again"` + click("0", `[[1,"i","0"]]`) + `>again</button>` +
		`<div><!--ts# ` + mountToken + ` e2eMount.rows 1 [[0,"i","1"],[1,"i","0"]]-->` + mountContent(mountToken, 1, 0) + `<!--/ts# ` + mountToken + `--></div>` +
		`<script type="module" src="/e2e/mount.js"></script></body></html>`
}

// mountShard answers the shard's requests, each with a token of its own.
func mountShard() http.HandlerFunc {
	var mu sync.Mutex
	answers := 0
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Args [2][3]any `json:"args"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		rows, _ := strconv.Atoi(fmt.Sprint(body.Args[0][2]))
		again, _ := strconv.Atoi(fmt.Sprint(body.Args[1][2]))
		mu.Lock()
		answers++
		token := fmt.Sprintf("MOUNTANSWER%015d", answers)
		mu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Token", token)
		w.Write([]byte(mountContent(token, rows, again)))
	}
}

// TestMountInTheBrowser renders a shard with a keyed list again and again:
// the row of the page's bind and each row a render adds take focus once,
// through on.Mount and an element reference; renders that keep the rows
// leave focus where the visitor put it, in a field outside the shard.
func TestMountInTheBrowser(t *testing.T) {
	gen.RegisterScript(mountKey, mountExpressions)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("POST "+ui.AssetsPath+"shard/e2eMount.rows", mountShard())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/mount.js", jsScript(mountDriver))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(mountPage()))
	})
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"ready":         true,
		"afterBind":     "hr1",
		"afterAdd":      "hr2",
		"afterAgain":    []any{"other", "other", "other"},
		"afterAddAgain": "hr3",
		"afterLast":     "other",
		"mounts":        []any{"r1", "r2", "r3"},
		"errors":        []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
