package debug_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/debug"
	"github.com/yspoof/templstack/ui"
)

// page is a page with the list, rendered through ui.Page as an application
// renders one.
func page(*http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<!DOCTYPE html><html><head>"); err != nil {
			return err
		}
		if err := ui.Scripts().Render(ctx, w); err != nil {
			return err
		}
		if _, err := io.WriteString(w, "</head><body><p>page</p>"); err != nil {
			return err
		}
		if err := debug.Signals().Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</body></html>")
		return err
	})
}

// render returns the page as served in development mode or not.
func render(t *testing.T, dev bool) string {
	t.Helper()
	t.Cleanup(irender.SwitchDev(dev))
	rec := httptest.NewRecorder()
	ui.Page(page).ServeHTTP(rec, httptest.NewRequest("GET", "http://localhost/", nil))
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

// In development mode the list's element carries the render's token; in
// production the same page holds no trace of it.
func TestSignalsOnlyInDevelopment(t *testing.T) {
	dev := render(t, true)
	token := strings.Split(strings.Split(dev, `data-templstack-token="`)[1], `"`)[0]
	if want := `<p>page</p><pre class="templstack-debug" data-ts-debug="` + token + ` signals"></pre></body>`; !strings.Contains(dev, want) {
		t.Errorf("development page %s lacks %s", dev, want)
	}
	// One switch: the page that shows the list announces development mode
	// to the runtime, which loads the list's code only then.
	if !strings.Contains(dev, ` data-templstack-dev="`) {
		t.Errorf("development page %s lacks data-templstack-dev", dev)
	}
	prod := render(t, false)
	if !strings.Contains(prod, "<p>page</p></body>") {
		t.Errorf("production page %s", prod)
	}
	for _, trace := range []string{"debug", "templstack-debug", "data-ts-debug", "signals", "data-templstack-dev"} {
		if strings.Contains(strings.ToLower(prod), trace) {
			t.Errorf("production page holds %q: %s", trace, prod)
		}
	}
}
