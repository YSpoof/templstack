package ui

import (
	"net/http"
	"reflect"
)

// serveChecked is the handling procedure calls and streams share, in one
// place: the request checks (checkPost), then the target, a handler that
// reads the arguments, params, from the body and hands them to run with
// the riders of a procedure that declares the shards declared (nil for a
// stream: decodeCall). Between
// the two, serveBehind serves the target behind the chain of the packages
// that created the procedure or stream (middleware.go): the chain's one
// composition, whose innermost handler records that the chain ran and
// serves the target from the request's context, at most once per request
// (a middleware that hands the request on twice gets a 500). So middleware
// never sees a forged request, a refusal decodes nothing, and the target
// reads the request the chain handed on. Without a chain the target runs
// directly.
func serveChecked(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection, e endpoint, name string,
	params []reflect.Type, declared []string, run func(rw http.ResponseWriter, r *http.Request, args []reflect.Value, riders []rider)) {
	if !checkPost(rw, r, protection, e, name) {
		return
	}
	target := func(rw http.ResponseWriter, r *http.Request) {
		args, riders, err := decodeCall(http.MaxBytesReader(rw, r.Body, maxBody), params, declared)
		if err != nil {
			refuseBody(rw, err)
			return
		}
		run(rw, r, args, riders)
	}
	serveBehind(rw, r, chainOf(e.key, name), target)
}
