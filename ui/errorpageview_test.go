package ui

import (
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// An error page is not its route's page: its table carries nothing of the
// route's view. While the browser renders views, a page that refuses its
// visitor (ui.Fail) or names no page answers with an error page whose
// table holds no descriptor of the forms the refused page's view reaches;
// the page itself, rendered, holds them.
func TestErrorPageCarriesNothingOfTheRoutesView(t *testing.T) {
	withRouteView(t, viewIndex)
	withPageData(t)
	withViewForms(t, viewIndex, formRenderSecret)
	errorPages := func(*http.Request, int) []func() templ.Component {
		return []func() templ.Component{func() templ.Component { return Wrap(layoutOf(shownFrame), PageRegion(text("<p>refused</p>"))) }}
	}
	const descriptor = `["uiFormRender.secret",`
	shown := servePage(func(*http.Request) templ.Component {
		return Wrap(layoutOf(shownFrame), PageRegion(text("<p>page</p>")))
	}, errorPages)
	if rw := getPage(shown, "/x", nil); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), descriptor) {
		t.Fatalf("the page: %d\n%s", rw.Code, rw.Body)
	}
	for name, page := range map[string]func(*http.Request) templ.Component{
		"a page that refuses": func(*http.Request) templ.Component {
			return Wrap(layoutOf(shownFrame), PageRegion(Fail(http.StatusForbidden)))
		},
		"no page":           func(*http.Request) templ.Component { return noPage },
		"a page that fails": failing("error"),
	} {
		rw := getPage(servePage(page, errorPages), "/x", nil)
		body := rw.Body.String()
		if !strings.Contains(body, "<p>refused</p>") {
			t.Fatalf("%s: %d\n%s", name, rw.Code, body)
		}
		if strings.Contains(body, descriptor) {
			t.Errorf("%s: the error page (%d) describes the forms of the route's view:\n%s", name, rw.Code, body[strings.Index(body, `"d":`):])
		}
	}
}
