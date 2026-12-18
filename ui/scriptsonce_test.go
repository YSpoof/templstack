package ui

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// Scenario "A page calls ui.Scripts": a layout-less Go page that calls
// ui.Styles and ui.Scripts itself, inside the framework's document, gets
// them once, in the document's head: the document's own calls win and the
// page's write nothing. Under a layout that writes them, the page's later
// calls write nothing either.
func TestScriptsOncePerRender(t *testing.T) {
	setStyles(t, testCSS)
	page := templ.Join(Styles(), text("<p>one</p>"), Scripts())
	body := getPage(servePage(func(*http.Request) templ.Component { return Document(PageRegion(page)) }, pages()), "/x", nil).Body.String()
	head, rest, _ := strings.Cut(body, "</head>")
	if strings.Count(body, `<script type="module"`) != 1 || strings.Count(body, `rel="stylesheet"`) != 1 || !strings.Contains(head, `<script type="module"`) ||
		!strings.Contains(head, `rel="stylesheet"`) || !strings.Contains(rest, "<p>one</p>") {
		t.Errorf("want one stylesheet and one runtime, in the head:\n%s", body)
	}
	inner := templ.Join(text("<p>two</p>"), Scripts())
	layout := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		io.WriteString(w, "<!DOCTYPE html><html><head>")
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		io.WriteString(w, "</head><body>")
		if err := PageRegion(inner).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</body></html>")
		return err
	})
	body = getPage(servePage(func(*http.Request) templ.Component { return layout }, pages()), "/x", nil).Body.String()
	head, _, _ = strings.Cut(body, "</head>")
	if strings.Count(body, `<script type="module"`) != 1 || !strings.Contains(head, `<script type="module"`) || !strings.Contains(body, "<p>two</p>") {
		t.Errorf("under a layout, want one runtime, the layout's:\n%s", body)
	}
}
