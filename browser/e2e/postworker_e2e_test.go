//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"html"
	"net/http"
	"reflect"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed postWorkerE2e.js
var postWorkerDriver string

// postWorkerKey is the script key of the page's expression table: 0 posts
// a message to the service worker, as ui.PostToWorker translates.
const postWorkerKey = "e2e9057"

// postWorkerSource is the application's own worker: it answers each message
// with a broadcast of pong: and the message.
const postWorkerSource = `self.addEventListener("message", (event) => new BroadcastChannel("e2e").postMessage("pong:" + event.data));
`

// postWorkerPage posts "mount" from an on.Mount trigger, at the first load,
// before the worker controls the page, and "click" from a button's handler.
func postWorkerPage() templ.Component {
	return inOrder(
		rawHTML(func(ctx context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Post</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			rc := render.From(ctx)
			mount := html.EscapeString(rc.Marker(`t mount ["mount"]`))
			click := html.EscapeString(rc.Marker(`e click ["click"]`))
			return `</head><body><p data-ts-` + postWorkerKey + `.0="` + mount + `">mounted</p>` +
				`<button id="post" data-ts-` + postWorkerKey + `.0="` + click + `">post</button>` +
				`<script type="module" src="/e2e/postWorker.js"></script></body></html>`
		}),
	)
}

// TestPostToWorkerInTheBrowser: ui.PostToWorker reaches the application's
// own worker from on.Mount at the first load, which waits until the worker
// is active, and from a click.
func TestPostToWorkerInTheBrowser(t *testing.T) {
	gen.RegisterScript(postWorkerKey, `[[(message) => () => { $.postToWorker(message); }, "t"]]`)
	app := http.NewServeMux()
	app.Handle(ui.AssetsPath, ui.Assets())
	app.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return postWorkerPage() }))
	app.Handle("/e2e/recorder.js", e2eScript(recorder))
	app.Handle("/e2e/postWorker.js", e2eScript(postWorkerDriver))
	mux := http.NewServeMux()
	mux.Handle("/", ui.ServiceWorker(app, ui.Worker{Source: postWorkerSource}))
	seen := realTimeResult(t, mux, "/")
	if want := map[string]any{"heard": []any{"pong:mount", "pong:click"}, "errors": []any{}}; !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
