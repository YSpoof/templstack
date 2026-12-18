package ui

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// A csr=false page that sets its title with ui.Head gets the head's
// elements merged at the end of the head, as any page, without the head
// region's comments, which only the runtime reads: under a layout and in
// the framework's default document. The same page in the default mode has
// them.
func TestCSRFalseHeadWritesNoRegionComments(t *testing.T) {
	page := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := Head().Render(templ.WithChildren(ctx, text(`<title>T</title>`)), w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "<p>page</p>")
		return err
	})
	handlers := map[string]http.Handler{
		"a layout":             Page(func(*http.Request) templ.Component { return Wrap(layoutOf(shownFrame), PageRegion(page)) }),
		"the default document": Page(func(*http.Request) templ.Component { return Document(PageRegion(page)) }),
	}
	for name, h := range handlers {
		if body := getPage(h, "/x", nil).Body.String(); !strings.Contains(body, "<!--"+headMarker+" ") {
			t.Fatalf("%s: a default page lacks the head region:\n%s", name, body)
		}
	}
	withRouteMode(t, link.CSROff)
	for name, h := range handlers {
		body := getPage(h, "/x", nil).Body.String()
		for _, trace := range []string{"<!--" + headMarker + " ", "<!--/" + headMarker + " ", "<script", "data-templstack-"} {
			if strings.Contains(body, trace) {
				t.Errorf("%s: %q in\n%s", name, trace, body)
			}
		}
		if !strings.Contains(body, "<title>T</title></head>") || !strings.Contains(body, "<p>page</p>") {
			t.Errorf("%s: the title or the page is missing:\n%s", name, body)
		}
	}
}
