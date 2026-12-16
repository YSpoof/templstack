package ui

import (
	"net/http"
	"testing"

	"github.com/a-h/templ"
)

// A form posted to a page whose function reads a resource: a read that
// stops the function still names a page, on a tree's page (formPost) and
// on a hand-mounted one, unless it fails with 404, which says the page's
// own data is not there, as a GET of the page answers.
//
// A redirect (a guard such as "sign in first") names a page: the visitor
// saw the page with a GET before posting, and the form's function, an
// endpoint as every form, checks the visitor itself; the redirect is the
// page's answer to a GET, not a statement that the path names nothing.
func TestResourceStopNamesAPage(t *testing.T) {
	for _, c := range []struct {
		how    string
		status int // of the submission in place
	}{
		{"redirect", http.StatusNoContent},
		{"fail gone", http.StatusNoContent},
		{"fail", http.StatusNotFound},
	} {
		page := Page(func(r *http.Request) templ.Component { return text(resourceHow.Get(r.Context(), c.how)) })
		for name, h := range map[string]http.Handler{"tree page": formPost(page), "hand-mounted page": page} {
			before := resourceFormRuns.Load()
			rw := submit(h, "/items?_form=uiResourceTest.form", "Case=stay", true, nil)
			ran := resourceFormRuns.Load() - before
			if rw.Code != c.status || (c.status == http.StatusNotFound) != (ran == 0) {
				t.Errorf("%s, %s: %d %v, the form ran %d times", c.how, name, rw.Code, rw.Header(), ran)
			}
		}
	}
}
