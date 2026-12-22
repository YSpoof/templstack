package ui

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui/internal/link"
)

// An ssr=false page under a layout that declares its key: a document load
// renders the layouts around an empty region, the page never runs on the
// server, and the answer is 200; the runtime's navigation renders the page
// whole, with the layouts, and fails (500). On the document load the
// browser renders the page in its layouts' scope, where the second binding
// of the key is refused and skipped (browser/urlState.js:294,311), so the
// page is broken however it is requested, and the generator refuses it like
// any other (internal/templgen keytree.go).
func TestLayoutKeySSRFalsePage(t *testing.T) {
	withRouteView(t, viewIndex)
	withRouteMode(t, link.SSROff)
	var logs strings.Builder
	logAt(t, &logs, slog.LevelError)
	var runs int
	layout := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		rx.Query(ctx, "page", 1)
		io.WriteString(w, `<!DOCTYPE html><html><head>`)
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		io.WriteString(w, `</head><body><nav>layout</nav>`)
		if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, `</body></html>`)
		return err
	})
	page := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		runs++
		rx.Query(ctx, "page", 1)
		_, err := io.WriteString(w, "<p>page</p>")
		return err
	})
	h := Page(func(*http.Request) templ.Component { return Wrap(layout, PageRegion(page)) })
	load := getPage(h, "/x", nil)
	if body := load.Body.String(); load.Code != http.StatusOK || runs != 0 || !strings.Contains(body, "<nav>layout</nav>") || strings.Contains(body, "<p>page</p>") {
		t.Errorf("document load: %d, page ran %d times\n%s", load.Code, runs, body)
	}
	if nav, _ := navigation(h, "/x", nil); nav.Code != http.StatusInternalServerError || runs != 1 {
		t.Errorf("navigation: %d, page ran %d times\n%s", nav.Code, runs, nav.Body)
	} else if !strings.Contains(logs.String(), `key \"page\" declared twice`) {
		t.Errorf("log %s", logs.String())
	}
}
