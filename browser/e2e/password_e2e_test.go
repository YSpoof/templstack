//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"fmt"
	"html"
	"io"
	"net/http"
	"reflect"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

//go:embed passwordE2e.js
var passwordDriver string

type passwordInput struct{ Email, Password string }

// passwordForm refuses every submission, and names no field in
// ui.Sensitive.
var passwordForm = ui.NewForm("e2ePassword.signIn", func(cx *ui.Cx, in passwordInput) error {
	return ui.Invalid("Password", "is wrong")
})

// attrs writes the attributes a, as templ writes a spread.
func attrs(a templ.Attributer) string {
	s := ""
	for _, kv := range a.Items() {
		if b, ok := kv.Value.(bool); ok {
			if b {
				s += " " + kv.Key
			}
			continue
		}
		s += fmt.Sprintf(` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(kv.Value)))
	}
	return s
}

// passwordPage writes passwordForm as the generator writes <input
// type="password" { f.Field("Password")... }>: FormField with the kind
// "password".
func passwordPage() templ.Component {
	return inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Password</title><script src="/e2e/recorder.js"></script>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			return `</head><body><form id="form"` + attrs(ref.FormRef(ctx, passwordForm)) + `>` +
				`<input id="email" type="email"` + attrs(ref.FormField(ctx, passwordForm, "Email", "value", nil)) + `>` +
				`<input id="password" type="password"` + attrs(ref.FormField(ctx, passwordForm, "Password", "password", nil)) + `>` +
				`<span id="error">` + html.EscapeString(ref.FormError(ctx, passwordForm, "Password")) + `</span>` +
				`<button id="send">Sign in</button></form><script type="module" src="/e2e/password.js"></script></body></html>`
		}),
	)
}

// TestPasswordNeverGivenBack: while the browser renders views
// (ui.ServerNavigation(false)), the password of a refused submission is
// given back nowhere: after a 422 in place the runtime empties the
// password input though no ui.Sensitive names it, and the 422 page of a
// document submission holds it in no control and no table (member o); no
// history state or stored snapshot holds it either.
func TestPasswordNeverGivenBack(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	inPlace := make(chan []byte, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /e2e/inPlace", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		inPlace <- body
	})
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/password.js", jsScript(passwordDriver))
	mux.Handle("/", ui.Page(func(r *http.Request) templ.Component { return passwordPage() }))
	seen := realTimeResult(t, mux, "/")
	if want := map[string]any{"ready": true, "email": "a@b", "leaks": []any{}, "errors": []any{}}; !reflect.DeepEqual(seen, want) {
		t.Errorf("the 422 page: saw %v\nwant %v", seen, want)
	}
	select {
	case body := <-inPlace:
		if want := `{"ready":true,"shown":true,"leaks":[],"errors":[]}`; string(body) != want {
			t.Errorf("after the 422 in place: %s\nwant %s", body, want)
		}
	default:
		t.Error("the driver posted nothing after the 422 in place")
	}
}
