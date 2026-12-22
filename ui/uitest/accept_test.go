package uitest

import (
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
)

// Requirement "What each request carries", the Accept of each helper: Get
// of a path that names nothing shows the error page, but with an Accept of
// the client's Header, which it sends instead: */* gets the plain 404.
// Navigate and NavigateFrom send text/html over the client's Accept.
// PageData, ViewNavigate and PrefetchView send none.
func TestHelpersAccept(t *testing.T) {
	withPageData(t)
	s := newSpy()
	c := New(t, s)
	if a := c.Get("/nowhere"); a.Status != http.StatusNotFound || !strings.Contains(a.Body, `<h1 class="missing">Not found: /nowhere</h1>`) {
		t.Errorf("Get: %d %q", a.Status, a.Body)
	}
	from := c.Get("/data")
	own := c.With(t)
	own.Header.Set("Accept", "*/*")
	if a := own.Get("/nowhere"); a.Status != http.StatusNotFound || a.Body != "404 page not found\n" || a.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("Get, the client's Accept */*: %d %q %v", a.Status, a.Body, a.Header)
	}
	own.Navigate("/nowhere")
	if got := s.last().Header.Values("Accept"); !slices.Equal(got, []string{"text/html"}) {
		t.Errorf("Navigate, the client's Accept */*: Accept %q", got)
	}
	own.NavigateFrom(from, "/data")
	if got := s.last().Header.Values("Accept"); !slices.Equal(got, []string{"text/html"}) {
		t.Errorf("NavigateFrom, the client's Accept */*: Accept %q", got)
	}
	for name, send := range map[string]func(){
		"PageData":     func() { c.PageData("/data", Read(data.Posts, 1)) },
		"ViewNavigate": func() { c.ViewNavigate(from, "/data", Read(data.Posts, 1)) },
		"PrefetchView": func() { c.PrefetchView(from, "/data", Read(data.Posts, 1)) },
	} {
		send()
		if got := s.last().Header.Values("Accept"); got != nil {
			t.Errorf("%s: Accept %q", name, got)
		}
	}
}

// A HEAD with an empty Accept line ("Accept:" on the wire, which net/http
// reads as one line "") gets the plain answer of a request without Accept:
// no body, Vary: Accept, the plain 404's headers.
func TestHeadEmptyAccept(t *testing.T) {
	srv := httptest.NewServer(fixture.App())
	defer srv.Close()
	head := func(accept []string) (*http.Response, string) {
		r, _ := http.NewRequest(http.MethodHead, srv.URL+"/nowhere", nil)
		if accept != nil {
			r.Header["Accept"] = accept
		}
		res, err := srv.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		res.Header.Del("Date")
		return res, string(body)
	}
	empty, body := head([]string{""})
	none, _ := head(nil)
	if empty.StatusCode != http.StatusNotFound || body != "" || !slices.Equal(empty.Header.Values("Vary"), []string{"Accept"}) ||
		empty.Header.Get("Cache-Control") != "no-store" || !maps.EqualFunc(empty.Header, none.Header, slices.Equal) {
		t.Errorf("HEAD, empty Accept: %d %q %v\nwithout Accept: %v", empty.StatusCode, body, empty.Header, none.Header)
	}
}
