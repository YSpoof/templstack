//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// boundSensitiveCases are selects of a sensitive field, bound two-way, by the
// value of their signal as the page loads and by their options, the signal's
// marked: chosen is what the visitor chooses before the submission, and shown
// what the select shows after a 422 in place, as a fresh page of the empty
// signal does. The signal is empty then.
var boundSensitiveCases = []struct{ id, value, options, chosen, shown string }{
	{id: "Marked", value: "b", options: `<option value="a">a</option><option value="b" selected>b</option><option value="c">c</option>`, shown: "a"},
	{id: "MarkedChosen", value: "b", options: `<option value="a">a</option><option value="b" selected>b</option><option value="c">c</option>`, chosen: "c", shown: "a"},
	{id: "Placeholder", value: "b", options: `<option value="a">a</option><option value="">none</option><option value="b" selected>b</option>`, shown: ""},
	{id: "Empty", options: `<option value="a">a</option><option value="b">b</option>`, shown: "a"},
	{id: "EmptyDisabled", options: `<option value="a" disabled>a</option><option value="b">b</option>`, shown: "b"},
	{id: "EmptyChosen", options: `<option value="a">a</option><option value="b">b</option>`, chosen: "b", shown: "a"},
}

// TestBoundRowsSensitiveSelectShowsItsDefaultInTheBrowser proves in Chrome
// that a bound select of a sensitive field, which the runtime empties after a
// 422 in place, shows neither the option it was rendered with nor none.
func TestBoundRowsSensitiveSelectShowsItsDefaultInTheBrowser(t *testing.T) {
	const key = "e2e0b0e9"
	gen.RegisterScript(key, `[[(s) => s.get(), ["st"]]]`)
	var names []string
	var fields strings.Builder
	want := map[string]string{}
	for i, c := range boundSensitiveCases {
		names = append(names, c.id)
		entry := fmt.Sprintf(`[%d,"t",%q]`, i+1, c.value)
		fields.WriteString(`<select id="` + c.id + `" name="` + c.id + `" data-ts-model="` + html.EscapeString(boundRowsToken+` [`+entry+`]`) + `">` + c.options + `</select><output><!--ts$ ` + boundRowsToken + ` ` + key + `.0 [` + entry + `]-->` + c.value + `<!--/ts$ ` + boundRowsToken + `--></output>`)
		want[c.id] = c.shown + "/"
	}
	marker, err := json.Marshal([]any{"e2eBound.save", 0, "", []string{}, names})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("POST /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"errors":{"Other":"is wrong"}}`))
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Bound sensitive selects</title><script src="/e2e/recorder.js"></script>` +
			`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + boundRowsToken + `" data-templstack-build="boundrows2"></script></head><body>` +
			`<form novalidate="" method="post" action="/?_form=e2eBound.save" data-ts-form="` + boundRowsToken + ` ` + html.EscapeString(string(marker)) + `"><input id="typed" name="Pin" value="">` + fields.String() + `</form></body></html>`))
	})
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	srv := loggedServer(t, mux)
	defer srv.Close()
	c, stop := openPage(t, srv.URL+"/")
	defer stop()
	for _, s := range boundSensitiveCases {
		if s.chosen != "" {
			c.evaluate(`(() => {
				const select = document.querySelector("#` + s.id + `");
				select.selectedIndex = [...select.options].findIndex((option) => option.value === "` + s.chosen + `");
				for (const type of ["input", "change"]) select.dispatchEvent(new Event(type, { bubbles: true }));
			})()`)
		}
	}
	got := c.evaluate(`(async () => {
		const wait = (ms) => {
			const { promise, resolve } = Promise.withResolvers();
			setTimeout(resolve, ms);
			return promise;
		};
		const marked = document.querySelector("#Marked");
		document.querySelector("form").requestSubmit();
		for (let i = 0; i < 1000 && marked.nextSibling.textContent === "b"; i++) await wait(10);
		await wait(50);
		return JSON.stringify(Object.fromEntries([...document.querySelectorAll("form select")].map((select) => [select.id, (select.selectedOptions[0]?.value ?? "-") + "/" + select.nextSibling.textContent])));
	})()`)
	var text string
	shown := map[string]string{}
	if err := json.Unmarshal([]byte(got), &text); err != nil {
		t.Fatal(got, err)
	}
	if err := json.Unmarshal([]byte(text), &shown); err != nil {
		t.Fatal(text, err)
	}
	for id, value := range want {
		if shown[id] != value {
			t.Errorf("%s: after the submission shows/holds %q, want %q", id, shown[id], value)
		}
	}
}
