package ui

import (
	"context"
	"fmt"
	"reflect"
)

// OncePerRequest returns the value kept under key for the HTTP request ctx
// belongs to, calling fn and keeping its result on the first call for key
// in that request. A middleware may run more than once in one request:
// for the page and again behind the chain of each resource a page data
// request, a view navigation or a mutation's answer reads, and at a live
// connection for each live item (docs/middlewareruns.md, "How often a
// middleware runs"). A middleware with a side effect, such as refreshing
// an expired access token at an identity provider, does it in fn: every
// later run of every chain of the request gets the kept result without
// calling fn. Two HTTP requests never share a value.
//
// It is an explicit opt-in of the middleware's author: a resource's chain
// still gets the request as it arrived and nothing the page's chain put in
// the context; a run sees a kept value only by asking for its key. Keep
// only what every run would compute alike from the request as it arrived,
// the middleware's own result (the refreshed identity), never something a
// resource may not see, such as what a run derived from the page's URL.
// A value later runs update is kept as a pointer to a small struct, which
// every run gets: the runs are sequential today, but guard it with a mutex
// if one may outlive its chain (http.TimeoutHandler).
//
// Keys compare as context keys do: use a value of an unexported type of
// the middleware's package. A nil or not comparable key panics, and so
// does a call for a key already kept with another type T. Calls for one
// key wait for each other, from any goroutine of the request; a call fn
// makes for its own key, directly or through the fn of another key,
// panics instead of waiting for itself (one from a goroutine fn starts
// and waits for still waits). When fn panics nothing is kept, and a later
// call calls fn again.
//
// Cookies fn sets with SetCookie go out once with the request's answer,
// whatever its status, and they stay with the kept value: a run that fails
// after fn returned, whose own cookies are dropped (a live connection's
// check that panics, whose audience fails or whose chain answers 5xx), and
// an answer of 500 or above as a whole (a page render that fails, a
// procedure that panics) send them, since every later run returns the
// value without setting them again. So an answer of 5xx may carry
// Set-Cookie, but only cookies a kept fn set: one set outside fn, by a
// middleware or by the handler that failed, is dropped as before, but for
// a deletion of the session's cookie. Header lines fn adds to a run's
// writer go out with that run's answer only. A resource's function may
// call it: it keeps a value, and writes nothing to the answer. ctx is as
// for Cookie.
func OncePerRequest[T any](ctx context.Context, key any, fn func() T) T {
	if key == nil || !reflect.TypeOf(key).Comparable() {
		panic(fmt.Sprintf("ui.OncePerRequest: the key %T is nil or not comparable: use a value of an unexported type, as for a context key", key))
	}
	v, ok := record(ctx, "ui.OncePerRequest").Once(key, func() any { return keptOnce[T]{fn()} })
	if !ok {
		panic(fmt.Sprintf("ui.OncePerRequest: fn called OncePerRequest for its own key %T: it would wait for itself", key))
	}
	k, ok := v.(keptOnce[T])
	if !ok {
		panic(fmt.Sprintf("ui.OncePerRequest: the key %T keeps a value of type %v in this request, not %v", key, v.(keptAny).keptType(), reflect.TypeFor[T]()))
	}
	return k.value
}

// keptOnce is a value OncePerRequest keeps: a box, so that a nil of an
// interface type is kept as a T too.
type keptOnce[T any] struct{ value T }

// keptAny is a keptOnce value of any type, for the message of a mismatch.
type keptAny interface{ keptType() reflect.Type }

func (keptOnce[T]) keptType() reflect.Type { return reflect.TypeFor[T]() }
