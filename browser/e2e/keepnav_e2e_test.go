//go:build e2e

package e2e_test

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed keepnavE2e.js
var keepnavDriver string

// keepnavKey is the script key of this test's expression table: 0 is a
// handler that goes from page one to page two of the same mode with ui.Go.
const keepnavKey = "e2e0cafe"

const keepnavExpressions = `[[() => () => { $.go(location.pathname.replace(/one$/, "two"), false); }, ""]]`

// keepnavToken is the token of every page; one for all is enough here.
const keepnavToken = "KEEPNAVTOKENKEEPNAVTOKEN26"

// keepnavModes are the four ways the test runs: each driver, with and
// without moveBefore.
var keepnavModes = []string{"api", "apiNoMove", "history", "historyNoMove"}

// keepnavTabModes are the pages of keepfocus_e2e_test.go: each driver,
// without the driver script, which a test over the DevTools protocol
// replaces.
var keepnavTabModes = []string{"apiTab", "historyTab"}

// keepnavPanel is the kept element both pages render, a scroll container
// itself: a field, a scrolling list, a frame with a field and a paused audio
// element; keepnavPage adds a form.
var keepnavPanel = `<aside id="panel" data-templstack-keep="` + keepnavToken + `" style="display:block;height:150px;overflow:auto">` +
	`<textarea id="note"></textarea>` +
	`<ul id="list" style="height:60px;overflow:auto;margin:0">` + keepnavRows + `</ul>` +
	`<iframe id="frame" srcdoc="&lt;input&gt;"></iframe>` +
	`<audio id="tone" src="/e2e/tone.wav" preload="auto"></audio>` +
	`<e2e-probe></e2e-probe>` +
	`</aside>`

var keepnavRows = strings.Repeat(`<li style="height:20px">row</li>`, 20)

// keepnavPage writes page one or two of mode, in development mode so that
// the runtime reports what it could not keep. Page one has the panel
// before its content, page two after it.
func keepnavPage(mode, name string) string {
	head := `<script src="/e2e/recorder.js"></script>`
	if strings.HasPrefix(mode, "history") {
		head += `<script>` + hideNavigationAPI + `</script>`
	}
	if strings.HasSuffix(mode, "NoMove") {
		head += `<script>delete Element.prototype.moveBefore; delete Document.prototype.moveBefore; delete DocumentFragment.prototype.moveBefore;</script>`
	}
	content := `<main id="` + name + `"><a id="toTwo" href="/keep/` + mode + `/two">two</a> <a id="toOne" href="/keep/` + mode + `/one">one</a>` +
		`<button id="go" data-ts-` + keepnavKey + `.0="` + html.EscapeString(keepnavToken+` e click []`) + `">go</button></main>`
	// The panel's form, as f.Attrs() writes one without ui.Action.
	form := `<form id="kept" method="post" action="/keep/` + mode + `/` + name + `?_form=keep.out" data-ts-form="` + html.EscapeString(keepnavToken+` ["keep.out"]`) + `"></form></aside>`
	panel := strings.Replace(keepnavPanel, `</aside>`, form, 1)
	body := panel + content
	if name == "two" {
		body = content + panel
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + name + `</title>` + head +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + keepnavToken + `" data-templstack-build="keepnav1" data-templstack-head="keepnavhead" data-templstack-dev="keepnav1"></script>` +
		driverScript(mode) + `</head><body>` + body + `</body></html>`
}

// driverScript is the driver's script element, none for the pages of
// keepfocus_e2e_test.go.
func driverScript(mode string) string {
	if strings.HasSuffix(mode, "Tab") {
		return ""
	}
	return `<script type="module" src="/e2e/keepnav.js"></script>`
}

// silentWav returns a WAV file of seconds of silence: 8000 samples a second
// of 8 bits, one channel.
func silentWav(seconds int) []byte {
	const rate = 8000
	var b bytes.Buffer
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(36+rate*seconds))
	b.WriteString("WAVEfmt ")
	for _, field := range []any{uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate), uint16(1), uint16(8)} {
		binary.Write(&b, binary.LittleEndian, field)
	}
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, uint32(rate*seconds))
	b.Write(bytes.Repeat([]byte{128}, rate*seconds))
	return b.Bytes()
}

func keepnavServer() http.Handler {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/keep/{}/one","/keep/{}/two"];`))
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/keepnav.js", script(keepnavDriver))
	// A beat of real time for the driver's waits on the audio element.
	mux.HandleFunc("/e2e/beat", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(25 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	})
	wav := silentWav(2)
	mux.HandleFunc("/e2e/tone.wav", func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "tone.wav", time.Time{}, bytes.NewReader(wav))
	})
	mux.HandleFunc("/keep/{mode}/{page}", func(w http.ResponseWriter, r *http.Request) {
		mode, page := r.PathValue("mode"), r.PathValue("page")
		if !slices.Contains(append(keepnavModes, keepnavTabModes...), mode) || (page != "one" && page != "two") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "keepnav1")
		w.Write([]byte(keepnavPage(mode, page)))
	})
	return mux
}

// TestKeepAcrossNavigationInTheBrowser follows a link, goes back and uses
// ui.Go with a panel marked as Keep() writes it on both pages, under each
// driver, with and without moveBefore, and checks what of the panel's state
// survives.
func TestKeepAcrossNavigationInTheBrowser(t *testing.T) {
	gen.RegisterScript(keepnavKey, keepnavExpressions)
	srv := httptest.NewServer(keepnavServer())
	defer srv.Close()
	for _, mode := range keepnavModes {
		t.Run(mode, func(t *testing.T) {
			seen := reactiveDump(t, srv.URL+"/keep/"+mode+"/one")
			move := !strings.HasSuffix(mode, "NoMove")
			frame, list, reports := "framed", 40.0, 0.0
			probe := []any{"connected true", "moved true", "moved true", "moved true"}
			if !move {
				frame, list, reports = "", 0, 1
				probe = []any{"connected true", "connected true", "connected true", "connected true"}
			}
			want := map[string]any{
				"ready":      true,
				"moveBefore": move,
				"api":        strings.HasPrefix(mode, "api"),
				"loaded":     true,
				"steps":      []any{"two", "one", "two"},
				// After each step: the same node, the typed text, the media
				// position, the panel's own scroll offset (written back by
				// the runtime), focus outside the panel, one body, the panel
				// on the side of the content each page puts it.
				"same":         []any{true, true, true},
				"note":         []any{"typed", "typed", "typed"},
				"time":         []any{1.25, 1.25, 1.25},
				"panelScroll":  []any{30.0, 30.0, 30.0},
				"focusInPanel": []any{false, false, false},
				"bodies":       []any{1.0, 1.0, 1.0},
				"panelFirst":   []any{false, true, false},
				// The action of the panel's form is the page's on screen.
				"formAction": []any{"two?_form=keep.out", "one?_form=keep.out", "two?_form=keep.out"},
				// The frame's document and the offset of the list inside the
				// panel are kept only with moveBefore; without it the frame
				// reloads, the list starts at the top, and the runtime says
				// so once.
				"frame":      []any{frame, frame, frame},
				"listScroll": []any{list, list, list},
				// A custom element in the panel: its callbacks run inside
				// the move (connectedMoveCallback with moveBefore, else a
				// disconnect and a connect) and find document.body to be the
				// body it lands in.
				"probe":        probe,
				"frameReports": reports,
				// The form's marker is in the panel, where nothing is bound:
				// development mode says so, once.
				"consoleErrors": []any{"error: templstack: bindings inside an element with data-templstack-keep are not bound; it is kept as it is"},
			}
			for key, value := range want {
				if !reflect.DeepEqual(seen[key], value) {
					t.Errorf("%s: saw %#v, want %#v", key, seen[key], value)
				}
			}
			for key, value := range seen {
				if _, ok := want[key]; !ok {
					t.Errorf("unexpected %s: %#v", key, value)
				}
			}
		})
	}
}
