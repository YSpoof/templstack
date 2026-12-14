//go:build e2e

package e2e_test

import (
	_ "embed"
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed streamsE2e.js
var streamsDriver string

// streamsKey is the script key of the stream pages' expression table.
const streamsKey = "e2e5743a"

const streamsExpressions = `[` +
	`[(rows, s) => async () => { (await s.each((r) => { rows.set(((rows.get() + "|") + r)); })); }, ["st", "p"]],` + // 0: reads the stream
	`[(rows) => rows.get(), ["st"]]` + // 1: the rows as text
	`]`

// streamsBuild is the build the stream pages announce, so that the link
// between them is followed in place.
const streamsBuild = "streams1"

var (
	// streamAborted is set when the feed's context ends before its five
	// seconds: the browser went away.
	streamAborted atomic.Bool
	// streamSendFailed is set when send failed after that.
	streamSendFailed atomic.Bool
)

// The feed sends three rows and then waits for its context, as a slow
// source would. Headless Chrome holds its timers while a fetch is under
// way, so the driver waits on the page's mutations, not on timers; if the
// stream were not aborted, it would end after five seconds and the test
// fail instead of hanging.
var _ = ui.NewStream0("e2eStreams.feed", func(cx *ui.Cx, send func(string) error) error {
	for i := 1; i <= 3; i++ {
		if err := send("r" + strconv.Itoa(i)); err != nil {
			return err
		}
	}
	select {
	case <-cx.Context().Done():
		streamAborted.Store(true)
	case <-time.After(5 * time.Second):
	}
	if err := send("late"); err != nil {
		streamSendFailed.Store(true)
		return err
	}
	return nil
})

func streamsMarker(index, kind, name, payload string) string {
	return ` data-ts-` + streamsKey + `.` + index + `="` + html.EscapeString(pageToken+" "+kind+" "+name+" "+payload) + `"`
}

func streamsPage(title, body string) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + title + `</title>` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="` + streamsBuild +
		`" data-templstack-head="streamshead1"></script></head><body>` + body + `</body></html>`
}

var (
	streamsPageA = streamsPage("Stream A",
		`<button id="start"`+streamsMarker("0", "e", "click", `[[0,"t",""],"e2eStreams.feed"]`)+`>start</button>`+
			`<span id="rows"><!--ts$ `+pageToken+` `+streamsKey+`.1 [[0,"t",""]]--><!--/ts$ `+pageToken+`--></span>`+
			`<a id="toB" href="/s/b">B</a><script type="module" src="/e2e/streams.js"></script>`)
	streamsPageB = streamsPage("Stream B", `<p id="b">B</p>`)
)

func streamsServer() http.Handler {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, anyBuild(ui.Assets()))
	mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/s/a","/s/b"];`))
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/streams.js", script(streamsDriver))
	// The driver asks whether the server saw the stream end; the answer
	// waits up to three seconds for it, here, not in the browser.
	mux.HandleFunc("/e2e/streamAborted", func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < 300 && !streamSendFailed.Load(); i++ {
			time.Sleep(10 * time.Millisecond)
		}
		w.Write([]byte(strconv.FormatBool(streamAborted.Load() && streamSendFailed.Load())))
	})
	mux.HandleFunc("/s/", func(w http.ResponseWriter, r *http.Request) {
		pages := map[string]string{"/s/a": streamsPageA, "/s/b": streamsPageB}
		page, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", streamsBuild)
		w.Write([]byte(page))
	})
	return mux
}

// Scenarios "Rows appended" and "Navigation away" in a browser: a stream
// fills a list, and following a link in place aborts it, which the server's
// send sees.
func TestStreamsInTheBrowser(t *testing.T) {
	gen.RegisterScript(streamsKey, streamsExpressions)
	srv := httptest.NewServer(streamsServer())
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/s/a")
	want := map[string]any{
		"ready": true, "rows": "|r1|r2|r3", "inPlace": true, "aborted": "true",
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
