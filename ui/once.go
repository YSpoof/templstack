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
// connection for each live item (docs/middleware.md, "How often a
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
//
// Keys compare as context keys do: use a value of an unexported type of
// the middleware's package. A nil or not comparable key panics, and so
// does a call for a key already kept with another type T. Calls for one
// key wait for each other; fn must not call OncePerRequest for its own
// key. When fn panics nothing is kept, and a later call calls fn again.
// Cookies fn sets with SetCookie go out once with the request's answer,
// and they stay with the kept value: a run that fails after fn returned,
// whose own cookies are dropped (a page render that fails, a live
// connection's check that panics, whose audience fails or whose chain
// answers 5xx), keeps them, since every later run returns the value
// without setting them again. Header lines fn adds to a run's writer go
// out with that run's answer only. A resource's function may call it: it keeps a value, and writes
// nothing to the answer. ctx is as for Cookie.
func OncePerRequest[T any](ctx context.Context, key any, fn func() T) T {
	if key == nil || !reflect.TypeOf(key).Comparable() {
		panic(fmt.Sprintf("ui.OncePerRequest: the key %T is nil or not comparable: use a value of an unexported type, as for a context key", key))
	}
	v := record(ctx, "ui.OncePerRequest").Once(key, func() any { return keptOnce[T]{fn()} })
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
