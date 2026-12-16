package handlertest_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/basic"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/dotted"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/endpoints"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/middleware"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/tails"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/typed"
)

// servesRequest builds the request of a case, with its path as written, so
// that unclean paths and escapes reach the handler as a server reads them.
func servesRequest(t *testing.T, method, path string) *http.Request {
	t.Helper()
	r := httptest.NewRequest(method, "/", nil)
	u, err := url.ParseRequestURI(path)
	if err != nil {
		t.Fatal(err)
	}
	r.URL = u
	return r
}

// answerOf is the status of h for the request, following the one redirect
// that cleans an unclean path, as a client does.
func answerOf(t *testing.T, h http.Handler, method, path string) int {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, servesRequest(t, method, path))
	if rec.Code == http.StatusTemporaryRedirect {
		location := rec.Header().Get("Location")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, servesRequest(t, method, location))
	}
	return rec.Code
}

// TestServes asks Serves and the handler about each request: the path is the
// tree's exactly when the handler's answer is not the 404 of its not-found
// page. Cases marked own404 are the tree's and still answer 404: a value that
// names no page, which the page or handler answers itself, and a file of the
// browser runtime that does not exist.
func TestServes(t *testing.T) {
	type tree struct {
		name   string
		serves func(*http.Request) bool
		h      http.Handler
		cases  []servesCase
	}
	for _, tr := range []tree{
		{"basic", basic.Serves, basic.Handler(), []servesCase{
			{"GET", "/", true, false},
			{"HEAD", "/about", true, false},
			{"POST", "/about", true, false},
			{"DELETE", "/about", true, false}, // 405: the path is the tree's under GET
			{"GET", "/posts/7", true, false},
			{"POST", "/posts/7", true, false},
			{"GET", "/users/ann/settings", true, false},
			{"GET", "/posts/abc", true, true}, // the page answers a value that is not an int with its 404
			{"GET", "/posts/042", true, true},
			{"GET", "/nowhere", false, false},
			{"POST", "/nowhere", false, false},
			{"GET", "/posts/7/more", false, false},
			{"GET", "/api/stats", false, false}, // a path of the endpoints tree
			{"GET", "/about/", true, false},     // the other form, redirected
			{"GET", "/_templstack/pages.js", true, false},
			{"GET", "/_templstack/nothing.js", true, false}, // the stand-in browser files answer every name
			{"GET", "/_templstack", true, false},
			{"POST", "/_templstack/pages.js", true, false},
			{"GET", "/%5Ftemplstack/pages.js", true, false},
			// Unclean paths are answered as their clean form.
			{"GET", "//about", true, false},
			{"GET", "/posts/../about", true, false},
			{"GET", "/posts/./7", true, false},
			{"GET", "/nope/../nowhere", false, false},
			{"GET", "/about/../_templstack/pages.js", true, false},
			{"GET", "/posts/7/../abc", true, true},
			{"GET", "/files/a%2F..%2Fb", false, false}, // an encoded slash is data, not structure
		}},
		{"endpoints", endpoints.Serves, endpoints.Handler(), []servesCase{
			{"GET", "/api/stats", true, false},
			{"PATCH", "/api/stats", true, false},
			{"GET", "/health", true, false},
			{"POST", "/health", true, false}, // 405: GET is its method
			{"POST", "/upload", true, false},
			{"GET", "/upload", true, false}, // 405: POST is its method
			{"PUT", "/upload", true, false},
			{"GET", "/api/users/7", true, false},
			{"PUT", "/api/users/7", true, false},
			{"GET", "/api/users/x", true, true}, // the handler's plain 404
			{"GET", "/api/files/a/b", true, false},
			{"GET", "/nothing", false, false},
			{"PUT", "/api/nothing", false, false},
			{"GET", "/api/ping", true, false},
			{"HEAD", "/api/ping", true, false},
		}},
		{"middleware", middleware.Serves, middleware.Handler(), []servesCase{
			// The middleware's refusal is its answer; Serves runs none.
			{"GET", "/admin/users", true, false},
			{"POST", "/admin/export", true, false},
			{"GET", "/admin/posts/7", true, false},
			{"GET", "/admin/posts/x", true, false}, // refused by the middleware before the page reads the value
			{"GET", "/dashboard", true, false},
			{"GET", "/_templstack/pages.js", true, false},
		}},
		{"tails", tails.Serves, tails.Handler(), []servesCase{
			{"GET", "/files", true, false},
			{"GET", "/files/a/b/c", true, false},
			{"GET", "/wiki/a/b", true, false},
			{"GET", "/docs/intro", true, false},
			{"GET", "/posts/1/2", true, false},
			{"GET", "/posts/1/2/3", false, false},
		}},
		{"typed", typed.Serves, typed.Handler(), []servesCase{
			{"GET", "/colors/shade", true, false},
			{"GET", "/palette/red", true, false},
			{"GET", "/tags/go", true, false},
			{"GET", "/colors/shade/red/extra", false, false},
		}},
		{"dotted", dotted.Serves, dotted.Handler(), []servesCase{
			{"GET", "/about.v2", true, false},
			{"GET", "/feed.xml", true, false},
			{"POST", "/feed.xml", true, false},
			{"GET", "/about", false, false},
		}},
	} {
		t.Run(tr.name, func(t *testing.T) {
			for _, c := range tr.cases {
				if got := tr.serves(servesRequest(t, c.method, c.path)); got != c.serves {
					t.Errorf("%s %s: Serves %v, want %v", c.method, c.path, got, c.serves)
				}
				// The handler agrees: its not-found 404 exactly when the tree
				// does not serve, and the 404 of the tree's own answers.
				status := answerOf(t, tr.h, c.method, c.path)
				if want := !c.serves || c.own404; (status == http.StatusNotFound) != want {
					t.Errorf("%s %s: Handler answers %d, want 404 %v", c.method, c.path, status, want)
				}
			}
		})
	}
}

// servesCase is a request and whether the tree serves it. own404 marks a
// request the tree serves that answers 404 all the same.
type servesCase struct {
	method, path string
	serves       bool
	own404       bool
}

// TestServesRunsNothing: Serves reads neither the host nor the body.
func TestServesRunsNothing(t *testing.T) {
	r := servesRequest(t, "POST", "/about")
	r.Host = "elsewhere.example"
	r.Body = failingBody{t}
	if !basic.Serves(r) {
		t.Error("Serves false for a request of another host")
	}
}

// failingBody is a request body that fails the test when read.
type failingBody struct{ t *testing.T }

func (b failingBody) Read([]byte) (int, error) {
	b.t.Error("Serves read the body")
	return 0, io.EOF
}

func (failingBody) Close() error { return nil }

// TestServesConcurrent calls Serves from many goroutines while the handler
// serves, on a tree no other test builds first, for the race detector.
func TestServesConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				if i%2 == 0 {
					if !dotted.Serves(servesRequest(t, "GET", "/about.v2")) || dotted.Serves(servesRequest(t, "GET", "/nowhere")) {
						t.Error("Serves answered wrongly")
						return
					}
					continue
				}
				rec := httptest.NewRecorder()
				dotted.Handler().ServeHTTP(rec, servesRequest(t, "GET", "/about.v2"))
				if rec.Code != 200 || !strings.Contains(rec.Body.String(), "about") {
					t.Errorf("handler answered %d %q", rec.Code, rec.Body.String())
					return
				}
			}
		}()
	}
	wg.Wait()
}
