package ui

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// liveFormHandler serves /live/{id}, whose region reads the live resource
// uiLiveResTest.bump for id, with the view of viewIndex reaching the form
// formRenderPlain.
func liveFormHandler(t *testing.T) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	withViewForms(t, viewIndex, formRenderPlain)
	page := behind(&link.Middleware{Package: "test live"}, Page(func(r *http.Request) templ.Component {
		return Wrap(layoutOf(shownFrame), PageRegion(readsBump(r.PathValue("id"))))
	}))
	mux := http.NewServeMux()
	mux.Handle("GET /live/{id}", page)
	mux.Handle("POST /live/{id}", formPost(page))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// liveGens matches the generations of member l, which every run of
// uiLiveResTest.bump moves.
var liveGens = regexp.MustCompile(`"l":\[\["uiLiveResTest\.bump",\d+\]\]`)

// A view navigation of a page with a live read and a form keeps both: the
// frame document holds the generation read before the reads (member l) and
// the form's descriptor (member d); with the form behind middleware the
// page's chain did not run, it is the server navigation's answer instead,
// but for the generation, which the reads moved.
func TestViewNavigationLiveReadAndForm(t *testing.T) {
	h := liveFormHandler(t)
	_, frame := navigation(h, "/live/3", nil)
	if frame == "" {
		t.Fatal("no frame digest")
	}
	before := hub.generation(bumpKey)
	rw := postView(h, "/live/3", `[["uiLiveResTest.bump",["3"]]]`, frame, "", nil)
	body := rw.Body.String()
	if rw.Header().Get(viewHeader) != "1" || !strings.Contains(body, `"d":[["uiFormRender.plain",`) {
		t.Fatalf("no frame document with the form's descriptor: %d %v\n%s", rw.Code, rw.Header(), body)
	}
	if got := liveGenIn(t, body, render.PageToken(body)); got != before {
		t.Errorf("the frame document holds generation %d, the one before its reads %d", got, before)
	}

	withFormChain(t, "uiFormRender.plain")
	want, _ := navigation(h, "/live/3", nil)
	got := postView(h, "/live/3", `[["uiLiveResTest.bump",["3"]]]`, frame, "", nil)
	for _, rw := range []*httptest.ResponseRecorder{got, want} {
		body := liveGens.ReplaceAllString(rw.Body.String(), `"l":[["uiLiveResTest.bump",0]]`)
		rw.Body.Reset()
		rw.Body.WriteString(body)
	}
	if !samePage(got, want) {
		t.Errorf("a form not placed: %d %q, want the GET navigation's %d", got.Code, got.Header().Get(viewHeader), want.Code)
	}
}
