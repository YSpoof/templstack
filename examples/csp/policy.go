package main

import (
	"crypto/rand"
	"net/http"

	"github.com/a-h/templ"
)

// app is the generated handler behind the policy.
func app() http.Handler { return withPolicy(Handler()) }

// withPolicy sends a content security policy with a new nonce on every
// response, and puts the nonce in the request's context with
// templ.WithNonce: @ui.Scripts() then writes it on the framework's script
// element, the one script of the page. The policy:
//
//   - script-src: only a script that carries the nonce, and what it loads
//     ('strict-dynamic'); no inline script and no eval run without it;
//   - connect-src 'self': calls, shard requests and the page fetches of
//     navigation in place go to this origin;
//   - style-src 'self': this page has no style; a page that uses rx.Style
//     needs style-src-attr 'unsafe-inline' (docs/security.md);
//   - require-trusted-types-for 'script': no string reaches a sink that
//     parses HTML or loads a script; trusted-types templstack allows the
//     runtime's one policy, through which the shard's HTML passes;
//   - base-uri, form-action, object-src and frame-ancestors close what a
//     page that was injected into could use.
//
// The wrapper runs before the route handler, so it reads and sets headers
// only; cookies and the session are for code inside it.
func withPolicy(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := rand.Text()
		w.Header().Set("Content-Security-Policy",
			"default-src 'none'; script-src 'nonce-"+nonce+"' 'strict-dynamic'; connect-src 'self'; "+
				"style-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'self'; object-src 'none'; frame-ancestors 'none'; "+
				"require-trusted-types-for 'script'; trusted-types templstack")
		next.ServeHTTP(w, r.WithContext(templ.WithNonce(r.Context(), nonce)))
	})
}
