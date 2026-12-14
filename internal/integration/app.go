// Package integration is the test application of templstack: pages of
// several features in one route tree, under one layout, one build and one
// content security policy, driven on the server and in headless Chrome. It
// tests what shows only when the features meet; the examples under
// examples/ show one feature each. Regenerate its Go with
//
//	go run ./cmd/templstack generate internal/integration
package integration

import (
	"crypto/rand"
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// app is the generated handler behind a rule, a short path to the newest
// post, and the content security policy.
func app() http.Handler {
	return withPolicy(ui.Rules(Handler(),
		ui.Rule{Path: "/posts/latest", Redirect: "/posts/3", Status: http.StatusTemporaryRedirect},
	))
}

// withPolicy sends the content security policy of examples/csp with a new
// nonce on every response, and puts the nonce in the request's context
// with templ.WithNonce: @ui.Scripts() then writes it on the framework's
// script element. No page holds an inline script or style, so style-src
// 'self' admits the built stylesheet and nothing else.
func withPolicy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := rand.Text()
		w.Header().Set("Content-Security-Policy",
			"default-src 'none'; script-src 'nonce-"+nonce+"' 'strict-dynamic'; connect-src 'self'; "+
				"style-src 'self'; img-src 'self'; base-uri 'none'; form-action 'self'; object-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r.WithContext(templ.WithNonce(r.Context(), nonce)))
	})
}
