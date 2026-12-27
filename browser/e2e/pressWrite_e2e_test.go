//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// A press that takes the focus from a field bound with Lazy or Debounce: the
// field's change comes with the button down, and what it writes has a block
// move or remove the control pressed (browser/model.js, browser/press.js).

//go:embed pressWriteE2e.js
var pressWriteExpressions string

const (
	pressWriteKey   = "e2e5a7f8"
	pressWriteToken = "PRESSWRITETOKENPRESSWRITE2"
	// pressWriteText and pressWritePick are the entries of the page's signals.
	pressWriteText = `[0,"t",""]`
	pressWritePick = `[1,"t",""]`
	pressWriteDone = `[2,"b",false]`
	pressWriteKept = `[3,"t",""]`
)

// pressWriteRecorder notes in e2eWrite.log the events of the field and of
// #press (events), the clicks, the handlers' texts and the writes. It keeps
// #keeper's press from taking the focus, puts a click on [data-refuse] back,
// and has a leave guard, in place or of the document, note what it asks.
const pressWriteRecorder = `
globalThis.e2eWrite = {
  log: [], at: [], events: [], last: { text: "", pick: "" },
  note: (what) => { e2eWrite.log.push(what); e2eWrite.at.push(performance.now()); },
  wrote: (name, value) => { if (e2eWrite.last[name] !== value) { e2eWrite.last[name] = value; e2eWrite.note(name + "=" + value); } },
};
const about = (e) => ["field", "press"].includes(e.target.id) && e2eWrite.events.push(e.type);
for (const type of ["pointerdown", "mousedown", "change", "blur", "focusout", "pointerup", "touchend", "mouseup", "click"]) document.addEventListener(type, about, true);
document.addEventListener("click", (e) => e.target.id === "press" && e2eWrite.note("click"), true);
document.addEventListener("click", (e) => e.target.matches("[data-refuse]") && e.preventDefault());
document.addEventListener("mousedown", (e) => e2eWrite.keepsFocus && e.preventDefault(), true);
const asked = (how) => sessionStorage.setItem("asked", (sessionStorage.getItem("asked") ?? "") + how);
globalThis.confirm = () => { asked("confirm"); return false; };
const { addEventListener: add } = window;
window.addEventListener = (type, run, ...rest) => add.call(window, type, type === "beforeunload" ? () => run({ preventDefault: () => asked("unload") }) : run, ...rest);
`

// pressWritePage is a page of kind: the field with options, what is pressed,
// in a block or not, and the texts of the signals.
func pressWritePage(kind, options string) string {
	marker := func(ref int, target, payload string) string {
		return fmt.Sprintf(` data-ts-%s.%d="%s"`, pressWriteKey, ref, html.EscapeString(pressWriteToken+" "+target+" "+payload))
	}
	model := func(payload string) string {
		return ` data-ts-model="` + html.EscapeString(pressWriteToken+" "+payload) + `"`
	}
	on := func(ref int, name string) string {
		return marker(ref, "e click", `[`+pressWriteText+`,"`+name+`"]`)
	}
	button := `<button id="press" type="button"` + on(0, "first") + `>press</button>`
	above := `<div style="height:0px"></div>`
	outside := `<p` + marker(1, "e click/outside", `[`+pressWriteText+`,"outside"]`) + `></p>`
	block := func(content string) string {
		return fmt.Sprintf(`<!--ts%% %s %s.2 [%s,%s,"%s",%s]-->%s<!--/ts%% %[1]s-->`, pressWriteToken, pressWriteKey, pressWriteText, pressWritePick, kind, pressWriteDone, content)
	}
	field := ` id="field"` + strings.Replace(model(`[`+pressWriteText+`]`), `]"`, `] `+options+`"`, 1)
	var content string
	switch kind {
	case "moved":
		content = block(above + button)
	case "gone":
		content = block(button)
	case "outsideGone":
		content = block(button) + outside
	case "twoMoved":
		content = block(above + strings.Replace(button, `>press`, on(1, "second")+`>press`, 1))
	case "twoGone":
		content = block(strings.Replace(button, `>press`, on(1, "second")+`>press`, 1))
	case "twoStill":
		content = block(strings.Replace(button, `>press`, on(1, "second")+`>press`, 1) + `<p>false</p>`)
	case "inner":
		content = block(above + `<div` + on(1, "second") + `>` + button + `</div>`)
	case "innerStill":
		content = block(`<div` + on(1, "second") + `>` + button + `</div><p>false</p>`)
	case "radio", "outsideRadio":
		content = block(above + `<input id="press" type="radio" name="pick" value="x"` + model(`[`+pressWritePick+`,"x"]`) + `>`)
		if kind == "outsideRadio" {
			content += outside
		}
	case "wayBox":
		content = block(`<input id="press" type="checkbox"`+marker(6, "b checked", `[`+pressWriteDone+`]`)+marker(7, "e change", `[`+pressWriteDone+`]`)+`><p>false</p>`) + outside
	case "plainBox":
		content = `<form id="sender" method="post" action="/posted">` + block(`<input id="press" type="checkbox" name="sent" value="on"`+marker(6, "b checked", `[`+pressWriteDone+`]`)+`><p>false</p>`) + `</form>` + outside
	case "plainRadios":
		radio := func(value, more string) string {
			return `<input type="radio" name="sent" value="` + value + `"` + more + marker(8, "b checked", `[`+pressWritePick+`,"`+value+`"]`) + `>`
		}
		content = `<form id="sender" method="post" action="/posted">` + block(radio("y", " checked")+radio("x", ` id="press"`)+`<p>false</p>`) + `</form>` + outside
	case "refusedBox":
		content = block(`<input id="press" type="checkbox"`+marker(6, "b checked", `[`+pressWriteDone+`]`)+marker(15, "e change", `[`+pressWritePick+`]`)+`><p>false</p>`) + outside
	case "wayRadios", "boundRadios", "refusedRadios":
		var radios strings.Builder
		for _, v := range []struct{ value, more string }{{"y", " checked"}, {"x", ` id="press"`}} {
			radios.WriteString(`<input type="radio" name="pick" value="` + v.value + `"` + v.more)
			if kind == "boundRadios" {
				radios.WriteString(model(`[` + pressWritePick + `,"` + v.value + `"]`))
			} else {
				captures := `[` + pressWritePick + `,"` + v.value + `"]`
				change := marker(9, "e change", captures)
				if kind == "refusedRadios" {
					change = marker(15, "e change", `[`+pressWritePick+`]`)
				}
				radios.WriteString(marker(8, "b checked", captures) + change)
			}
			radios.WriteString(`>`)
		}
		content = block(radios.String()+`<p>false</p>`) + outside
	case "cancelled", "outsideCancelled":
		content = block(`<input id="press" type="checkbox"` + model(`[`+pressWriteDone+`]`) + marker(10, "e click/prevent", `[]`) + `><p>false</p>`)
		if kind == "outsideCancelled" {
			content += outside
		}
	case "submits":
		content = `<form id="sender" method="post" action="/posted"><input type="hidden" name="sent" value=""` + marker(5, "b value", `[`+pressWriteText+`]`) + `></form><button id="press" type="button"` + marker(11, "e click", `[]`) + `>send</button>`
	case "effect":
		content = fmt.Sprintf(`<!--ts! %s %s.12 %[2]s.13 [[%s],[%s]]-->`, pressWriteToken, pressWriteKey, pressWriteText, pressWriteKept) + strings.Replace(button, html.EscapeString(pressWriteText+`,"first"`), html.EscapeString(pressWriteKept+`,"kept"`), 1)
	case "reset":
		content = `<button id="press" type="reset">reset</button>`
	case "rows", "rowsDebounced", "rowsChange", "rowsFocusout":
		var rows strings.Builder
		for _, key := range []string{"a", "b", "c"} {
			rows.WriteString(`<li data-templstack-key="` + key + `"><input` + map[string]string{"c": field}[key] + `></li>`)
		}
		content = block(`<ul><!--ts%r ` + pressWriteToken + ` -->` + rows.String() + `<!--/ts%r ` + pressWriteToken + `--></ul>`)
		if hears := map[string]string{"rowsChange": "change", "rowsFocusout": "focusout"}[kind]; hears != "" {
			content = `<div` + marker(0, "e "+hears, `[`+pressWriteText+`,"heard"]`) + `>` + content + `</div>`
		}
	case "amount", "amountRefused":
		content = `<input id="press" type="radio" name="amount" value="10"` + model(`[`+pressWriteText+`,"10"]`) + `>`
		if kind == "amountRefused" {
			content = strings.Replace(content, `<input`, `<input data-refuse`, 1)
		}
	case "range", "delayedRange":
		content = `<input id="press" type="range" min="0" max="100" value="0" style="width:300px"` + model(`[`+pressWriteText+`]`) + `>`
		if kind == "delayedRange" {
			content = strings.Replace(content, `]"`, `] `+options+`"`, 1)
		}
	case "secondText":
		content = `<input id="press"` + strings.Replace(model(`[`+pressWriteText+`]`), `]"`, `] `+options+`"`, 1) + `>`
	case "form":
		content = `<form method="post" action="/posted"><input type="hidden" name="sent" value=""` + marker(5, "b value", `[`+pressWriteText+`]`) + `><button id="press">send</button></form>`
	case "linkState":
		content = `<a id="press" href="/write/link/other">go</a>`
	case "link", "outside":
		content = `<p` + marker(4, "g leave", `[`+pressWriteText+`,"Leave?"]`) + `></p><a id="press" href="/` + map[string]string{"link": "write/link/other", "outside": "outside"}[kind] + `">go</a>`
	}
	text := func(name, entry string) string {
		return fmt.Sprintf(`<p id="%s"><!--ts$ %s %s.3 [%s,"%[1]s"]--><!--/ts$ %[2]s--></p>`, name, pressWriteToken, pressWriteKey, entry)
	}
	first := `<p><input` + field + `></p>`
	if strings.HasPrefix(kind, "rows") {
		first = "" // the block's last row holds the field
	}
	page := first + content + text("text", pressWriteText) + text("pick", pressWritePick)
	page += fmt.Sprintf(`<p id="done"><!--ts$ %s %s.14 [%s]-->false<!--/ts$ %[1]s--></p>`, pressWriteToken, pressWriteKey, pressWriteDone)
	swap := func(old, new string) {
		page = strings.NewReplacer(old, new, html.EscapeString(old), html.EscapeString(new)).Replace(page)
	}
	switch kind {
	case "linkState":
		swap(pressWriteText, `[0,"t","",["q","q",""]]`)
	case "wayRadios", "boundRadios", "plainRadios", "refusedRadios":
		swap(pressWritePick, `[1,"t","y"]`)
	case "reset":
		page = `<form>` + page + `</form>`
	}
	return page
}

// pressWritePosted holds what the server was sent by the page's form.
type pressWritePosted struct {
	sync.Mutex
	sent []string
}

// openPressWrite opens the page of kind; head is markup before the runtime's.
func openPressWrite(t *testing.T, kind, options, head string) (c *cdp, posted *pressWritePosted) {
	t.Helper()
	gen.RegisterScript(pressWriteKey, pressWriteExpressions[strings.Index(pressWriteExpressions, "\n[")+1:])
	posted = &pressWritePosted{}
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, anyBuild(ui.Assets()))
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/write/{}","/write/{}/other"];`))
	page := func(content string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("X-Templstack-Page", "presswrite1")
			fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Press</title><script>`+recorder+pressWriteRecorder+`</script>`+head+
				`<script type="module" src="`+ui.AssetsPath+`runtime.js" data-templstack-token="`+pressWriteToken+`" data-templstack-build="presswrite1" data-templstack-head="presswritehead"></script></head><body>`+content+`</body></html>`)
		}
	}
	mux.HandleFunc("GET /write/{kind}", page(pressWritePage(kind, options)))
	mux.HandleFunc("GET /write/{kind}/other", page(`<h1>other</h1>`))
	plain := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!DOCTYPE html><title>outside</title><h1>outside</h1>`)
	}
	mux.HandleFunc("GET /outside", plain)
	mux.HandleFunc("POST /posted", func(w http.ResponseWriter, r *http.Request) {
		posted.Lock()
		posted.sent = append(posted.sent, r.FormValue("sent"))
		posted.Unlock()
		plain(w, r)
	})
	srv := loggedServer(t, mux)
	t.Cleanup(srv.Close)
	c, stop := openPage(t, srv.URL+"/write/"+kind)
	t.Cleanup(stop)
	return c, posted
}

// writeSeen is what the page noted.
type writeSeen struct {
	Log    []string  `json:"log"`
	At     []float64 `json:"at"`
	Events []string  `json:"events"`
}

func (c *cdp) writeSeen() writeSeen {
	c.t.Helper()
	var seen writeSeen
	if err := json.Unmarshal([]byte(c.evaluate(`({ log: e2eWrite.log, at: e2eWrite.at, events: e2eWrite.events })`)), &seen); err != nil {
		c.t.Fatal(err)
	}
	return seen
}

// typeInField types text into the field, as the visitor does.
func (c *cdp) typeInField(text string) {
	c.t.Helper()
	c.evaluate(`document.querySelector("#field").focus()`)
	c.call("Input.insertText", map[string]any{"text": text})
	c.evaluate(`e2eWrite.events.length = 0`)
}

// checkWrite fails when the page noted anything but want, 200 ms from now.
func (c *cdp) checkWrite(want ...string) writeSeen {
	c.t.Helper()
	time.Sleep(200 * time.Millisecond)
	seen := c.writeSeen()
	c.t.Logf("saw %v; events %v", seen.Log, seen.Events)
	if !slices.Equal(seen.Log, want) {
		c.t.Errorf("saw %v, want %v", seen.Log, want)
	}
	if errors := c.evaluate(`[...e2eErrors, ...e2eUncaught]`); errors != "[]" {
		c.t.Errorf("console: %s", errors)
	}
	return seen
}

// slowDebounce is a delay no case waits for.
const slowDebounce = "debounce:20000"

// TestPressKeepsItsClickOverADelayedWriteInTheBrowser: a text typed, then a
// press of a control the text's block moves or removes. The click runs each
// of its handlers once, after the write and the render that follows it, also
// where that takes the button away. Where the block leaves the button in its
// place, its two handlers run too.
func TestPressKeepsItsClickOverADelayedWriteInTheBrowser(t *testing.T) {
	for _, row := range []struct {
		kind, options string
		want          []string
	}{
		{"moved", "lazy", []string{"click", "text=typed", "first:typed"}},
		{"moved", slowDebounce, []string{"click", "text=typed", "first:typed"}},
		{"gone", "lazy", []string{"click", "text=typed", "first:typed"}},
		{"gone", slowDebounce, []string{"click", "text=typed", "first:typed"}},
		{"twoMoved", "lazy", []string{"click", "text=typed", "first:typed", "second:typed"}},
		{"twoGone", "lazy", []string{"click", "text=typed", "first:typed", "second:typed"}},
		{"twoStill", "lazy", []string{"click", "text=typed", "first:typed", "second:typed"}},
		{"inner", "lazy", []string{"click", "text=typed", "first:typed", "second:typed"}},
		{"innerStill", "lazy", []string{"click", "text=typed", "first:typed", "second:typed"}},
		{"outsideGone", "lazy", []string{"click", "text=typed", "outside:typed", "first:typed"}},
		{"radio", "lazy", []string{"click", "pick=x", "text=typed"}},
		{"outsideRadio", "lazy", []string{"click", "text=typed", "outside:typed", "pick=x"}},
	} {
		t.Run(row.kind+" "+row.options, func(t *testing.T) {
			c, _ := openPressWrite(t, row.kind, row.options, "")
			c.typeInField("typed")
			at := c.pressPoint()
			c.mouse("mousePressed", at)
			time.Sleep(100 * time.Millisecond)
			c.mouse("mouseReleased", at)
			seen := c.checkWrite(row.want...)
			if !strings.HasSuffix(strings.ToLower(row.kind), "gone") && !strings.HasSuffix(strings.ToLower(row.kind), "radio") {
				if want := []string{"pointerdown", "mousedown", "change", "blur", "focusout", "pointerup", "mouseup", "click"}; !slices.Equal(seen.Events, want) {
					t.Errorf("the events came as %v, want %v", seen.Events, want)
				}
			}
			if strings.HasSuffix(strings.ToLower(row.kind), "radio") && c.evaluate(`document.querySelector("#press").checked`) != "true" {
				t.Error("the radio button does not show the choice")
			}
		})
	}
}

// TestTapKeepsItsClickOverADelayedWriteInTheBrowser: a finger's tap takes the
// focus, so the change comes, once the finger is up, before the click.
func TestTapKeepsItsClickOverADelayedWriteInTheBrowser(t *testing.T) {
	for _, kind := range []string{"moved", "gone"} {
		t.Run(kind, func(t *testing.T) {
			c, _ := openPressWrite(t, kind, "lazy", "")
			c.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true})
			c.typeInField("typed")
			at := c.pressPoint()
			c.call("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []any{map[string]any{"x": at.X, "y": at.Y}}})
			c.call("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []any{}})
			c.checkWrite("click", "text=typed", "first:typed")
		})
	}
}

// TestDelayedWriteWithoutAClickInTheBrowser: the write waits for the press,
// not for a click, and for a press held long a second at most; a click may be
// lost then. A key that ends the typing waits for nothing.
func TestDelayedWriteWithoutAClickInTheBrowser(t *testing.T) {
	t.Run("released outside", func(t *testing.T) {
		c, _ := openPressWrite(t, "moved", "lazy", "")
		c.typeInField("typed")
		at := c.pressPoint()
		c.mouse("mousePressed", at)
		c.checkWrite()
		at = pressPoint{at.X + 300, at.Y + 200}
		c.mouse("mouseMoved", at)
		c.mouse("mouseReleased", at)
		c.checkWrite("text=typed")
	})
	t.Run("held past the limit", func(t *testing.T) {
		c, _ := openPressWrite(t, "gone", "lazy", "")
		c.typeInField("typed")
		c.evaluate(`document.addEventListener("change", () => e2eWrite.note("change"), true)`)
		at := c.pressPoint()
		c.mouse("mousePressed", at)
		time.Sleep(1300 * time.Millisecond)
		if seen := c.checkWrite("change", "text=typed"); len(seen.At) == 2 && (seen.At[1]-seen.At[0] < 990 || seen.At[1]-seen.At[0] > 1300) {
			t.Errorf("written after %.0f ms, want 1000", seen.At[1]-seen.At[0])
		}
		c.mouse("mouseReleased", at)
	})
	t.Run("the delay over while held", func(t *testing.T) {
		c, _ := openPressWrite(t, "moved", "debounce:400", "")
		c.evaluate(`e2eWrite.keepsFocus = true`)
		c.typeInField("typed")
		at := c.pressPoint()
		c.mouse("mousePressed", at)
		time.Sleep(600 * time.Millisecond)
		c.mouse("mouseReleased", at)
		c.checkWrite("click", "text=typed", "first:typed")
	})
	for key, code := range map[string]int{"Enter": 13, "Tab": 9} {
		t.Run(key, func(t *testing.T) {
			c, _ := openPressWrite(t, "moved", "lazy", "")
			c.typeInField("typed")
			press := map[string]any{"type": "keyDown", "key": key, "code": key, "windowsVirtualKeyCode": code}
			if key == "Enter" {
				press["text"] = "\r"
			}
			c.call("Input.dispatchKeyEvent", press)
			c.checkWrite("text=typed")
		})
	}
}

// TestDelayedWriteBeforeAnotherOfItsSignalInTheBrowser: the pressed control
// writes the signal the text waits for. What it writes comes last, and a
// click that is put back leaves the typed text.
func TestDelayedWriteBeforeAnotherOfItsSignalInTheBrowser(t *testing.T) {
	for _, row := range []struct{ kind, want string }{
		{"amount", `["10","10",true]`},
		{"amountRefused", `["typed","typed",false]`},
		{"range", `["50","50",false]`},
	} {
		t.Run(row.kind, func(t *testing.T) {
			c, _ := openPressWrite(t, row.kind, "lazy", "")
			c.typeInField("typed")
			at := c.pressPoint()
			c.mouse("mousePressed", at)
			time.Sleep(100 * time.Millisecond)
			c.mouse("mouseReleased", at)
			time.Sleep(300 * time.Millisecond)
			t.Logf("saw %+v", c.writeSeen())
			if got := c.evaluate(`[document.querySelector("#text").textContent, document.querySelector("#field").value, document.querySelector("#press").checked]`); got != row.want {
				t.Errorf("the signal, the field and the pressed control: %s, want %s", got, row.want)
			}
		})
	}
}

// TestDelayedWriteBeforeThePageIsLeftInTheBrowser: a press of a link or of a
// form's button. A leave guard over the typed text is asked, and the form
// sends what the text gives its hidden field.
func TestDelayedWriteBeforeThePageIsLeftInTheBrowser(t *testing.T) {
	press := func(c *cdp) {
		c.typeInField("typed")
		at := c.pressPoint()
		c.mouse("mousePressed", at)
		time.Sleep(100 * time.Millisecond)
		c.mouse("mouseReleased", at)
	}
	for _, mode := range []string{"api", "history"} {
		t.Run("a link in place, "+mode, func(t *testing.T) {
			head := map[string]string{"history": `<script>` + hideNavigationAPI + `</script>`}[mode]
			c, _ := openPressWrite(t, "link", "lazy", head)
			time.Sleep(500 * time.Millisecond) // the page list
			press(c)
			// Written on the window, before the document hears the click.
			c.checkWrite("text=typed", "click")
			if got := c.evaluate(`[sessionStorage.getItem("asked"), location.pathname]`); got != `["confirm","/write/link"]` {
				t.Errorf("asked and shown: %s, want the guard asked and the page kept", got)
			}
		})
		// The entry left keeps the address the text gives it.
		t.Run("a link from URL state, "+mode, func(t *testing.T) {
			head := map[string]string{"history": `<script>` + hideNavigationAPI + `</script>`}[mode]
			c, _ := openPressWrite(t, "linkState", "lazy", head)
			time.Sleep(500 * time.Millisecond)
			press(c)
			c.until("the other page", `location.pathname === "/write/link/other" && document.querySelector("h1") !== null`)
			c.evaluate(`history.back()`)
			c.until("the page left", `location.pathname === "/write/linkState" && document.querySelector("#field") !== null`)
			if got := c.evaluate(`location.search`); got != `"?q=typed"` {
				t.Errorf("the entry left has %s, want the typed text", got)
			}
		})
	}
	t.Run("a link to another document", func(t *testing.T) {
		c, _ := openPressWrite(t, "outside", "lazy", "")
		time.Sleep(500 * time.Millisecond)
		press(c)
		c.until("the other document", `document.title === "outside"`)
		if got := c.evaluate(`sessionStorage.getItem("asked")`); got != `"unload"` {
			t.Errorf("asked: %s, want the guard asked as the document is left", got)
		}
	})
	t.Run("a form", func(t *testing.T) {
		c, posted := openPressWrite(t, "form", "lazy", "")
		press(c)
		c.until("the form's answer", `document.title === "outside"`)
		posted.Lock()
		defer posted.Unlock()
		if !slices.Equal(posted.sent, []string{"typed"}) {
			t.Errorf("sent %q, want the typed text", posted.sent)
		}
	})
}
