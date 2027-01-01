package ui

import (
	"io"
	"net/http"
)

// serveChecked is the handling procedure calls and streams share, in one
// place, for a request that passed checkPost and whose name, p's, was found:
// the body bounded by maxBody, before the chain, which may read it too;
// the target, which refuses a page of another visitor (refuseVisitor), or
// marks its answer for a stream the runtime repeats by itself (Restart,
// markVisitor), then reads the body the chain handed on with decode: it
// returns the function to run with what it read, or an error, answered 413
// or 400 (refuseBody) with nothing run. serveBehind serves the target
// behind the chain of the packages that created the procedure or stream
// (middleware.go): the chain's one composition, whose innermost handler
// records that the chain ran and serves the target from the request's
// context, at most once per request (a middleware that hands the request
// on twice gets a 500). So middleware never sees a forged request, a
// refusal decodes nothing, a body is refused only to a visitor the chain
// let through, and the target reads the request the chain handed on.
// Without a chain the target runs directly.
func serveChecked(rw http.ResponseWriter, r *http.Request, e endpoint, p *proc, name string,
	decode func(body io.Reader) (run http.HandlerFunc, err error)) {
	r.Body = http.MaxBytesReader(rw, r.Body, maxBody) // a middleware may read it too
	target := func(rw http.ResponseWriter, r *http.Request) {
		if p.stream != nil && p.stream.restart {
			markVisitor(rw, r, e, name)
		} else if refuseVisitor(rw, r, e, name) {
			return
		}
		run, err := decode(r.Body)
		if err != nil {
			refuseBody(rw, r, err)
			return
		}
		run(rw, r)
	}
	serveBehind(rw, r, chainOf(e.key, name), target)
}
