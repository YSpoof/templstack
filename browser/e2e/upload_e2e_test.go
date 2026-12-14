//go:build e2e

package e2e_test

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"html"
	"io"
	"mime/multipart"
	"net/http"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed uploadE2e.js
var uploadDriver string

// uploadKey is the script key of this test's hand-written expression table.
const uploadKey = "e2e0b10a"

// uploadExpressions is the table; the comment on each line gives its index.
const uploadExpressions = `[` +
	`[(f) => String(f.progress()), "F"],` + // 0: the upload's share sent
	`[(f) => String(f.pending()), "F"],` + // 1
	`[(f) => f.failed(), "F"],` + // 2
	`[(f) => f.error("Files"), "F"],` + // 3
	`[(f) => () => { f.cancel(); }, "F"],` + // 4: the cancel button
	`[(f) => String(f.sent()) + "/" + String(f.total()), "F"],` + // 5
	`[(p) => async () => { (await p.call()); }, "p"]` + // 6: changes the server's build
	`]`

type uploadE2eInput struct {
	Title string
	Files []*multipart.FileHeader
}

// uploadFile is what the function read of a file.
type uploadFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Sha  string `json:"sha"`
}

// uploadSeen is what the upload form's function received, under uploadMu.
var (
	uploadMu   sync.Mutex
	uploadSeen struct {
		Runs  int          `json:"runs"`
		Files []uploadFile `json:"files"`
		// Posts lists each submission that reached the server: its runtime
		// header and its length, for the log of a failure.
		Posts []string `json:"posts"`
	}
)

var (
	e2eUpload = ui.NewForm("e2eUpload.upload", func(cx *ui.Cx, in uploadE2eInput) error {
		var files []uploadFile
		for _, f := range in.Files {
			r, err := f.Open()
			if err != nil {
				return err
			}
			sum := sha256.New()
			_, err = io.Copy(sum, r)
			_ = r.Close()
			if err != nil {
				return err
			}
			files = append(files, uploadFile{Name: f.Filename, Size: f.Size, Sha: hex.EncodeToString(sum.Sum(nil))})
		}
		uploadMu.Lock()
		uploadSeen.Runs++
		uploadSeen.Files = files
		uploadMu.Unlock()
		if in.Title == "invalid" {
			return ui.Invalid("Files", "not this one")
		}
		// The page stays: a page outside a route tree has no patterns for
		// a navigation in place to follow a redirect with.
		cx.Stay()
		return nil
	}, ui.UploadLimit(32<<20))
	uploadBumps = 0
	// uploadBump registers a new expression table, which changes the
	// server's build, as a deploy would.
	uploadBump = ui.NewProc0("e2eUpload.bump", func(cx *ui.Cx) bool {
		uploadBumps++
		gen.RegisterScript(fmt.Sprintf("e2e0b2%02x", uploadBumps), `[]`)
		return true
	})
)

// uploadPage has the form: a title, a file input with multiple, the
// upload's state as texts, the cancel button, and the driver.
func uploadPage() templ.Component {
	text := func(id, index, initial string) templ.Component {
		return inOrder(rawHTML(func(context.Context) string { return `<p id="` + id + `">` }), ref.TextRef(uploadKey+"."+index, initial, e2eUpload), rawHTML(func(context.Context) string { return `</p>` }))
	}
	return inOrder(
		rawHTML(func(ctx context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Upload</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			attrs := ""
			for _, kv := range ref.FormRef(ctx, e2eUpload).Items() {
				attrs += fmt.Sprintf(` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(kv.Value)))
			}
			marker := func(index, event, payload string) string {
				return ` data-ts-` + uploadKey + `.` + index + `="` + html.EscapeString(render.From(ctx).Marker("e "+event+" "+payload)) + `"`
			}
			return `</head><body><form` + attrs + `><input id="title" name="Title"><input id="files" name="Files" type="file" multiple>` +
				`<button id="submit">Upload</button><button id="cancel" type="button"` + marker("4", "click", `[["e2eUpload.upload",{}]]`) + `>Cancel</button></form>` +
				`<button id="bump"` + marker("6", "click", `["e2eUpload.bump"]`) + `>bump</button>`
		}),
		text("progress", "0", "0"),
		text("pending", "1", "false"),
		text("failed", "2", ""),
		text("error", "3", ""),
		text("bytes", "5", "0/0"),
		rawHTML(func(context.Context) string {
			return `<script type="module" src="/e2e/upload.js"></script></body></html>`
		}),
	)
}

// slowBody waits 10 ms after each 64 KiB of a submission's body, as a slow
// link would: the upload's progress has many steps and a cancel lands in
// the middle.
type slowBody struct {
	io.ReadCloser
	read int
}

func (b *slowBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if before := b.read; (before+n)/(64<<10) != before/(64<<10) {
		time.Sleep(10 * time.Millisecond)
	}
	b.read += n
	return n, err
}

// uploadServer serves the page at every path, its submissions through a
// slow body, what the function received, and the driver.
func uploadServer() *http.ServeMux {
	gen.RegisterScript(uploadKey, uploadExpressions)
	uploadMu.Lock()
	uploadSeen.Runs, uploadSeen.Files, uploadSeen.Posts = 0, nil, nil
	uploadMu.Unlock()
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/upload.js", script(uploadDriver))
	mux.HandleFunc("/e2e/received", func(w http.ResponseWriter, r *http.Request) {
		uploadMu.Lock()
		defer uploadMu.Unlock()
		body, _ := json.Marshal(&uploadSeen)
		w.Write(body)
	})
	page := ui.Page(func(r *http.Request) templ.Component { return uploadPage() })
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			uploadMu.Lock()
			uploadSeen.Posts = append(uploadSeen.Posts, fmt.Sprintf("%s %s %d", r.URL, r.Header.Get("X-Templstack-Request"), r.ContentLength))
			uploadMu.Unlock()
			r.Body = &slowBody{ReadCloser: r.Body}
		}
		page.ServeHTTP(w, r)
	}))
	return mux
}

// TestUploadInPlace drives a multipart form in headless Chrome: a file
// over the limit is not sent; a file a script put into the input arrives
// as made, and a 422 keeps it; a cancel mid-body stops the upload without
// running the function; then an upload's progress rises in several steps
// to 1 and the page stays, the bytes 0 again.
func TestUploadInPlace(t *testing.T) {
	seen := realTimeResult(t, uploadServer(), "/")
	want := map[string]any{
		"overLimit": map[string]any{"failed": "too large", "pending": "false", "runs": 0.0},
		"invalid": map[string]any{
			"error": "not this one", "kept": true, "focused": true, "failed": "",
			"received": []any{map[string]any{"name": "photo.jpg", "size": 300000.0, "same": true}},
		},
		"cancel": map[string]any{
			"midBody": true, "pending": "false", "failed": "", "progress": "0", "bytes": "0/0", "error": "not this one", "runs": 1.0,
		},
		"progress": map[string]any{
			"steps": true, "rising": true, "last": "1", "totalAboveSize": true,
			"received": []any{map[string]any{"name": "big.bin", "size": 12582912.0, "same": true}},
			"runs":     2.0, "after": "0", "failed": "",
		},
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}

// TestUploadStalePageReloads: a 16 MiB upload from a page of another build
// is answered 412 before its body is read, and the page reloads; the
// function never runs.
func TestUploadStalePageReloads(t *testing.T) {
	seen := realTimeResult(t, uploadServer(), "/stale")
	want := map[string]any{"loads": 2.0, "newBuild": true, "runs": 0.0, "errors": []any{}}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
