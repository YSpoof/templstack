package ui

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// notFoundHandler serves /posts/{id} as viewNavHandler does, a page whose
// region decides from its read that the post is gone: ui.NotFound with a
// body of its own, as a universal template writes it.
func notFoundHandler(t *testing.T) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	page := Page(func(r *http.Request) templ.Component {
		id := r.PathValue("id")
		region := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if how := resourceHow.Get(render.WithConsumer(ctx), id); id == "gone" {
				return NotFound(text("<p>no post "+how+"</p>")).Render(ctx, w)
			}
			_, err := io.WriteString(w, "<p>post</p>")
			return err
		})
		return Wrap(layoutOf(shownFrame), PageRegion(region))
	})
	mux := http.NewServeMux()
	mux.Handle("GET /posts/{id}", page)
	mux.Handle("POST /posts/{id}", formPost(page))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// Rule "ui.NotFound in a universal template": a document load renders the
// body with status 404; a view navigation's frame answer stays 200, its
// region left to the browser's render of the view, which renders the body;
// the page data request answers the reads, as for any page.
func TestNotFoundInView(t *testing.T) {
	h := notFoundHandler(t)
	doc := getPage(h, "/posts/gone", nil)
	if doc.Code != http.StatusNotFound || !strings.Contains(doc.Body.String(), "<p>no post ") {
		t.Errorf("document load: %d %s", doc.Code, doc.Body)
	}
	nav, frame := navigation(h, "/posts/gone", nil)
	if nav.Code != http.StatusNotFound || frame == "" {
		t.Errorf("server navigation: %d, frame %q", nav.Code, frame)
	}
	rw := postView(h, "/posts/gone", `[["uiResourceTest.how",["gone"]]]`, frame, "", nil)
	if rw.Code != http.StatusOK || rw.Header().Get(viewHeader) != "1" || strings.Contains(rw.Body.String(), "no post") {
		t.Errorf("view navigation: %d %q %s", rw.Code, rw.Header().Get(viewHeader), rw.Body)
	}
	data := postData(h, "/posts/gone", `[["uiResourceTest.how",["gone"]]]`, nil)
	if data.Code != http.StatusOK || data.Header().Get(viewHeader) != "" {
		t.Errorf("page data request: %d %s", data.Code, data.Body)
	}
}
