package ui

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The resources of these tests, with names unique in the package's tests.
var (
	// gapsRequest returns the method and the address of the request its
	// function runs with.
	gapsRequest = NewResource0("uiGapsTest.request", func(cx *Cx) (string, error) {
		r := cx.Request()
		return r.Method + " " + r.URL.RequestURI(), nil
	})

	// gapsInner and gapsOuter: the function of gapsOuter reads gapsInner,
	// as a component would, with its Cx.
	gapsInner = NewResource0("uiGapsTest.inner", func(cx *Cx) (string, error) { return "inner", nil })
	gapsOuter = NewResource0("uiGapsTest.outer", func(cx *Cx) (string, error) { return "outer " + gapsInner.Get(cx), nil })

	// gapsFlashed reads the flash in its function.
	gapsFlashed = NewResource0("uiGapsTest.flashed", func(cx *Cx) (string, error) {
		kind, text := Flashed(cx)
		return kind + text, nil
	})
)

// gapsNested is the panic of a resource's function that reads another
// resource.
const gapsNested = `ui: resource "uiGapsTest.inner": Get needs the ctx of a component; outside a render call its function`

// A resource's function that reads another resource with its Cx panics:
// its context holds no render. Read in a page, the page fails as for any
// panic of a resource: 500, the error page, the hook told once of the
// page, with the panic; requested from its endpoint, the item is 500 and
// the hook is told once of the resource.
func TestResourceReadsResource(t *testing.T) {
	got := recordFailures(t)
	rec := get(servePage(func(*http.Request) templ.Component {
		return readText(func(ctx context.Context) string { return gapsOuter.Get(ctx) })
	}, errorPage), http.MethodGet)
	wantFailures(t, "inline", got(), Failure{Kind: "page", Status: 500})
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != "<p>error</p>" || len(got()) != 1 || got()[0].Panic != gapsNested {
		t.Errorf("inline: %d %q, told %+v", rec.Code, rec.Body, got())
	}

	got = recordFailuresAgain(t)
	rw := postResource("uiGapsTest.outer", `[[]]`, nil)
	wantFailures(t, "endpoint", got(), Failure{Kind: "resource", Name: "uiGapsTest.outer", Status: 500})
	if rw.Code != http.StatusOK || rw.Body.String() != `[[500]]` || len(got()) != 1 || got()[0].Panic != gapsNested {
		t.Errorf("endpoint: %d %q, told %+v", rw.Code, rw.Body, got())
	}
}

// ui.Flashed in a resource's function panics, naming itself and the
// resource: reading the flash would consume it.
func TestResourceFlashed(t *testing.T) {
	const want = `ui.Flashed: resource "uiGapsTest.flashed" only reads: use cookies, flashes and sessions in a procedure, a form's function or a page`
	got := recordFailures(t)
	postResource("uiGapsTest.flashed", `[[]]`, nil)
	if told := got(); len(told) != 1 || told[0].Panic != want {
		t.Errorf("told %+v, want the panic %q", told, want)
	}
}

// cx.Request() in a resource's function: the page's request in a render,
// the endpoint's request (POST of AssetsPath/resource/NAME, without the
// page's path and query) on the wire, in a page data request and in a view
// navigation alike.
func TestResourceRequestMethodAndPath(t *testing.T) {
	endpoint := "POST " + resourcePath + "uiGapsTest.request"
	page := readText(func(ctx context.Context) string { return gapsRequest.Get(ctx) })
	if rw := getPage(pageOf(page), "/posts/3?sort=new", nil); rw.Body.String() != "GET /posts/3?sort=new" {
		t.Errorf("inline: %q", rw.Body)
	}
	if rw := postResource("uiGapsTest.request", `[[]]`, nil); rw.Body.String() != `[["t","`+endpoint+`"]]` {
		t.Errorf("endpoint: %q", rw.Body)
	}
	chain := &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{passOn}}
	if rw := postData(dataHandler(t, chain), "/posts/3?sort=new", `[["uiGapsTest.request",[]]]`, nil); rw.Body.String() != `[["t","`+endpoint+`"]]` {
		t.Errorf("page data: %d %q", rw.Code, rw.Body)
	}
	vh := viewNavHandler(t, chain)
	_, frame := navigation(vh, "/posts/3", nil)
	rw := postView(vh, "/posts/3?sort=new", `[["uiGapsTest.request",[]]]`, frame, "", nil)
	if want := fmt.Sprintf(`["uiGapsTest.request",[],"t",%q]`, endpoint); !strings.Contains(rw.Body.String(), want) {
		t.Errorf("view navigation: %d, no %s in\n%s", rw.Code, want, rw.Body)
	}
}
