package ui_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/yspoof/templstack/ui"
)

// The rules of docs/routing.md, around a stand-in for the generated
// Handler().
func ExampleRules() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "page ", r.URL.Path)
	})
	h := ui.Rules(handler,
		ui.Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: http.StatusPermanentRedirect},
		ui.Rule{Path: "/docs/", Header: http.Header{"X-Robots-Tag": {"noindex"}}},
	)
	for _, target := range []string{"/blog/a%20b/c%3Fd", "/blog/a?page=2", "/docs/intro"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		fmt.Printf("%d Location=%q X-Robots-Tag=%q %q\n", rec.Code, rec.Header().Get("Location"), rec.Header().Get("X-Robots-Tag"), rec.Body)
	}
	// Output:
	// 308 Location="/posts/a%20b/c%3Fd" X-Robots-Tag="" ""
	// 308 Location="/posts/a?page=2" X-Robots-Tag="" ""
	// 200 Location="" X-Robots-Tag="noindex" "page /docs/intro"
}
