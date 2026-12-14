//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"syscall"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed triggersE2e.js
var triggersDriver string

// triggersKey is the script key of the triggers page's expression table.
const triggersKey = "e2e0c1a0"

const triggersExpressions = `[` +
	`[(n) => () => { n.set($.add(n.get(), 1n)); }, ["si"]],` + // 0: counts
	`[(n) => n.get(), ["si"]],` + // 1: an int as text
	`[(size) => (w, h) => { size.set(String(w) + " " + String(h)); }, ["st"]],` + // 2: keeps the size
	`[(s) => s.get(), ["st"]]` + // 3: a text
	`]`

// hiddenScript runs before the runtime: the page's visibility follows
// e2eHidden, which the driver sets, since a headless page is never hidden.
const hiddenScript = `globalThis.e2eHidden = false;
Object.defineProperty(Document.prototype, "visibilityState", { configurable: true, get() { return globalThis.e2eHidden ? "hidden" : "visible"; } });
`

func triggerMarker(index, field, payload string) string {
	return optionsMarkerOf(triggersKey, index, "t", field, payload)
}

func triggerText(index, payload, text string) string {
	return `<!--ts$ ` + pageToken + ` ` + triggersKey + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$ ` + pageToken + `-->`
}

var triggersPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Triggers</title>` +
	`<script src="/e2e/recorder.js"></script><script src="/e2e/hidden.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="triggers1"></script></head>` +
	`<body style="margin:0">` +
	`<div id="box" style="width:120px;height:30px"` + triggerMarker("2", "size", `[[0,"t",""]]`) + `></div>` +
	`<span id="size">` + triggerText("3", `[[0,"t",""]]`, "") + `</span>` +
	`<span id="seen">` + triggerText("1", `[[1,"i","0"]]`, "0") + `</span>` +
	`<p` + triggerMarker("0", "interval/every:200", `[[2,"i","0"]]`) + `><span id="ticks">` + triggerText("1", `[[2,"i","0"]]`, "0") + `</span></p>` +
	`<div style="height:4000px"></div>` +
	`<div id="sentinel"` + triggerMarker("0", "visible", `[[1,"i","0"]]`) + `>sentinel</div>` +
	`<script type="module" src="/e2e/triggers.js"></script></body></html>`

// TestTriggersInTheBrowser drives the triggers in Chrome: a size and its
// change, an element scrolled into view, an interval paused while hidden.
func TestTriggersInTheBrowser(t *testing.T) {
	gen.RegisterScript(triggersKey, triggersExpressions)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/hidden.js", script(hiddenScript))
	mux.Handle("/e2e/triggers.js", script(triggersDriver))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(triggersPage))
	})
	seen := realTimeResult(t, mux, "/")
	want := map[string]any{
		"ready": true, "sizeFirst": "120 30", "sizeChanged": "200 30",
		"visibleBefore": "0", "visibleAfter": "1",
		"ranWhileShown": true, "ranWhileHidden": 0.0, "ranWhenShown": 1.0,
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

// realTimeResult serves mux, opens path in headless Chrome running in real
// time, so the page renders frames, and returns what its driver posts to
// /e2e/result, as JSON. Chrome is stopped when the result came or after 30
// seconds.
func realTimeResult(t *testing.T, mux *http.ServeMux, path string, flags ...string) map[string]any {
	t.Helper()
	results := make(chan []byte, 1)
	mux.HandleFunc("/e2e/result", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case results <- body:
		default:
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	defer srv.CloseClientConnections()

	profile, err := os.MkdirTemp("../testdata", "tmp")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)
	args := append([]string{"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox", "--window-size=800,600",
		"--user-data-dir=" + profile}, flags...)
	command := exec.Command(chrome(t), append(args, srv.URL+path)...)
	// Its own process group, so stopping it stops its helper processes too.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		command.Wait()
	}()
	select {
	case body := <-results:
		var seen map[string]any
		if err := json.Unmarshal(body, &seen); err != nil {
			t.Fatalf("result %q: %v", body, err)
		}
		t.Logf("the driver saw %s", body)
		return seen
	case <-time.After(30 * time.Second):
		t.Fatal("the driver posted no result within 30 seconds")
		return nil
	}
}
