//go:build e2e

package freshload

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
)

// selectsPage is a document whose select is not multiple and has two
// options selected: a disabled placeholder first, a later option after it;
// and two radios of one name, both checked.
const selectsPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Selects</title></head><body>` +
	`<form id="f"><select id="s"><option value="" disabled selected>Choose</option><option value="a">a</option><option value="b" selected>b</option></select>` +
	`<input type="radio" name="Buy" id="r1" value="1" checked><input type="radio" name="Buy" id="r2" value="2" checked></form>` +
	`</body></html>`

// radiosChecked reads the ids of the checked radios named Buy.
const radiosChecked = `[...document.querySelectorAll('input[name="Buy"]')].filter((r) => r.checked).map((r) => r.id)`

// selectsShown reads, in a page with the form f, each select's value, then
// the same after f.reset().
const selectsShown = `(() => {
	const f = document.querySelector("form");
	const values = () => [...f.querySelectorAll("select")].map((s) => s.value);
	const before = values();
	f.reset();
	return [...before, ...values()];
})()`

// notesShown reads the values of the textareas of /choose.
const notesShown = `[document.getElementById("note").value, document.getElementById("other").value]`

// notesWant are those values: the content each writes, whole.
var notesWant = []string{"\nfirst line", "second"}

// followTo follows a link to a path in place and resolves to who rendered
// the page (templstack:navigate's render); %d is how long it waits for that,
// in milliseconds, and %q the path.
const followTo = `(() => {
	const { promise, resolve } = Promise.withResolvers();
	const giveUp = setTimeout(() => resolve("timed out"), %d);
	document.addEventListener("templstack:navigate", (event) => { clearTimeout(giveUp); resolve(event.detail.render); }, { once: true });
	const link = document.createElement("a");
	link.href = %q;
	document.body.append(link);
	link.click();
	link.remove();
	return promise;
})()`

// waitTrue polls expression in the tab until it is true, 20 seconds
// (testscale) at most.
func waitTrue(t *testing.T, c *tab, expression string) {
	t.Helper()
	limit := testscale.Limit(20 * time.Second)
	for start := time.Now(); ; time.Sleep(25 * time.Millisecond) {
		var done bool
		if err := c.evaluate(t, expression, &done); err == nil && done {
			return
		}
		if time.Since(start) > limit {
			t.Fatalf("not true after %v: %s", limit, expression)
		}
	}
}

// TestSelectShowsTheLastSelected proves in Chrome what a form's select
// builds on: of the options selected in the markup of a select that is not
// multiple the browser shows the last, also after form.reset(). Then, on
// /choose, whose form refuses every submission, a document submission of a
// value no option holds shows the author's placeholder, first or last, not
// the first enabled option; a value a later option holds than the
// placeholder shows that option; one an earlier option holds leaves the
// placeholder after it unmarked. A textarea with a form's Field and content
// of its own holds that content whole, a leading line break included, as
// the server renders it and as the page's view does, which the browser
// parses as HTML too.
func TestSelectShowsTheLastSelected(t *testing.T) {
	h := Handler()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /selects", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(selectsPage))
	})
	// bodies are the bodies of the submissions of /choose, in order.
	var bodies []string
	var bodiesMu sync.Mutex
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/choose" {
			body, _ := io.ReadAll(r.Body)
			bodiesMu.Lock()
			bodies = append(bodies, string(body))
			bodiesMu.Unlock()
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		h.ServeHTTP(w, r)
	}))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	b := startBrowser(t, 60*time.Second)
	c := b.open(t, "", "")
	defer c.close(t)

	c.b.Call(t, c.session, "Page.navigate", map[string]any{"url": srv.URL + "/selects"})
	waitTrue(t, c, `location.pathname === "/selects" && document.readyState === "complete"`)
	var shown []string
	if err := c.evaluate(t, selectsShown, &shown); err != nil {
		t.Fatal(err)
	}
	if want := []string{"b", "b"}; !reflect.DeepEqual(shown, want) {
		t.Fatalf("a select with a placeholder and a later option selected shows %q, then after reset; want %q: the rule cannot hold", shown, want)
	}
	var radios []string
	if err := c.evaluate(t, radiosChecked, &radios); err != nil || !reflect.DeepEqual(radios, []string{"r2"}) {
		t.Fatalf("of two radios checked in the markup the browser checks %q (%v), want the last", radios, err)
	}
	c.load(t, srv.URL, "/choose")
	if err := c.evaluate(t, radiosChecked, &radios); err != nil || !reflect.DeepEqual(radios, []string{"buyNo"}) {
		t.Errorf("the first render checks %q (%v), want the author's buyNo", radios, err)
	}

	for _, c2 := range []struct {
		name         string
		record, late string
		// buy is the value the radio buyYes sends, checked; radios the
		// ids of the radios checked after the failure.
		buy    string
		radios []string
		// want: #record's and #late's values, then after reset.
		want []string
		// lateSelected: the values of #late's options that the markup
		// marks selected.
		lateSelected []string
	}{
		{"values no option holds", "zz", "zz", "zz", []string{}, []string{"", "", "", ""}, []string{""}},
		{"a later and an earlier option", "b", "x", "true", []string{"buyYes"}, []string{"b", "x", "b", "x"}, []string{"x"}},
	} {
		t.Run(c2.name, func(t *testing.T) {
			c.load(t, srv.URL, "/choose")
			// A document submission, past the runtime, of each value: one no
			// option holds is added as an option first, as a forged request
			// or a record deleted meanwhile sends it.
			submit := `(() => {
				const f = document.getElementById("choose");
				for (const [id, v] of [["record", ` + strconv.Quote(c2.record) + `], ["late", ` + strconv.Quote(c2.late) + `]]) {
					const s = document.getElementById(id);
					if (![...s.options].some((o) => o.value === v)) s.add(new Option(v, v));
					s.value = v;
				}
				const yes = document.getElementById("buyYes");
				yes.value = ` + strconv.Quote(c2.buy) + `;
				yes.checked = true;
				HTMLFormElement.prototype.submit.call(f);
			})()`
			if err := c.evaluate(t, submit, nil); err != nil {
				t.Fatal(err)
			}
			waitTrue(t, c, `location.search === "?_form=freshload.choose" && document.readyState === "complete" && document.querySelector(".recordError")?.textContent === "is gone"`)
			var shown []string
			if err := c.evaluate(t, selectsShown, &shown); err != nil {
				t.Fatal(err)
			}
			var marked []string
			if err := c.evaluate(t, `[...document.querySelectorAll("#late option[selected]")].map((o) => o.value)`, &marked); err != nil {
				t.Fatal(err)
			}
			var radios []string
			if err := c.evaluate(t, radiosChecked, &radios); err != nil || !reflect.DeepEqual(radios, c2.radios) {
				t.Errorf("after the failure the radios checked are %q (%v), want %q", radios, err, c2.radios)
			}
			var notes []string
			if err := c.evaluate(t, notesShown, &notes); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(notes, notesWant) {
				t.Errorf("after the failure the textareas hold %q, want %q", notes, notesWant)
			}
			if !reflect.DeepEqual(shown, c2.want) || !reflect.DeepEqual(marked, c2.lateSelected) {
				var markup string
				c.evaluate(t, `document.getElementById("choose").outerHTML`, &markup)
				t.Errorf("shows %q, #late marks %q; want %q, %q in\n%s", shown, marked, c2.want, c2.lateSelected, markup)
			}
		})
	}
	t.Run("a checkbox the visitor unchecked stays unchecked", func(t *testing.T) {
		c.load(t, srv.URL, "/choose")
		var keep bool
		if err := c.evaluate(t, `document.getElementById("keep").checked`, &keep); err != nil || !keep {
			t.Fatalf("the first render does not check the author's box: %v %v", keep, err)
		}
		bodiesMu.Lock()
		bodies = nil
		bodiesMu.Unlock()
		uncheck := `(() => {
			document.getElementById("keep").checked = false;
			HTMLFormElement.prototype.submit.call(document.getElementById("choose"));
		})()`
		failed := `location.search === "?_form=freshload.choose" && document.readyState === "complete" && document.querySelector(".recordError")?.textContent === "is gone"`
		if err := c.evaluate(t, uncheck, nil); err != nil {
			t.Fatal(err)
		}
		waitTrue(t, c, failed)
		if err := c.evaluate(t, `document.getElementById("keep").checked`, &keep); err != nil || keep {
			t.Errorf("after the failure the box is checked again: %v %v", keep, err)
		}
		// The second save, as the page shows it.
		if err := c.evaluate(t, `(() => { document.querySelector(".recordError").textContent = ""; HTMLFormElement.prototype.submit.call(document.getElementById("choose")); })()`, nil); err != nil {
			t.Fatal(err)
		}
		waitTrue(t, c, failed)
		bodiesMu.Lock()
		defer bodiesMu.Unlock()
		if len(bodies) != 2 || strings.Contains(bodies[0], "Keep=") || strings.Contains(bodies[1], "Keep=") {
			t.Errorf("the submissions sent %q, want two without Keep", bodies)
		}
	})
	t.Run("a block rendered again keeps its textareas' text", func(t *testing.T) {
		c.load(t, srv.URL, "/choose")
		var values []string
		read := `[document.getElementById("typed").value, document.getElementById("kept").value, document.getElementById("round").textContent]`
		if err := c.evaluate(t, read, &values); err != nil || !reflect.DeepEqual(values, []string{"\nlead", "\nlead", "0"}) {
			t.Fatalf("first render: %q (%v)", values, err)
		}
		act := `(() => {
			const typed = document.getElementById("typed");
			typed.value = "typed";
			typed.dispatchEvent(new Event("input", { bubbles: true }));
			document.getElementById("again").click();
			document.getElementById("again").click();
		})()`
		if err := c.evaluate(t, act, nil); err != nil {
			t.Fatal(err)
		}
		waitTrue(t, c, `document.getElementById("round").textContent === "2"`)
		if err := c.evaluate(t, read, &values); err != nil || !reflect.DeepEqual(values, []string{"typed", "\nlead", "2"}) {
			t.Errorf("after two renders of the block: %q (%v), want the typed text and the content whole", values, err)
		}
	})
	t.Run("textareas rendered by the server and by the view", func(t *testing.T) {
		ui.ServerNavigation(false)
		defer ui.ServerNavigation(true)
		c.load(t, srv.URL, "/choose")
		var notes []string
		if err := c.evaluate(t, notesShown, &notes); err != nil || !reflect.DeepEqual(notes, notesWant) {
			t.Errorf("rendered by the server the textareas hold %q (%v), want %q", notes, err, notesWant)
		}
		// The first navigation to a route loads its view; the next one,
		// once the view's module is there, renders the page from it.
		c.load(t, srv.URL, "/edit")
		c.waitViews(t)
		var render string
		for _, path := range []string{"/choose", "/edit", "/choose"} {
			if err := c.evaluate(t, fmt.Sprintf(followTo, testscale.Limit(20*time.Second).Milliseconds(), path), &render); err != nil {
				t.Fatal(err)
			}
			c.waitViews(t, path)
		}
		if render != "browser" {
			t.Fatalf("the view did not render /choose: %q", render)
		}
		notes = nil
		if err := c.evaluate(t, notesShown, &notes); err != nil || !reflect.DeepEqual(notes, notesWant) {
			t.Errorf("rendered by the view the textareas hold %q (%v), want %q", notes, err, notesWant)
		}
	})
}
