//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"io"
	"net/http"
	"reflect"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed formActionE2e.js
var formActionDriver string

// formActionKey is the script key of this test's hand-written expression
// table.
const formActionKey = "e2e0ac70"

// formActionExpressions is the table; the comment on each line gives its
// index.
const formActionExpressions = `[` +
	`[(f) => f.error("Email"), "F"]` + // 0: the field's error
	`]`

type formActionInput struct{ Email string }

// formActionSave is a layout's dialog: it posts to / from every page and
// stays; "bad" is refused at its field.
var formActionSave = ui.NewForm("e2eFormAction.save", func(cx *ui.Cx, in formActionInput) error {
	if in.Email == "bad" {
		return ui.Invalid("Email", "is bad")
	}
	cx.Stay()
	return nil
}, ui.Action("/"))

// formActionPage is the layout with the form, its field's error and the
// driver, around the page's name.
func formActionPage(name string) templ.Component {
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + name + `</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			attrs := ""
			for _, kv := range ref.FormRef(ctx, formActionSave).Items() {
				attrs += fmt.Sprintf(` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(kv.Value)))
			}
			return `</head><body><h1>` + name + `</h1><form` + attrs + `><input id="email" name="Email"><button id="send">Send</button></form><p id="error">`
		}),
		templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return ref.TextRef(formActionKey+".0", ref.FormError(ctx, formActionSave, "Email"), formActionSave).Render(ctx, w)
		}),
		rawHTML(func(context.Context) string {
			return `</p><script type="module" src="/e2e/formAction.js"></script></body></html>`
		}),
	)
}

// status404 turns the status 200 of a page into 404, as a not-found
// page's, whether the page writes its status or not.
type status404 struct {
	http.ResponseWriter
	written bool
}

func (w *status404) WriteHeader(status int) {
	if w.written {
		return
	}
	w.written = true
	if status == http.StatusOK {
		status = http.StatusNotFound
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *status404) Write(b []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	return w.ResponseWriter.Write(b)
}

// TestFormActionFromAnyPage: a layout's form declared with ui.Action("/"),
// submitted in place from another page and from a not-found page, posts to
// / alone; a refusal shows at the field on screen, a stay keeps the
// visitor where they are.
func TestFormActionFromAnyPage(t *testing.T) {
	gen.RegisterScript(formActionKey, formActionExpressions)
	for _, path := range []string{"/other", "/missing"} {
		t.Run(path, func(t *testing.T) {
			var mu sync.Mutex
			var posts []string
			mux := http.NewServeMux()
			mux.Handle(ui.AssetsPath, ui.Assets())
			mux.HandleFunc("/e2e/recorder.js", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				w.Write([]byte(recorder))
			})
			mux.HandleFunc("/e2e/formAction.js", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				w.Write([]byte(formActionDriver))
			})
			mux.HandleFunc("GET /e2e/posts", func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				json.MarshalWrite(w, append([]string{}, posts...))
			})
			// pageOf serves the page name, recording the address of each POST.
			pageOf := func(name string) http.Handler {
				page := ui.Page(func(*http.Request) templ.Component { return formActionPage(name) })
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodPost {
						mu.Lock()
						posts = append(posts, r.URL.RequestURI())
						mu.Unlock()
					}
					page.ServeHTTP(w, r)
				})
			}
			missing := pageOf("missing")
			mux.Handle("/{$}", pageOf("home"))
			mux.Handle("/other", pageOf("other"))
			mux.Handle("/missing", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				missing.ServeHTTP(&status404{ResponseWriter: w}, r)
			}))
			seen := realTimeResult(t, mux, path)
			want := map[string]any{
				"ready": true, "page": path, "error": "is bad", "cleared": true, "pathAfter": path,
				"posts":  []any{"/?_form=e2eFormAction.save", "/?_form=e2eFormAction.save"},
				"errors": []any{},
			}
			if !reflect.DeepEqual(seen, want) {
				t.Errorf("saw %v\nwant %v", seen, want)
			}
		})
	}
}
