//go:build e2e

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestFormRowsInTheBrowser drives the order in headless Chrome, with input
// Chrome trusts, with JavaScript and without. With it the rows change in
// place: typed text and the total stay, a removed row's amount goes with
// it, two quick removals remove the two rows clicked, a row's error shows
// next to it and takes focus, a removal clears the errors, typing changes
// the totals without a shard request or a disabled button, Enter in a
// row's field then saves at once, and Tab never reaches the off-screen
// default button. Without it the buttons post the form: a row added keeps
// the typed text, letters typed into a number input do not block "Remove",
// a row's error comes with the page, and Enter saves.
func TestFormRowsInTheBrowser(t *testing.T) {
	forget(t)
	srv := newRowsServer(t)
	posts, shards, hold := &srv.posts, &srv.shards, &srv.hold

	t.Run("javascript", func(t *testing.T) {
		forget(t)
		c := openPage(t, srv.URL+"/", true)
		c.typeInto(`#Customer`, "Ann")
		c.typeInto(`[name="Items.0.Description"]`, "Pump")
		c.typeInto(`[name="Items.0.Quantity"]`, "2")
		c.typeInto(`[name="Items.0.Price"]`, "1.5")
		c.click(`.add`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 2`)
		// The rows rendered again keep what was typed, and the total.
		if got := c.evaluate(`[document.querySelector('[name="Items.0.Quantity"]').value, document.querySelector('[name="Items.0.Price"]').value, document.querySelector(".total").textContent].join("|")`); got != `"2|1.5|3.00"` || shards.Load() != 1 {
			t.Errorf("after a row added: quantity, price, total = %s, %d shard requests", got, shards.Load())
		}
		// Typed into the last row, removed, added again: the new row takes
		// the removed key, and its amount went with the removal.
		c.typeInto(`[name="Items.1.Quantity"]`, "3")
		c.typeInto(`[name="Items.1.Price"]`, "2")
		c.waitFor(`document.querySelector(".total").textContent === "9.00"`)
		c.click(`.remove[value="2"]`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 1 && document.querySelector(".total").textContent === "3.00"`)
		c.click(`.add`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 2`)
		if got := c.evaluate(`[document.querySelector('[name="Items.1.Key"]').value, document.querySelectorAll(".line")[1].textContent, document.querySelector(".total").textContent].join("|")`); got != `"2|0.00|3.00"` {
			t.Errorf("a row added again under a removed key: key, line, total = %s", got)
		}
		c.typeInto(`[name="Items.1.Description"]`, "Hose")
		c.click(`.add`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 3`)
		c.typeInto(`[name="Items.2.Description"]`, "Valve")
		if got := c.evaluate(descriptions); got != `"Pump|Hose|Valve"` {
			t.Errorf("after two rows added: %s", got)
		}
		c.typeInto(`[name="Items.1.Quantity"]`, "3")
		c.typeInto(`[name="Items.1.Price"]`, "2")
		c.waitFor(`document.querySelector(".total").textContent === "9.00"`)
		// Two quick removals, before the shard's answer: the rows of keys 1
		// and 2 go, the third stays with its text, named again from 0.
		c.evaluate(`document.querySelector('.remove[value="1"]').click(); document.querySelector('.remove[value="2"]').click()`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 1`)
		c.waitFor(`document.querySelector('[name="Items.0.Key"]')?.value === "3"`)
		if got := c.evaluate(descriptions + ` + "|" + document.querySelector(".total").textContent`); got != `"Valve|0.00"` {
			t.Errorf("after two quick removals: descriptions, total = %s", got)
		}
		if n := posts.Load(); n != 0 {
			t.Errorf("the buttons posted the form %d times in place", n)
		}
		// While the rows' shard is pending every submit button is
		// disabled, the default one too, so Enter posts nothing: the page
		// still shows rows the next answer changes.
		gate := make(chan struct{})
		hold.Store(&gate)
		c.click(`.add`)
		c.waitFor(`[...document.querySelectorAll('button[type="submit"]')].every((b) => b.disabled)`)
		c.focus(`[name="Items.0.Description"]`)
		c.press("Enter", "\r", 13)
		time.Sleep(300 * time.Millisecond)
		if n := posts.Load(); n != 0 {
			t.Errorf("Enter while the rows were pending posted the form %d times", n)
		}
		hold.Store(nil)
		close(gate)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 2 && ![...document.querySelectorAll('button[type="submit"]')].some((b) => b.disabled)`)
		c.evaluate(`document.querySelector('.remove[value="4"]').click()`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 1 && !document.querySelector(".save").disabled`)
		// A row's errors: Quantity's in the field components' error
		// element, Price's read by name; focus moves to the first.
		c.typeInto(`[name="Items.0.Price"]`, "-1")
		c.focus(`[name="Items.0.Description"]`)
		c.click(`.save`)
		c.waitFor(`document.querySelector("#item-3-quantity-error").textContent === "must be positive"`)
		if got := c.evaluate(`[document.activeElement.name, document.querySelector('[name="Items.0.Quantity"]').getAttribute("aria-invalid"), document.querySelector("#item-3-quantity-error").hidden, document.querySelector('[name="Items.0.Price"] ~ .error').textContent].join("|")`); got != `"Items.0.Quantity|true|false|must not be negative"` {
			t.Errorf("after the row's errors: focus, aria-invalid, hidden, price error = %s", got)
		}
		// A removal clears the errors: their keys name the old indexes.
		c.click(`.add`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 2`)
		c.evaluate(`document.querySelector('.remove[value="4"]').click()`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 1`)
		c.waitFor(`document.querySelector("#item-3-quantity-error").textContent === ""`)
		// Typing, key by key, changes the totals and nothing else: no shard
		// request, no button disabled, so Enter in a row's field saves at
		// once through the default button.
		before, sent := shards.Load(), posts.Load()
		c.typeInto(`[name="Items.0.Quantity"]`, "2")
		c.typeInto(`[name="Items.0.Price"]`, "1")
		for _, key := range ".5" {
			c.call("Input.insertText", map[string]any{"text": string(key)})
		}
		c.waitFor(`document.querySelector(".total").textContent === "3.00" && document.querySelector(".line").textContent === "3.00"`)
		// The rows' shard has no ui.Debounce, so a request typing caused
		// would go out at once: half a second covers its way to the server.
		c.evaluate(`(() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 500); return promise; })()`)
		if got := c.evaluate(`[...document.querySelectorAll('button[type="submit"]')].filter((b) => b.disabled).length`); got != "0" || shards.Load() != before {
			t.Errorf("after typing: %s buttons disabled, %d shard requests", got, shards.Load()-before)
		}
		c.focus(`[name="Items.0.Description"]`)
		c.press("Enter", "\r", 13)
		c.waitFor(`document.querySelector(".saved").textContent.includes("Saved for Ann: 1 rows, total 3.00.")`)
		if n := posts.Load() - sent; n != 1 {
			t.Errorf("Enter after typing: %d posts", n)
		}
		// The stay's event set the rows signal: one empty row again.
		c.waitFor(`document.querySelectorAll("tbody tr").length === 1 && document.querySelector('[name="Items.0.Description"]').value === ""`)
		// A price typed in exponent form counts in the live total, and the
		// saved total is the same: the form decoding reads 1e1 as 10.
		c.typeInto(`#Customer`, "Ann")
		c.typeInto(`[name="Items.0.Description"]`, "Pump")
		c.typeInto(`[name="Items.0.Quantity"]`, "2")
		c.typeInto(`[name="Items.0.Price"]`, "1e1")
		c.waitFor(`document.querySelector(".total").textContent === "20.00" && document.querySelector(".line").textContent === "20.00"`)
		c.focus(`[name="Items.0.Description"]`)
		c.press("Enter", "\r", 13)
		c.waitFor(`document.querySelector(".saved").textContent.includes("Saved for Ann: 1 rows, total 20.00.")`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 1 && document.querySelector('[name="Items.0.Description"]').value === ""`)
		// Tab never reaches the off-screen button: Shift+Tab from the first
		// field leaves the form, and Tab through the page skips it.
		c.focus(`#Customer`)
		c.press("Tab", "", 9, 8)
		reached := []string{c.evaluate(`document.activeElement.className`)}
		c.evaluate(`document.activeElement.blur()`)
		for range 12 {
			c.press("Tab", "", 9)
			reached = append(reached, c.evaluate(`document.activeElement.className`))
		}
		if strings.Contains(strings.Join(reached, " "), "visually-hidden") {
			t.Errorf("Tab reached the default button: %v", reached)
		}
		if got := c.evaluate(`(globalThis.e2eErrors ?? []).length`); got != "0" {
			t.Errorf("page errors: %s", got)
		}
	})

	t.Run("noJavaScript", func(t *testing.T) {
		forget(t)
		posts.Store(0)
		c := openPage(t, srv.URL+"/", false)
		c.typeInto(`#Customer`, "Ann")
		c.typeInto(`[name="Items.0.Description"]`, "Pump")
		c.click(`.add`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 2`)
		if got := c.evaluate(`[` + descriptions + `, document.documentElement.dataset.templstack ?? "no runtime"].join(" ")`); got != `"Pump| no runtime"` || posts.Load() != 1 {
			t.Errorf("after a row added: descriptions, runtime = %s, %d posts", got, posts.Load())
		}
		// Letters typed into a number input: the browser sends it empty, so
		// "Remove" works.
		c.typeInto(`[name="Items.0.Quantity"]`, "abc")
		c.click(`.remove[value="2"]`)
		c.waitFor(`document.querySelectorAll("tbody tr").length === 1`)
		if got := c.evaluate(`[` + descriptions + `, document.querySelectorAll('.error:not([hidden]):not(:empty)').length].join("|")`); got != `"Pump|0"` {
			t.Errorf("after Remove with letters in a number: descriptions, errors = %s", got)
		}
		// A row's error comes with the page.
		c.click(`.save`)
		c.waitFor(`document.querySelector("#item-1-quantity-error")?.textContent === "must be positive"`)
		// Enter in a row's field saves.
		c.typeInto(`[name="Items.0.Quantity"]`, "3")
		c.typeInto(`[name="Items.0.Price"]`, "2")
		c.focus(`[name="Items.0.Description"]`)
		c.press("Enter", "\r", 13)
		c.waitFor(`document.querySelector(".saved")?.textContent.includes("Saved for Ann: 1 rows, total 6.00.")`)
	})
}

// TestFormRowsBoundInputs drives the inputs bound by key (BindAt) in headless
// Chrome: typing a price in the second of three rows changes its line and the
// total with no shard request; "Remove" of the middle row leaves the inputs
// of the others on their own rows; a row added then typed in counts; Enter in
// a bound input saves at once, with the total the page showed; a write to the
// signal (the stay's event) shows in the inputs before the shard answers; and
// with 50 rows the time from an input event to the total is logged.
func TestFormRowsBoundInputs(t *testing.T) {
	forget(t)
	srv := newRowsServer(t)
	c := openPage(t, srv.URL+"/", true)
	c.typeInto(`#Customer`, "Ann")
	for i, name := range []string{"Pump", "Hose", "Valve"} {
		if i > 0 {
			c.click(`.add`)
			c.waitFor(`document.querySelectorAll("tbody tr").length === ` + strconv.Itoa(i+1))
		}
		row := `[name="Items.` + strconv.Itoa(i) + `.`
		c.typeInto(row+`Description"]`, name)
		c.typeInto(row+`Quantity"]`, "1")
		c.typeInto(row+`Price"]`, "1")
	}
	const total = `document.querySelector(".total").textContent`
	const lines = `[...document.querySelectorAll(".line")].map((e) => e.textContent).join("|")`
	c.waitFor(total + ` === "3.00"`)
	// Typing in the second row's price: its line and the total, no request.
	before := srv.shards.Load()
	c.typeInto(`[name="Items.1.Price"]`, "2.5")
	c.waitFor(total + ` === "4.50"`)
	c.sleep(500 * time.Millisecond) // a request typing caused would be at the server by now
	if got := c.evaluate(lines); got != `"1.00|2.50|1.00"` || srv.shards.Load() != before {
		t.Errorf("after typing a price: lines %s, %d shard requests", got, srv.shards.Load()-before)
	}
	// "Remove" of the middle row: the inputs of the others stay on their rows.
	// The request carries the shard's state with the typed price.
	c.click(`.remove[value="2"]`)
	c.waitFor(`document.querySelectorAll("tbody tr").length === 2`)
	if body := srv.shardBody(); !strings.Contains(body, `{"Key":"2","Quantity":"1","Price":"2.5"}`) {
		t.Errorf("the request after typing does not carry the typed price: %s", body)
	}
	c.typeInto(`[name="Items.1.Quantity"]`, "4")
	c.waitFor(total + ` === "5.00"`)
	if got := c.evaluate(`[` + lines + `, document.querySelector('[name="Items.0.Quantity"]').value, document.querySelector('[name="Items.0.Price"]').value, document.querySelector('[name="Items.1.Price"]').value].join(" ")`); got != `"1.00|4.00 1 1 1"` {
		t.Errorf("after the middle row was removed and the last typed in: lines, first quantity, first price, last price = %s", got)
	}
	// A row added, then typed in, counts.
	c.click(`.add`)
	c.waitFor(`document.querySelectorAll("tbody tr").length === 3`)
	c.typeInto(`[name="Items.2.Description"]`, "Gasket")
	c.typeInto(`[name="Items.2.Quantity"]`, "2")
	c.typeInto(`[name="Items.2.Price"]`, "0.25")
	c.waitFor(total + ` === "5.50"`)
	// Enter in a bound input saves at once, and the saved total is the shown one.
	sent := srv.posts.Load()
	c.focus(`[name="Items.2.Price"]`)
	c.press("Enter", "\r", 13)
	c.waitFor(`document.querySelector(".saved").textContent.includes("Saved for Ann: 3 rows, total 5.50.")`)
	if n := srv.posts.Load() - sent; n != 1 {
		t.Errorf("Enter in a bound input: %d posts", n)
	}
	// The stay's event wrote the amounts: the inputs show it before the
	// answer of the rows' shard, which is held meanwhile.
	c.waitFor(`document.querySelectorAll("tbody tr").length === 1 && document.querySelector('[name="Items.0.Description"]').value === ""`)
	c.typeInto(`#Customer`, "Ann")
	c.typeInto(`[name="Items.0.Quantity"]`, "6")
	c.typeInto(`[name="Items.0.Price"]`, "1")
	c.typeInto(`[name="Items.0.Description"]`, "Pump")
	gate := make(chan struct{})
	srv.hold.Store(&gate)
	c.focus(`[name="Items.0.Description"]`)
	c.press("Enter", "\r", 13)
	c.waitFor(`document.querySelector(".saved").textContent.includes("Saved for Ann: 1 rows, total 6.00.")`)
	c.waitFor(`document.querySelector('[name="Items.0.Quantity"]').value === "" && document.querySelector('[name="Items.0.Price"]').value === "" && ` + total + ` === "0.00"`)
	srv.hold.Store(nil)
	close(gate)
	c.waitFor(`document.querySelectorAll("tbody tr").length === 1 && !document.querySelector(".save").disabled`)
	if got := c.evaluate(`(globalThis.e2eErrors ?? []).length`); got != "0" {
		t.Errorf("page errors: %s", got)
	}

	// 50 rows, from a form posted as a browser without scripts would, shown
	// again: the time from an input event to the total's update.
	c.evaluate(`(() => {
		const form = document.createElement("form");
		form.method = "post";
		form.action = "/?_form=formrows.order";
		const add = (name, value) => { const input = document.createElement("input"); input.name = name; input.value = value; form.append(input); };
		add("Customer", "Ann");
		for (let i = 0; i < 49; i++) {
			add("Items." + i + ".Key", i + 1); add("Items." + i + ".Description", "Part"); add("Items." + i + ".Quantity", "1"); add("Items." + i + ".Price", "1");
		}
		add("Add", "true");
		document.body.append(form);
		form.submit();
	})()`)
	c.waitFor(`document.querySelectorAll("tbody tr").length === 50 && document.documentElement.dataset.templstack === "ready"`, 20*time.Second)
	c.waitFor(`document.querySelector(".total")?.textContent === "49.00"`)
	c.typeInto(`[name="Items.48.Quantity"]`, "1") // the runtime has bound every input
	elapsed := c.evaluate(`(async () => {
		const el = document.querySelector('[name="Items.48.Price"]');
		const total = document.querySelector(".total");
		const { promise, resolve } = Promise.withResolvers();
		new MutationObserver(resolve).observe(total, { childList: true, characterData: true, subtree: true });
		const start = performance.now();
		el.value = "2";
		el.dispatchEvent(new Event("input", { bubbles: true }));
		await promise;
		return performance.now() - start;
	})()`)
	c.waitFor(total + ` === "50.00"`)
	t.Logf("50 rows: %s ms from an input event to the total's update", elapsed)
}

// rowsServer is the example's handler, with the number of form posts and of
// requests to the rows' shard counted, and a gate (hold) that keeps the
// answers of the rows' shard until it is closed: the shard stays pending.
type rowsServer struct {
	*httptest.Server
	posts, shards atomic.Int64
	hold          atomic.Pointer[chan struct{}]
	mu            sync.Mutex
	lastBody      string // the body of the last request to the rows' shard
}

// shardBody returns the body of the last request to the rows' shard.
func (s *rowsServer) shardBody() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastBody
}

// newRowsServer starts the server; it stops, and releases the gate, when the
// test ends.
func newRowsServer(t *testing.T) *rowsServer {
	t.Helper()
	srv := &rowsServer{}
	srv.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Query().Has("_form") {
			srv.posts.Add(1)
		}
		if r.URL.Path == "/_templstack/shard/formrows.rows" {
			srv.shards.Add(1)
			body, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(body))
			srv.mu.Lock()
			srv.lastBody = string(body)
			srv.mu.Unlock()
			if gate := srv.hold.Load(); gate != nil {
				<-*gate
			}
		}
		Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(func() {
		if gate := srv.hold.Swap(nil); gate != nil {
			close(*gate)
		}
		srv.CloseClientConnections()
		srv.Close()
	})
	return srv
}

// descriptions is an expression of the rows' descriptions, joined by |.
const descriptions = `[...document.querySelectorAll('[name$=".Description"]')].map((e) => e.value).join("|")`

// cdp is a small client of the Chrome DevTools Protocol over
// --remote-debugging-pipe, as browser/e2e/keepfocus_e2e_test.go: JSON messages,
// each ended by a NUL byte, written to Chrome's descriptor 3 and read from
// its descriptor 4.
type cdp struct {
	t       *testing.T
	in      *os.File
	out     *bufio.Reader
	next    int
	session string
}

// call sends method with params in the attached session and returns its
// result; events and other answers are skipped.
func (c *cdp) call(method string, params map[string]any) jsontext.Value {
	c.t.Helper()
	result, err := c.try(method, params)
	if err != nil {
		c.t.Fatalf("%s: %v", method, err)
	}
	return result
}

// try is call, with the protocol's error returned: an evaluation while a
// document loads may find no context.
func (c *cdp) try(method string, params map[string]any) (jsontext.Value, error) {
	c.next++
	message := map[string]any{"id": c.next, "method": method, "params": params}
	if c.session != "" {
		message["sessionId"] = c.session
	}
	data, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}
	if _, err := c.in.Write(append(data, 0)); err != nil {
		return nil, err
	}
	for {
		line, err := c.out.ReadBytes(0)
		if err != nil {
			return nil, err
		}
		var answer struct {
			ID     int            `json:"id"`
			Result jsontext.Value `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(bytes.TrimSuffix(line, []byte{0}), &answer); err != nil {
			return nil, err
		}
		if answer.ID != c.next {
			continue
		}
		if answer.Error != nil {
			return nil, errors.New(answer.Error.Message)
		}
		return answer.Result, nil
	}
}

// evaluate runs expression in the page, awaiting a promise, and returns its
// value as JSON text.
func (c *cdp) evaluate(expression string) string {
	c.t.Helper()
	var result struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	raw := c.call("Runtime.evaluate", map[string]any{"expression": expression, "awaitPromise": true, "returnByValue": true})
	if err := json.Unmarshal(raw, &result); err != nil || result.ExceptionDetails != nil {
		c.t.Fatalf("evaluate %s: %v %v", expression, err, result.ExceptionDetails)
	}
	text, _ := json.Marshal(result.Result.Value)
	return string(text)
}

// waitFor waits up to limit for condition, an expression, to be true,
// through the load of another document, polling by elapsed time.
func (c *cdp) waitFor(condition string, limit ...time.Duration) {
	c.t.Helper()
	wait := 10 * time.Second
	if len(limit) > 0 {
		wait = limit[0]
	}
	check := `(() => { try { return Boolean(` + condition + `); } catch { return false; } })()`
	for start := time.Now(); ; {
		result, err := c.try("Runtime.evaluate", map[string]any{"expression": check, "returnByValue": true})
		if err == nil && strings.Contains(string(result), `"value":true`) {
			return
		}
		if time.Since(start) > wait {
			c.t.Fatalf("waited %s for %s (%v)", wait, condition, err)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// waitReady waits for the runtime as the drivers' e2eReady of package
// browser does (browser/e2e/navigate_e2e_test.go), which this package cannot
// reach: up to 20 seconds by elapsed time, for <html
// data-templstack="ready">, which the runtime sets after its dynamic
// imports load; on timeout it reports the scripts the page loaded, each
// with its status when that is not 200: 0 for a network error (a module
// whose body broke off has no entry at all).
func (c *cdp) waitReady() {
	c.t.Helper()
	for start := time.Now(); c.evaluate(`document.documentElement?.dataset.templstack === "ready"`) != "true"; {
		if time.Since(start) > 20*time.Second {
			scripts := c.evaluate(`performance.getEntriesByType("resource").filter((e) => new URL(e.name).pathname.endsWith(".js")).map((e) => new URL(e.name).pathname + (e.responseStatus === 200 ? "" : "(" + e.responseStatus + ")")).join(" ")`)
			c.t.Fatalf("the runtime was not ready after 20 seconds; scripts loaded: %s", scripts)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// sleep waits d in the page's time, so nothing else of the test runs.
func (c *cdp) sleep(d time.Duration) {
	c.t.Helper()
	c.evaluate(`(() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ` + strconv.Itoa(int(d.Milliseconds())) + `); return promise; })()`)
}

// focus focuses the element of selector.
func (c *cdp) focus(selector string) {
	c.t.Helper()
	c.evaluate(`document.querySelector(` + quote(selector) + `).focus()`)
}

// typeInto replaces the text of the field of selector with text, typed.
func (c *cdp) typeInto(selector, text string) {
	c.t.Helper()
	c.evaluate(`(() => { const el = document.querySelector(` + quote(selector) + `); el.focus(); el.value = ""; })()`)
	c.call("Input.insertText", map[string]any{"text": text})
}

// click clicks the center of the element of selector, as a mouse does.
func (c *cdp) click(selector string) {
	c.t.Helper()
	var box struct{ X, Y float64 }
	if err := json.Unmarshal([]byte(c.evaluate(`(() => { const r = document.querySelector(`+quote(selector)+`).getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`)), &box); err != nil {
		c.t.Fatal(err)
	}
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": box.X, "y": box.Y, "button": "left", "clickCount": 1})
	}
}

// press presses and releases key, with modifiers (8 for Shift).
func (c *cdp) press(key, text string, code int, modifiers ...int) {
	c.t.Helper()
	mods := 0
	for _, m := range modifiers {
		mods |= m
	}
	for _, kind := range []string{"keyDown", "keyUp"} {
		event := map[string]any{"type": kind, "key": key, "code": key, "windowsVirtualKeyCode": code, "nativeVirtualKeyCode": code, "modifiers": mods}
		if kind == "keyDown" && text != "" {
			event["text"] = text
		}
		c.call("Input.dispatchKeyEvent", event)
	}
}

func quote(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// openPage loads url in headless Chrome, muted, attached over the DevTools
// Protocol, with JavaScript on or off, and waits for the page: the
// runtime's start with JavaScript, the load without. Chrome stops at the
// test's end.
func openPage(t *testing.T, url string, javascript bool) *cdp {
	t.Helper()
	browser := ""
	for _, name := range []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); name != "" && err == nil {
			browser = path
			break
		}
	}
	if browser == "" {
		t.Fatal("this test needs Google Chrome or Chromium; set CHROME to its path")
	}
	if err := os.MkdirAll(".templstack", 0o755); err != nil {
		t.Fatal(err)
	}
	profile, err := os.MkdirTemp(".templstack", "chrome")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(profile) })
	toChrome, in, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out, fromChrome, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	t.Cleanup(cancel)
	command := exec.CommandContext(ctx, browser,
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=1000,1400", "--user-data-dir="+profile,
		"--remote-debugging-pipe", "about:blank")
	command.ExtraFiles = []*os.File{toChrome, fromChrome} // descriptors 3 and 4
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	toChrome.Close()
	fromChrome.Close()
	t.Cleanup(sync.OnceFunc(func() {
		in.Close() // Chrome exits when its pipe closes
		command.Wait()
	}))
	c := &cdp{t: t, in: in, out: bufio.NewReader(out)}
	var targets struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(c.call("Target.getTargets", map[string]any{}), &targets); err != nil {
		t.Fatal(err)
	}
	for _, target := range targets.TargetInfos {
		if target.Type == "page" {
			var attached struct {
				SessionID string `json:"sessionId"`
			}
			json.Unmarshal(c.call("Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}), &attached)
			c.session = attached.SessionID
			break
		}
	}
	if c.session == "" {
		t.Fatal("no page to attach to")
	}
	c.call("Page.enable", map[string]any{})
	// The page's errors, in every document the page loads.
	c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `globalThis.e2eErrors = []; addEventListener("error", (e) => e2eErrors.push(String(e.message)));`})
	if !javascript {
		c.call("Emulation.setScriptExecutionDisabled", map[string]any{"value": true})
	}
	c.call("Page.navigate", map[string]any{"url": url})
	if javascript {
		c.waitReady()
	} else {
		c.waitFor(`document.readyState === "complete" && document.querySelector("tr") !== null`, 20*time.Second)
	}
	return c
}
