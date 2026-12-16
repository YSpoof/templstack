// Package news has middleware of its own that guards no code either.
package news

import (
	"net/http"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// CountViews adds a header to every answer below /news.
//
//templstack:middleware publiccode
func CountViews(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Chain", "news")
		next.ServeHTTP(w, r)
	})
}

//templstack:page
func Index() templ.Component { return templ.Text("news.Index") }
