package ui

import (
	"context"
	"errors"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// The action of a form on a page whose address is over the limit of a
// submission's (render.MaxDestination).

// longPage writes the <form> of formEdit.
var longPage = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
	if _, err := io.WriteString(w, "<form"); err != nil {
		return err
	}
	if err := templruntime.RenderAttributes(ctx, w, w, "form", ref.FormRef(ctx, formEdit)); err != nil {
		return err
	}
	_, err := io.WriteString(w, "></form>")
	return err
})

var actionAttribute = regexp.MustCompile(` action="([^"]*)"`)

// unreadBody is a body that no one may read.
type unreadBody struct{ t *testing.T }

func (b unreadBody) Read([]byte) (int, error) {
	b.t.Error("the body was read")
	return 0, errors.New("read")
}

// A submission is answered 414 exactly when the page's address, without
// _form and _key, counts over 4096 bytes, by whichever way it is sent: to
// the form's action, as the browser itself sends it, or to the document's
// URL, as the runtime does; neither runs the function nor reads the body.
// The action the page writes stays short.
func TestFormActionOfALongAddressIsRefusedAsTheAddressIs(t *testing.T) {
	page := func(*http.Request) templ.Component { return longPage }
	mux := http.NewServeMux()
	mux.Handle("GET /edit", servePage(page, nil))
	mux.Handle("POST /edit", formPost(servePage(page, nil)))
	tree := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
	const start = "/edit?id=7&pad=" // 15 bytes
	for _, c := range []struct {
		name, address string
		long          bool
	}{
		{"4096 bytes", start + strings.Repeat("a", 4081), false},
		{"4097 bytes", start + strings.Repeat("a", 4082), true},
		{"4096 bytes, a backslash as %5C", start + `\` + strings.Repeat("a", 4078), false},
		{"4097 bytes, a backslash as %5C", start + `\` + strings.Repeat("a", 4079), true},
		{"4096 bytes beside the framework's pairs", start + strings.Repeat("a", 4081) + "&_key=old&%5Fform=x&&_long=1", false},
		{"4097 bytes beside the framework's pairs", start + strings.Repeat("a", 4082) + "&_key=old&%5Fform=x&&_long=1", true},
	} {
		for what, h := range map[string]http.Handler{"a route tree": tree, "ui.Page": Page(page)} {
			got := httptest.NewRecorder()
			h.ServeHTTP(got, httptest.NewRequest(http.MethodGet, c.address, nil))
			found := actionAttribute.FindStringSubmatch(got.Body.String())
			if found == nil {
				t.Fatalf("%s, %s: no action in %.200q", what, c.name, got.Body)
			}
			action, err := url.Parse(html.UnescapeString(found[1]))
			if err != nil {
				t.Fatal(err)
			}
			if short := len(action.String()) < 100; short != c.long {
				t.Errorf("%s, %s: an action of %d bytes", what, c.name, len(action.String()))
			}
			native := (&url.URL{Path: "/edit"}).ResolveReference(action).String()
			kept := strings.Join(render.WithoutFormQuery(strings.TrimPrefix(c.address, "/edit?")), "&")
			for way, target := range map[string]string{"native": native, "in place": "/edit?" + kept + "&_form=uiFormServe.edit"} {
				before := formRuns.Load()
				rw := submit(h, target, "Email=a", way == "in place", func(r *http.Request) {
					if c.long {
						r.Body = io.NopCloser(unreadBody{t})
					}
				})
				status, runs := http.StatusSeeOther, int64(1)
				switch {
				case c.long:
					status, runs = http.StatusRequestURITooLong, 0
				case way == "in place":
					status = http.StatusNoContent
				}
				if ran := formRuns.Load() - before; rw.Code != status || ran != runs {
					t.Errorf("%s, %s, %s: status %d, %d runs, want %d, %d", what, c.name, way, rw.Code, ran, status, runs)
				}
			}
		}
	}
}
