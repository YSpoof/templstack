//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"html"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// boundKeptKey is the script key of the table of boundKeptPage: 0 is the text
// of a string.
const boundKeptKey = "e2e0b0eb"

func init() { gen.RegisterScript(boundKeptKey, `[[(s) => s.get(), ["st"]]]`) }

// boundKeptSelects are the selects of boundKeptPage, whose signals hold zz in
// the browser, a value no option has: two bound two-way, to page state and to a
// signal the browser stores, whose option the server marked for its own value
// b, one bound one way, and one like the second that nobody touches.
var boundKeptSelects = []struct {
	id, entry      string
	oneWay, marked bool
}{
	{id: "page", entry: `[0,"t","zz"]`},
	{id: "stored", entry: `[1,"t","b",["l","boundRows.kept"]]`, marked: true},
	{id: "oneWay", entry: `[2,"t","zz"]`, oneWay: true},
	{id: "untouched", entry: `[3,"t","b",["l","boundRows.untouched"]]`, marked: true},
}

// boundKeptPage is the page of the selects. Before the runtime starts it keeps
// what they show in the variable before. It listens on a channel /other sends
// to, and Chrome drops a page that gets a message from its back/forward cache:
// it then loads the page anew and restores what its fields showed.
func boundKeptPage() string {
	var selects strings.Builder
	for _, s := range boundKeptSelects {
		bound := ` data-ts-model="` + html.EscapeString(boundRowsToken+` [`+s.entry+`]`) + `"`
		if s.oneWay {
			bound = ` value="zz" data-ts-` + boundKeptKey + `.0="` + html.EscapeString(boundRowsToken+` b value [`+s.entry+`]`) + `"`
		}
		mark, value := "", "zz"
		if s.marked {
			mark, value = " selected", "b"
		}
		selects.WriteString(`<p><select id="` + s.id + `" name="` + s.id + `"` + bound + `><option value="a">a</option><option value="b"` + mark + `>b</option><option value="c">c</option></select>` +
			`<output id="signal-` + s.id + `"><!--ts$ ` + boundRowsToken + ` ` + boundKeptKey + `.0 [` + s.entry + `]-->` + value + `<!--/ts$ ` + boundRowsToken + `--></output></p>`)
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Choices kept</title><script src="/e2e/recorder.js"></script>` +
		`<script>for (const name of ["kept", "untouched"]) localStorage.setItem("boundRows." + name, '"zz"');
globalThis.channel = new BroadcastChannel("boundRows.kept");
channel.onmessage = () => {};
const showing = () => Array.from(document.querySelectorAll("select"), (select) => select.selectedOptions[0]?.value ?? "-").join(" ");</script>` +
		`<script type="module">globalThis.before = showing();</script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + boundRowsToken + `" data-templstack-build="boundrows4"></script></head><body>` +
		selects.String() + `</body></html>`
}

// boundKeptServer serves the page, and a plain one at /other. runtime.js waits
// for hold, if not nil, to be closed.
func boundKeptServer(t *testing.T, hold <-chan struct{}) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc(ui.AssetsPath+"runtime.js", func(w http.ResponseWriter, r *http.Request) {
		if hold != nil {
			select {
			case <-hold:
			case <-r.Context().Done():
				return
			}
		}
		ui.Assets().ServeHTTP(w, r)
	})
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	page := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.HandleFunc("/{$}", page(boundKeptPage()))
	mux.HandleFunc("/other", page(`<!DOCTYPE html><title>Other</title><script>new BroadcastChannel("boundRows.kept").postMessage("left")</script><p>other</p>`))
	return loggedServer(t, mux).URL
}

// boundKeptWait waits for done, up to 20 seconds (testscale).
func boundKeptWait(t *testing.T, what string, done func() bool) {
	t.Helper()
	limit := testscale.Limit(20 * time.Second)
	for start := time.Now(); !done(); time.Sleep(25 * time.Millisecond) {
		if time.Since(start) > limit {
			t.Fatalf("%s: not after %v", what, limit)
		}
	}
}

// boundKeptChoose has the visitor choose c in every select but the last.
const boundKeptChoose = `(() => {
	for (const select of [...document.querySelectorAll("select")].slice(0, -1)) {
		select.selectedIndex = 2;
		for (const type of ["input", "change"]) select.dispatchEvent(new Event(type, { bubbles: true }));
	}
})()`

// boundKeptSeen returns what the selects showed before the runtime started and
// show now, and what their signals hold.
func boundKeptSeen(t *testing.T, c *cdp) (before, shown, held string) {
	t.Helper()
	var text string
	var seen [3]string
	got := c.evaluate(`(async () => {
		const { promise, resolve } = Promise.withResolvers();
		setTimeout(resolve, 100);
		await promise;
		return JSON.stringify([globalThis.before, showing(), Array.from(document.querySelectorAll("output"), (output) => output.textContent).join(" ")]);
	})()`)
	if err := json.Unmarshal([]byte(got), &text); err != nil {
		t.Fatal(got, err)
	}
	if err := json.Unmarshal([]byte(text), &seen); err != nil {
		t.Fatal(text, err)
	}
	if errors := c.evaluate(`globalThis.e2eErrors.join("; ")`); errors != `""` {
		t.Errorf("console errors: %s", errors)
	}
	return seen[0], seen[1], seen[2]
}

// TestBoundRowsKeepARestoredChoiceInTheBrowser proves in Chrome that an option
// the browser restored, as the visitor came back through the history, stays as
// the runtime starts, where the signal holds a value no option has, and that a
// mark of the server's value alone does not. Chrome restores nothing where the
// page is loaded again.
func TestBoundRowsKeepARestoredChoiceInTheBrowser(t *testing.T) {
	url := boundKeptServer(t, nil)
	c, stop := openPage(t, url+"/")
	defer stop()
	if before, shown, held := boundKeptSeen(t, c); before != "a b a b" || shown != "a a a a" || held != "zz zz zz zz" {
		t.Errorf("a new page: the selects showed %q, show %q, the signals hold %q; want %q, %q, %q", before, shown, held, "a b a b", "a a a a", "zz zz zz zz")
	}
	c.evaluate(boundKeptChoose)
	// The page left, should Chrome bring it back whole, is not ready.
	c.evaluate(`document.documentElement.dataset.templstack = "left"`)
	c.call("Page.navigate", map[string]any{"url": url + "/other"})
	boundKeptWait(t, "the other page", func() bool {
		return c.evaluate(`document.querySelector("p")?.textContent ?? ""`) == strconv.Quote("other")
	})
	var history struct {
		CurrentIndex int `json:"currentIndex"`
		Entries      []struct {
			ID int `json:"id"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(c.call("Page.getNavigationHistory", nil), &history); err != nil || history.CurrentIndex < 1 {
		t.Fatal(history, err)
	}
	c.call("Page.navigateToHistoryEntry", map[string]any{"entryId": history.Entries[history.CurrentIndex-1].ID})
	boundKeptWait(t, "the page again", c.ready)
	if _, shown, held := boundKeptSeen(t, c); shown != "c c c a" || held != "zz zz zz zz" {
		t.Errorf("the page again: the selects show %q, the signals hold %q; want %q, %q", shown, held, "c c c a", "zz zz zz zz")
	}
}

// TestBoundRowsKeepAnEarlyChoiceInTheBrowser proves in Chrome that an option
// the visitor chose before the runtime started stays as it starts, where the
// signal holds a value no option has.
func TestBoundRowsKeepAnEarlyChoiceInTheBrowser(t *testing.T) {
	hold := make(chan struct{})
	release := sync.OnceFunc(func() { close(hold) })
	url := boundKeptServer(t, hold)
	defer release()
	c, stop := loadPage(t, url+"/", time.Minute)
	defer stop()
	boundKeptWait(t, "the selects", func() bool { return c.evaluate(`document.querySelectorAll("select").length`) == "4" })
	boundKeptWait(t, "the parsed page", func() bool { return c.evaluate(`globalThis.before ?? ""`) == strconv.Quote("a b a b") })
	c.evaluate(boundKeptChoose)
	if c.ready() {
		t.Fatal("the runtime started before the choice")
	}
	release()
	boundKeptWait(t, "the runtime", c.ready)
	_, shown, held := boundKeptSeen(t, c)
	if shown != "c c c a" || held != "zz zz zz zz" {
		t.Errorf("the selects show %q, the signals hold %q; want %q, %q", shown, held, "c c c a", "zz zz zz zz")
	}
}
