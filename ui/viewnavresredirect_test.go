package ui

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// goRuns counts the runs of uiGoTest.go.
var goRuns atomic.Int64

// goResource is the resource of a page whose job is to refuse or redirect:
// its argument says which, and it returns the argument otherwise.
var goResource = NewResource1("uiGoTest.go", func(cx *Cx, how string) (string, error) {
	goRuns.Add(1)
	switch how {
	case "redirect":
		cx.Redirect("/signin")
	case "offsite":
		cx.Redirect("https://evil.example/x")
	case "self":
		cx.Redirect("/posts/self")
	case "forbidden":
		cx.Fail(http.StatusForbidden)
	case "gone":
		cx.Fail(http.StatusGone)
	}
	return how, nil
})

// goHandler serves the page /posts/{id} as viewNavHandler does, its region
// showing the result of uiGoTest.go for the path value id.
func goHandler(t *testing.T) (http.Handler, string) {
	t.Helper()
	withRouteView(t, viewIndex)
	withPageData(t)
	page := Page(func(r *http.Request) templ.Component {
		viewPageRuns.Add(1)
		region := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "<p>"+goResource.Get(render.WithConsumer(ctx), r.PathValue("id"))+"</p>")
			return err
		})
		return Wrap(layoutOf(shownFrame), PageRegion(region))
	})
	mux := http.NewServeMux()
	mux.Handle("GET /posts/{id}", page)
	mux.Handle("POST /posts/{id}", formPost(page))
	h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
	_, frame := navigation(h, "/posts/3", nil)
	return h, frame
}

// goRead returns the read of uiGoTest.go with the argument how.
func goRead(how string) string { return `["uiGoTest.go",["` + how + `"]]` }

// Scenario "A resource redirects a view navigation": a read whose function
// calls cx.Redirect(to) ends the request with the framework's redirect
// answer, as the page's GET navigation gives it: 204, the destination in
// X-Templstack-Redirect and the page header, no body, in a view navigation
// and a page data request alike (the latter's content type is JSON, the
// former's HTML: the headers set before the chains ran stay). The reads
// after it do not run, and none of the reads' results is sent.
func TestViewNavigationResourceRedirect(t *testing.T) {
	h, frame := goHandler(t)
	get, _ := navigation(h, "/posts/redirect", nil)
	if get.Code != http.StatusNoContent || get.Header().Get(redirectHeader) != "/signin" {
		t.Fatalf("the GET navigation: %d %v", get.Code, get.Header())
	}
	reads := `[` + goRead("a") + `,` + goRead("redirect") + `,` + goRead("b") + `]`
	for name, send := range map[string]func() (int, http.Header, string){
		"view navigation": func() (int, http.Header, string) {
			rw := postView(h, "/posts/3", reads, frame, "", nil)
			return rw.Code, rw.Header(), rw.Body.String()
		},
		"page data request": func() (int, http.Header, string) {
			rw := postData(h, "/posts/3", reads, nil)
			return rw.Code, rw.Header(), rw.Body.String()
		},
	} {
		t.Run(name, func(t *testing.T) {
			before := goRuns.Load()
			code, header, body := send()
			if code != http.StatusNoContent || header.Get(redirectHeader) != "/signin" || header.Get(pageHeader) != currentBuild() ||
				header.Get("Location") != "" || header.Get("Cache-Control") != "no-store" || body != "" {
				t.Errorf("%d %v %q", code, header, body)
			}
			if runs := goRuns.Load() - before; runs != 2 {
				t.Errorf("%d reads ran, want 2: the one before the redirect and the redirect", runs)
			}
		})
	}
}

// A resource that redirects outside the site is refused as a chain's
// redirect is: 500, logged, told to the error hook, no redirect header and
// no Location, in a view navigation and in a page data request.
func TestViewNavigationResourceRedirectRefused(t *testing.T) {
	var logs bytes.Buffer
	withLog(t, &logs)
	told := recordFailures(t)
	h, frame := goHandler(t)
	reads := `[` + goRead("offsite") + `]`
	for name, rw := range map[string]*httptest.ResponseRecorder{
		"view navigation":   postView(h, "/posts/3", reads, frame, "", nil),
		"page data request": postData(h, "/posts/3", reads, nil),
	} {
		if rw.Code != http.StatusInternalServerError || rw.Header().Get(redirectHeader) != "" || rw.Header().Get("Location") != "" {
			t.Errorf("%s: %d %v %q", name, rw.Code, rw.Header(), rw.Body)
		}
	}
	if n := strings.Count(logs.String(), "ui: redirect destination refused"); n != 2 || len(told()) != 2 {
		t.Errorf("logged %d, told %d, want 2 each:\n%s", n, len(told()), &logs)
	}
}

// A read whose function calls cx.Fail(403) or cx.Fail(410) is no redirect: a
// page data request answers 200 with the item [STATUS], and a view
// navigation the page's GET navigation answer, the fallback render, with that status,
// byte for byte but the render's token. The reads around it all run.
func TestViewNavigationResourceFail(t *testing.T) {
	h, frame := goHandler(t)
	for _, c := range []struct {
		how    string
		status int
	}{{"forbidden", http.StatusForbidden}, {"gone", http.StatusGone}} {
		t.Run(c.how, func(t *testing.T) {
			get, _ := navigation(h, "/posts/"+c.how, nil)
			before := goRuns.Load()
			reads := `[` + goRead("a") + `,` + goRead(c.how) + `,` + goRead("b") + `]`
			rw := postView(h, "/posts/"+c.how, reads, frame, "", nil)
			if !samePage(rw, get) || rw.Code != c.status || rw.Header().Get(redirectHeader) != "" {
				t.Errorf("view navigation: %d %v\n%s\nthe GET navigation: %d\n%s", rw.Code, rw.Header(), rw.Body, get.Code, get.Body)
			}
			// The batch's three reads, and the fallback render's own.
			if runs := goRuns.Load() - before; runs != 4 {
				t.Errorf("%d reads ran, want 4", runs)
			}
			data := postData(h, "/posts/"+c.how, reads, nil)
			if want := fmt.Sprintf(`[["t","a"],[%d],["t","b"]]`, c.status); data.Code != http.StatusOK || data.Body.String() != want {
				t.Errorf("page data request: %d %q, want 200 %q", data.Code, data.Body, want)
			}
		})
	}
}
