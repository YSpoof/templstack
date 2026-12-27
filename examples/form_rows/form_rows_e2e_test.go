//go:build e2e

package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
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
