//go:build e2e

package browsercases

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// filterServer serves the tree, answering each render of /filter and /record after
// delay; asked are the queries of the pages asked for in place.
type filterServer struct {
	*httptest.Server
	mu    sync.Mutex
	asked []string
}

func newFilterServer(t *testing.T, delay time.Duration) *filterServer {
	t.Helper()
	s := &filterServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.URL.Path == "/filter" || r.URL.Path == "/record") && r.Header.Get("X-Templstack-Navigate") == "1" {
			s.mu.Lock()
			s.asked = append(s.asked, r.URL.RawQuery)
			s.mu.Unlock()
			time.Sleep(delay)
		}
		Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *filterServer) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.asked)
}

// typeKeys types text into the focused element with real key events, 60 ms
// apart; \b is Backspace.
func (c *cdp) typeKeys(text string) {
	c.t.Helper()
	for _, r := range text {
		down := map[string]any{"type": "keyDown", "key": string(r), "text": string(r)}
		if r == '\b' {
			down = map[string]any{"type": "keyDown", "key": "Backspace", "code": "Backspace", "windowsVirtualKeyCode": 8}
		}
		c.call("Input.dispatchKeyEvent", down)
		c.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": down["key"]})
		time.Sleep(60 * time.Millisecond)
	}
}

// onBothDrivers runs test with the page at path open under the Navigation
// API driver and under the History driver, the API hidden, its answers
// after delay.
func onBothDrivers(t *testing.T, delay time.Duration, path string, test func(t *testing.T, c *cdp, srv *filterServer)) {
	for _, driver := range []struct{ name, before string }{{"api", ""}, {"history", `delete globalThis.NavigateEvent;`}} {
		t.Run(driver.name, func(t *testing.T) {
			srv := newFilterServer(t, delay)
			c := openPageWith(t, srv.URL+path, driver.before)
			test(t, c, srv)
			c.noErrors()
		})
	}
}

// expect fails unless expression gives want.
func (c *cdp) expect(what, expression, want string) {
	c.t.Helper()
	if got := c.evaluate(expression); got != quote(want) {
		c.t.Errorf("%s: %s, want %q", what, got, want)
	}
}

const shownNow = `[document.querySelector("#shown").textContent, document.querySelector("#q").value, location.search].join(" ")`

// An answer for an address that is no longer the written one is never shown:
// a letter typed and taken back, and a second one, while the server takes
// its time.
func TestSupersededRenderIsNeverShown(t *testing.T) {
	onBothDrivers(t, 1500*time.Millisecond, "/filter", func(t *testing.T, c *cdp, srv *filterServer) {
		c.click("#q")
		c.typeKeys("a")
		time.Sleep(600 * time.Millisecond) // written, asked for
		c.typeKeys("\b")
		time.Sleep(3 * time.Second)
		c.expect("a, then nothing", shownNow, "|up|0  ")
		c.typeKeys("a")
		time.Sleep(600 * time.Millisecond)
		c.typeKeys("b")
		time.Sleep(1100 * time.Millisecond)
		c.typeKeys("\b")
		c.waitFor(`document.querySelector("#shown").textContent === "a|up|0"`)
		time.Sleep(2 * time.Second)
		c.expect("a, ab, then a", shownNow, "a|up|0 a ?q=a")
		if n := srv.count(); n != 4 {
			t.Errorf("%d pages asked for: %q, want 4", n, srv.asked)
		}
	})
}

// A number being typed keeps its text across a render: a point, a zero that
// changes no value, and nothing at all.
func TestNumberTypedAcrossARender(t *testing.T) {
	const field = `document.querySelector("[name=price]")`
	for _, typed := range []struct{ name, first, then, want string }{
		{"zero", "1.0", "5", "1.05"}, {"point", "1.", "5", "1.5"}, {"empty", "\b", "", ""}, {"minus", "-", "4", "-4"}, {"uncovered", "1.5\b", "7", "1.7"},
	} {
		t.Run(typed.name, func(t *testing.T) {
			onBothDrivers(t, 1200*time.Millisecond, "/filter", func(t *testing.T, c *cdp, _ *filterServer) {
				c.click("#q")
				c.typeKeys("a")
				time.Sleep(500 * time.Millisecond)
				c.evaluate(field + `.select()`)
				c.evaluate(field + `.focus()`)
				c.typeKeys(typed.first)
				time.Sleep(1500 * time.Millisecond)
				c.typeKeys(typed.then)
				c.click("#shown") // a field left alone is waited for no more
				c.waitFor(`document.querySelector("#shown").textContent === "a|up|0"`)
				c.expect("the field", field+`.value`, typed.want)
			})
		})
	}
}

// A date being filled holds the render back until it is whole: no script
// can read or put back a part of it.
func TestDateTypedAcrossARender(t *testing.T) {
	const field = `document.querySelector("[name=day]")`
	onBothDrivers(t, 500*time.Millisecond, "/filter", func(t *testing.T, c *cdp, _ *filterServer) {
		c.click("#q")
		c.typeKeys("a")
		time.Sleep(400 * time.Millisecond)
		c.evaluate(field + `.focus()`)
		c.typeKeys("1111")
		time.Sleep(3 * time.Second)
		c.expect("while it is filled", `document.querySelector("#shown").textContent`, "|up|0")
		c.typeKeys("2") // the year 2: whole
		c.waitFor(`document.querySelector("#shown").textContent === "a|up|0"`)
		time.Sleep(100 * time.Millisecond)
		c.expect("the date", `[`+field+`.value, document.activeElement === `+field+`].join(" ")`, "0002-11-11 true")
	})
}

// A select bound to a render key renders on its change and keeps the focus.
func TestSelectWritesARenderKey(t *testing.T) {
	onBothDrivers(t, 0, "/filter", func(t *testing.T, c *cdp, _ *filterServer) {
		c.evaluate(`document.querySelector("[name=order]").focus()`)
		c.typeKeys("d")
		c.waitFor(`document.querySelector("#shown").textContent === "|down|0"`)
		time.Sleep(100 * time.Millisecond)
		c.expect("the select", `[document.activeElement.name, document.activeElement.value, location.search].join(" ")`, "order down ?order=down")
	})
}

// Save clicked while the filter's render is on its way: the call is not
// aborted, its answer is shown, and then the filter's page.
func TestCallDuringARender(t *testing.T) {
	onBothDrivers(t, 300*time.Millisecond, "/filter", func(t *testing.T, c *cdp, _ *filterServer) {
		base := saves.Load()
		c.evaluate(`globalThis.failures = 0; document.addEventListener("templstack:error", () => failures++)`)
		c.click("#q")
		c.typeKeys("a")
		time.Sleep(350 * time.Millisecond)
		c.click("#save")
		c.waitFor(`document.querySelector("#saved").textContent !== "0"`)
		c.waitFor(`document.querySelector("#shown").textContent === "a|up|0"`)
		if got := saves.Load() - base; got != 1 {
			t.Errorf("saved %d times", got)
		}
		c.expect("after both", `[document.querySelector("#saved").textContent !== "0", failures].join(" ")`, "true 0")
	})
}

// A file chosen in the page holds the render back: the address alone
// changes and the file stays.
func TestFileHoldsTheRenderBack(t *testing.T) {
	path, err := filepath.Abs(filepath.Join(t.TempDir(), "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	onBothDrivers(t, 0, "/filter", func(t *testing.T, c *cdp, srv *filterServer) {
		c.chooseFile("#file", path)
		c.click("#q")
		c.typeKeys("a")
		c.waitFor(`location.search === "?q=a"`)
		time.Sleep(time.Second)
		c.expect("with a file", `[document.querySelector("#shown").textContent, document.querySelector("#file").files.length, document.activeElement.id].join(" ")`, "|up|0 1 q")
		if n := srv.count(); n != 0 {
			t.Errorf("%d pages asked for", n)
		}
	})
}

// A mount that writes the page's render key each time is stopped after five
// renders, said once.
func TestRenderLoopStops(t *testing.T) {
	onBothDrivers(t, 0, "/filter?loop=", func(t *testing.T, c *cdp, srv *filterServer) {
		c.evaluate(`globalThis.said = []; { const error = console.error; console.error = (...args) => { said.push(String(args[0])); error(...args); }; }`)
		c.waitFor(`location.search === "?loop=&turn=5"`)
		time.Sleep(3 * time.Second)
		if n := srv.count(); n != 5 {
			t.Errorf("%d pages asked for: %q, want 5", n, srv.asked)
		}
		c.expect("the page", `[document.querySelector("#shown").textContent, said.filter((text) => text.includes("rendered no more")).length].join(" ")`, "|up|5 1")
	})
}

// chooseFile chooses the file at path in the file input of selector.
func (c *cdp) chooseFile(selector, path string) {
	c.t.Helper()
	var object struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := json.Unmarshal(c.call("Runtime.evaluate", map[string]any{"expression": `document.querySelector(` + quote(selector) + `)`}), &object); err != nil {
		c.t.Fatal(err)
	}
	c.call("DOM.setFileInputFiles", map[string]any{"objectId": object.Result.ObjectID, "files": []string{path}})
}
