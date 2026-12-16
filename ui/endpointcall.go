package ui

import (
	"io"
	"net/http"
)

// serveChecked is the handling procedure calls, streams and resources
// share, in one place: the request checks (checkPost), then the target,
// which reads the body, bounded by maxBody, with decode: it returns the
// function to run with what it read, or an error, answered 413 or 400
// (refuseBody) with nothing run. Between the two, serveBehind serves the
// target behind the chain of the packages that created the procedure,
// stream or resource (middleware.go): the chain's one composition, whose
// innermost handler records that the chain ran and serves the target from
// the request's context, at most once per request (a middleware that hands
// the request on twice gets a 500). So middleware never sees a forged
// request, a refusal decodes nothing, and the target reads the request the
// chain handed on. Without a chain the target runs directly.
func serveChecked(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection, e endpoint, name string,
	decode func(body io.Reader) (run http.HandlerFunc, err error)) {
	if !checkPost(rw, r, protection, e, name) {
		return
	}
	target := func(rw http.ResponseWriter, r *http.Request) {
		run, err := decode(http.MaxBytesReader(rw, r.Body, maxBody))
		if err != nil {
			refuseBody(rw, err)
			return
		}
		run(rw, r)
	}
	serveBehind(rw, r, chainOf(e.key, name), target)
}
