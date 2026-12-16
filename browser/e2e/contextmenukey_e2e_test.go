//go:build e2e

package e2e_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// contextMenuKey is the script key of this test's expression table: 0 shows
// a string; 1 is an on.ContextMenu handler writing the pointer type, the
// button and the position of its event.
const contextMenuKey = "e2ec7a22"

const contextMenuExpressions = `[` +
	`[(s) => s.get(), ["st"]],` +
	`[(s) => (e) => { s.set(e.pointerType() + " " + String(e.button()) + " " + String(e.clientX()) + "," + String(e.clientY())); }, ["st"]]` +
	`]`

var contextMenuPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Context menu key</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="contextmenu1"></script></head><body>` +
	`<button id="row" style="margin:100px 0 0 100px"` + optionsMarkerOf(contextMenuKey, "1", "e", "contextmenu", `[[1,"t",""]]`) + `>row</button>` +
	`<span id="seen"><!--ts$ ` + pageToken + ` ` + contextMenuKey + `.0 [[1,"t",""]]-->` + `<!--/ts$ ` + pageToken + `--></span></body></html>`

// TestKeyboardContextMenuInTheBrowser: Shift+F10 and the menu key, pressed
// with a button focused, reach one on.ContextMenu handler as a contextmenu
// event of pointer type mouse, button -1 (a right click has 2), at the
// centre of that button (docs/expressions.md, "Events").
func TestKeyboardContextMenuInTheBrowser(t *testing.T) {
	gen.RegisterScript(contextMenuKey, contextMenuExpressions)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/e2e/recorder.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(recorder))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(contextMenuPage))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	for _, key := range []struct {
		name, key, code    string
		keyCode, modifiers int
	}{{"Shift+F10", "F10", "F10", 121, 8}, {"the menu key", "ContextMenu", "ContextMenu", 93, 0}} {
		c, stop := openPage(t, srv.URL)
		c.evaluate(`document.querySelector("#row").focus()`)
		for _, kind := range []string{"rawKeyDown", "keyUp"} {
			c.call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": key.key, "code": key.code, "windowsVirtualKeyCode": key.keyCode, "nativeVirtualKeyCode": key.keyCode, "modifiers": key.modifiers})
		}
		time.Sleep(300 * time.Millisecond)
		got := c.evaluate(`(() => {
  const [type, button, position] = document.querySelector("#seen").textContent.split(" ");
  const [x, y] = position?.split(",").map(Number) ?? [NaN, NaN];
  const box = document.querySelector("#row").getBoundingClientRect();
  const near = Math.abs(x - (box.left + box.width / 2)) <= 1.5 && Math.abs(y - (box.top + box.height / 2)) <= 1.5;
  return [type, button, near].join(" ");
})()`)
		stop()
		const want = `"mouse -1 true"`
		if got != want {
			t.Errorf("%s: pointer type, button, at the centre = %s, want %s", key.name, got, want)
		}
	}
}
