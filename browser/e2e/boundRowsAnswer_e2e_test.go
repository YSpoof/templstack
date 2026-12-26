//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// boundAnswerSelects writes the selects of the shard e2eBoundAnswer.lists as
// the server does, which has the signal of the two-way ones at b, whatever the
// browser holds: one of the page, and one whose value the browser stores. An
// answer adds another of the page.
func boundAnswerSelects(token string, count int) string {
	const key = "e2e0b0ea"
	model := func(entry string) string {
		return ` data-ts-model="` + html.EscapeString(token+` [`+entry+`]`) + `"`
	}
	const marked = `<option value="a">a</option><option value="b" selected>b</option><option value="c">c</option></select>`
	fresh := ""
	if count > 0 {
		fresh = `<select id="fresh"` + model(`[1,"t","b"]`) + `>` + marked
	}
	return `<select id="page"` + model(`[1,"t","b"]`) + `>` + marked +
		`<select id="stored"` + model(`[2,"t","b",["l","boundRows.stored"]]`) + `>` + marked +
		`<select id="chosen" value="zz" data-ts-` + key + `.2="` + html.EscapeString(token+` b value [[3,"t","zz"]]`) + `">` + marked +
		`<p id="count">` + strconv.Itoa(count) + `</p>` + fresh
}

// TestBoundRowsAnswerMarksAnOldValueInTheBrowser proves in Chrome that the
// mark a shard's answer puts on the option of a value the signal no longer has,
// or never had in the browser, is not shown for a value no option holds, nor
// the page's own as it starts or that of a select an answer adds, and that the
// visitor's choice stays through such an answer.
func TestBoundRowsAnswerMarksAnOldValueInTheBrowser(t *testing.T) {
	const key = "e2e0b0ea"
	gen.RegisterScript(key, `[[(n) => () => { n.set($.add(n.get(), 1n)); }, ["si"]],[(s) => () => { s.set("zz"); }, ["st"]],[(s) => s.get(), ["st"]]]`)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.HandleFunc("POST "+ui.AssetsPath+"shard/e2eBoundAnswer.lists", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Args [1][3]any `json:"args"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		count, _ := strconv.Atoi(fmt.Sprint(body.Args[0][2]))
		token := fmt.Sprintf("ANSWER%020d", count)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Token", token)
		w.Write([]byte(boundAnswerSelects(token, count)))
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Bound selects in an answer</title><script src="/e2e/recorder.js"></script>` +
			`<script>localStorage.setItem("boundRows.stored", '"zz"')</script>` +
			`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + boundRowsToken + `" data-templstack-build="boundrows3"></script></head><body>` +
			`<button id="again" data-ts-` + key + `.0="` + html.EscapeString(boundRowsToken+` e click [[0,"i","0"]]`) + `">again</button>` +
			`<button id="leave" data-ts-` + key + `.1="` + html.EscapeString(boundRowsToken+` e click [[1,"t","b"]]`) + `">leave</button>` +
			`<div><!--ts# ` + boundRowsToken + ` e2eBoundAnswer.lists 1 [[0,"i","0"]]-->` + boundAnswerSelects(boundRowsToken, 0) + `<!--/ts# ` + boundRowsToken + `--></div></body></html>`))
	})
	srv := loggedServer(t, mux)
	defer srv.Close()
	c, stop := openPage(t, srv.URL+"/")
	defer stop()
	const shown = `["page", "stored", "chosen", "fresh"].map((id) => document.getElementById(id)?.selectedOptions[0]?.value ?? "-").join(" ")`
	for _, step := range []struct{ do, want string }{
		{do: ``, want: "b a b -"},
		{do: `const select = document.getElementById("chosen");
			select.selectedIndex = 2;
			for (const type of ["input", "change"]) select.dispatchEvent(new Event(type, { bubbles: true }));
			document.getElementById("leave").click();
			await wait(20);`, want: "a a c -"},
		{do: `await again("1");`, want: "a a c a"},
		{do: `await again("2");`, want: "a a c a"},
	} {
		got := c.evaluate(`(async () => {
			const wait = (ms) => {
				const { promise, resolve } = Promise.withResolvers();
				setTimeout(resolve, ms);
				return promise;
			};
			const again = async (count) => {
				document.getElementById("again").click();
				for (let i = 0; i < 1000 && document.getElementById("count").textContent !== count; i++) await wait(10);
				await wait(20);
			};
			` + step.do + `
			return ` + shown + `;
		})()`)
		if got != strconv.Quote(step.want) {
			t.Errorf("after %q: page, stored, chosen and fresh show %s, want %q", step.do, got, step.want)
		}
	}
}
