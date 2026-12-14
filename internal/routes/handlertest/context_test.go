package handlertest_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realctx"
)

// TestOuterContext runs the outer mux and the wrapper of docs/routing.md
// ("Generating, and main.go") around a generated handler: the route beside
// it answers, and the value the wrapper puts in the request's context
// reaches the page's component and the procedure.
func TestOuterContext(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	mux.Handle("/", realctx.Handler())
	h := realctx.WithStore("main", mux)
	for _, c := range []struct {
		method, path, body string
		header             []string
		want               string
	}{
		{"GET", "/healthz", "", nil, "ok"},
		{"GET", "/", "", nil, "page store main"},
		{"POST", "/_templstack/call/realctx.store", "[]", []string{"Content-Type", "application/json", "X-Templstack-Request", "1", "Sec-Fetch-Site", "same-origin"}, `["t","procedure store main"]`},
	} {
		r := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		for i := 0; i < len(c.header); i += 2 {
			r.Header.Set(c.header[i], c.header[i+1])
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), c.want) {
			t.Errorf("%s %s: %d %q, want 200 and %q", c.method, c.path, rec.Code, rec.Body, c.want)
		}
	}
}
