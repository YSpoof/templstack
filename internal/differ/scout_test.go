package differ

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The scout refuses a start that does not answer 200, a redirect or a 404,
// and says to give the tree a Start or a Visitor; a tree's visitor's cookie
// follows the browser's own.
func TestDifferStart(t *testing.T) {
	tree := http.NewServeMux()
	tree.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/signin", http.StatusSeeOther)
	})
	server := httptest.NewServer(tree)
	defer server.Close()
	for _, start := range []string{"", "/missing"} {
		_, err := newScout(server.URL, start, nil)
		if err == nil || !strings.Contains(err.Error(), "give the tree's list a Start") {
			t.Errorf("start %q: %v", start, err)
		}
	}

	var seen string
	handler, err := Tree{
		Handler: func() http.Handler {
			return http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = r.Header.Get("Cookie") })
		},
		Visitor: func(http.Handler) (string, error) { return "session=s", nil },
	}.handler()
	if err != nil {
		t.Fatal(err)
	}
	for _, own := range []string{"", "theme=dark"} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		if own != "" {
			r.Header.Set("Cookie", own)
		}
		handler.ServeHTTP(httptest.NewRecorder(), r)
		if want := strings.TrimPrefix(own+"; session=s", "; "); seen != want {
			t.Errorf("own cookies %q: the tree saw %q, want %q", own, seen, want)
		}
	}
}
