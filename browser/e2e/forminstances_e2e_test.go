//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed formInstancesE2e.js
var formInstancesDriver string

// formInstancesKey is the script key of this test's hand-written expression
// table.
const formInstancesKey = "e2e1a57a"

// formInstancesExpressions is the table; the comment on each line gives
// its index.
const formInstancesExpressions = `[` +
	`[(f) => f.error("Title"), "F"],` + // 0: a row's error
	`[(f) => String(f.pending()), "F"]` + // 1: whether a row is busy
	`]`

type formInstancesInput struct{ Title string }

var (
	// formInstancesGate holds each answer until the driver posts
	// /e2e/release, which opens it and sets a new one; formInstancesHeld
	// tells whether an answer gave up after 10 seconds (testscale) instead.
	formInstancesGate atomic.Pointer[chan struct{}]
	formInstancesHeld atomic.Bool
	// formInstancesKeys are the keys of the submissions, in order.
	formInstancesKeys struct {
		sync.Mutex
		seen []string
	}
	formInstancesSave = ui.NewForm("e2eFormInstances.save", func(cx *ui.Cx, in formInstancesInput) error {
		formInstancesKeys.Lock()
		formInstancesKeys.seen = append(formInstancesKeys.seen, cx.FormKey())
		formInstancesKeys.Unlock()
		select {
		case <-*formInstancesGate.Load():
		case <-time.After(testscale.Limit(10 * time.Second)):
			formInstancesHeld.Store(true)
		}
		if in.Title == "" {
			return ui.Invalid("Title", "is required")
		}
		cx.Stay(ui.KeepValues)
		return nil
	})
)

// formInstancesPage has three rows, each with the instance of the form for
// its key, its title, its error and whether it is busy.
func formInstancesPage() templ.Component {
	rows := []templ.Component{rawHTML(func(context.Context) string {
		return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Form instances</title><script src="/e2e/recorder.js"></script>`
	}), ui.Scripts(), rawHTML(func(context.Context) string { return `</head><body>` })}
	for _, key := range []string{"1", "2", "3"} {
		f := formInstancesSave.At(key)
		rows = append(rows,
			rawHTML(func(ctx context.Context) string {
				attrs := ""
				for _, kv := range ref.FormRef(ctx, f).Items() {
					attrs += fmt.Sprintf(` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(kv.Value)))
				}
				v := ref.FormValues(ctx, f, formInstancesInput{Title: "row " + key})
				return `<form` + attrs + `><input id="title` + key + `" name="Title" value="` + html.EscapeString(v.Title) + `"><button id="send` + key + `">Save</button><span id="err` + key + `">`
			}),
			templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				return ref.TextRef(formInstancesKey+".0", ref.FormError(ctx, f, "Title"), f).Render(ctx, w)
			}),
			rawHTML(func(context.Context) string { return `</span><span id="busy` + key + `">` }),
			ref.TextRef(formInstancesKey+".1", "false", f),
			rawHTML(func(context.Context) string { return `</span></form>` }),
		)
	}
	rows = append(rows, rawHTML(func(context.Context) string {
		return `<script type="module" src="/e2e/formInstances.js"></script></body></html>`
	}))
	return inOrder(rows...)
}

// TestFormInstancesInTheBrowser: three rows each hold their own instance of
// one form. Row 2 submitted with an empty title is the only one busy, and
// the only one that shows the error; rows 1 and 3 submitted at once are
// both sent and busy together. Without JavaScript, a plain POST of row 2
// gets the page with the error and the typed value on row 2 only.
func TestFormInstancesInTheBrowser(t *testing.T) {
	gen.RegisterScript(formInstancesKey, formInstancesExpressions)
	formInstancesHeld.Store(false)
	formInstancesKeys.seen = nil
	gate := make(chan struct{})
	formInstancesGate.Store(&gate)
	page := ui.Page(func(r *http.Request) templ.Component { return formInstancesPage() })
	mux := http.NewServeMux()
	// The gate opens once the server has seen the number of submissions
	// the driver says it sent (after), so none waits on the next gate.
	mux.HandleFunc("POST /e2e/release", func(w http.ResponseWriter, r *http.Request) {
		after, _ := strconv.Atoi(r.URL.Query().Get("after"))
		for deadline := time.Now().Add(testscale.Limit(5 * time.Second)); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			formInstancesKeys.Lock()
			arrived := len(formInstancesKeys.seen)
			formInstancesKeys.Unlock()
			if arrived >= after {
				break
			}
		}
		next := make(chan struct{})
		close(*formInstancesGate.Swap(&next))
	})
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/formInstances.js", jsScript(formInstancesDriver))
	mux.Handle("/", page)
	seen := realTimeResult(t, mux, "/")
	idle := []any{"false", "false", "false"}
	want := map[string]any{
		"ready":          true,
		"busyWhileRow2":  []any{"false", "true", "false"},
		"afterRow2":      map[string]any{"busy": idle, "errors": []any{"", "is required", ""}},
		"busyWhileBoth":  []any{"true", "false", "true"},
		"afterRows1And3": map[string]any{"busy": idle, "errors": []any{"", "is required", ""}},
		"errors":         []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
	if formInstancesHeld.Load() {
		t.Errorf("an answer waited %v for the driver", testscale.Limit(10*time.Second))
	}
	formInstancesKeys.Lock()
	keys := slices.Clone(formInstancesKeys.seen)
	formInstancesKeys.Unlock()
	if len(keys) != 3 || keys[0] != "2" || !slices.Contains(keys, "1") || !slices.Contains(keys, "3") {
		t.Errorf("submissions of the keys %q, want 2, then 1 and 3", keys)
	}

	// Without JavaScript: a plain POST of row 2, its title empty.
	open := make(chan struct{})
	close(open)
	formInstancesGate.Store(&open)
	r := httptest.NewRequest(http.MethodPost, "/?_form=e2eFormInstances.save&_key=2", strings.NewReader("Title="))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	rw := httptest.NewRecorder()
	page.ServeHTTP(rw, r)
	body := rw.Body.String()
	for _, want := range []string{
		`<input id="title1" name="Title" value="row 1">`, `<input id="title2" name="Title" value="">`, `<input id="title3" name="Title" value="row 3">`,
		`action="/?_form=e2eFormInstances.save&amp;_key=1"`, `action="/?_form=e2eFormInstances.save&amp;_key=3"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the page without JavaScript holds no %s", want)
		}
	}
	if rw.Code != http.StatusUnprocessableEntity {
		t.Errorf("without JavaScript: %d", rw.Code)
	}
	for _, key := range []string{"1", "2", "3"} {
		_, rest, _ := strings.Cut(body, `<span id="err`+key+`">`)
		shown, _, _ := strings.Cut(rest, `</span>`)
		if strings.Contains(shown, "is required") != (key == "2") {
			t.Errorf("without JavaScript, row %s shows %q", key, shown)
		}
	}
}
