package ui

import (
	"context"
	"fmt"
	"strconv"

	"github.com/yspoof/templstack/internal/render"
)

// Resources (add-resources): a resource is a named server function with
// typed arguments and a typed result that a template reads with Get during
// its render, what SvelteKit calls a query. On the server Get runs the
// function inline, once per render for the same arguments
// (resourceinline.go); the browser reads the result the page carries, or
// asks POST /_templstack/resource/NAME (resourceserve.go).

// ResourceOption changes a resource created by NewResource0 to
// NewResource3. Debounce, Live and TimeLimit are those a resource accepts:
// with Debounce the browser waits for a pause in the changes of the
// arguments before it asks; with Live, ui.Invalidate makes every page that
// shows the resource ask again (resourcelive.go); TimeLimit bounds the
// wait of each request.
type ResourceOption interface{ resourceOption() }

// Resource0 is a resource without arguments: a server function a template
// reads with Get, on the server and in the browser.
type Resource0[T Value] struct {
	name  string
	fn    func(cx *Cx) (T, error)
	words []string // the words of its options, which its payload entry carries
}

// Resource1 is a resource with one argument.
type Resource1[A, T Value] struct {
	name  string
	fn    func(cx *Cx, a A) (T, error)
	words []string // the words of its options, which its payload entry carries
}

// Resource2 is a resource with two arguments.
type Resource2[A, B, T Value] struct {
	name  string
	fn    func(cx *Cx, a A, b B) (T, error)
	words []string // the words of its options, which its payload entry carries
}

// Resource3 is a resource with three arguments.
type Resource3[A, B, C, T Value] struct {
	name  string
	fn    func(cx *Cx, a A, b B, c C) (T, error)
	words []string // the words of its options, which its payload entry carries
}

// NewResource0 creates the resource name from fn. Names are unique in a
// program, across procedures, streams and resources; a second one with the
// same name panics. Declare resources as package-level variables, so they
// exist before the first request.
//
// A resource is public to whoever can call its endpoint, like a procedure:
// the middleware of the package that created it guards it, and fn checks
// what the visitor may read. Its arguments are user input, also when a
// page passed them: the endpoint answers any, 1 to 32 argument sets per
// POST, and the framework applies no rate limit of its own (put one in the
// resource's middleware). Its result travels whole to the browser when
// fetched, and so do a consumer read's arguments and result (see Get):
// every exported field of T. Return a view type that holds only what the
// page shows, never a record with fields the visitor must not see.
//
// fn only reads: cx.Emit, cx.Refresh, cx.RefreshPage, cx.Stay,
// ui.SetCookie, ui.Flash, ui.Flashed, ui.StartSession, ui.RenewSession, ui.EndSession and
// ui.SnapshotVisitor panic in it, naming the resource. A returned error is a failure, logged, with status
// 500; cx.Fail chooses a status, and cx.Redirect a redirect, as in a
// procedure. cx.Request is the page's request when a render reads the
// resource and the endpoint's request when the browser asks: pass what fn
// needs of the page's URL as arguments.
//
// Each set of a request that fails is logged, once: a POST of 32 failing
// sets writes 32 records. fn must not call ui.Invalidate: a visitor's POST
// of 32 sets would make every page that shows the live shard or resource
// ask again.
//
// A form posted to a page runs the page function once more, with the
// POST request, to check that the path names a page, before the form's
// checks on a page mounted by hand with ui.Page: a resource the page
// function itself reads (not its templates) runs then too, once more for a
// submission answered with the page again (422). Read resources in the
// templates, or keep those of the page function cheap. (The check cannot
// skip them: a page function may return NoPage after reading its data.)
//
// The arguments and the result have the types of procedures (Value); any
// other panics here. opts are at most one Debounce, one Live and one
// TimeLimit; Every, or an option given twice, panics. With Live, ui.Invalidate and
// ui.InvalidateFor make every open page that shows the resource ask again
// for the argument sets it shows, one request per page: see
// docs/resources.md.
func NewResource0[T Value](name string, fn func(cx *Cx) (T, error), opts ...ResourceOption) Resource0[T] {
	return Resource0[T]{name: name, fn: fn, words: registerResource(name, fn, opts)}
}

// NewResource1 creates the resource name from fn. See NewResource0.
func NewResource1[A, T Value](name string, fn func(cx *Cx, a A) (T, error), opts ...ResourceOption) Resource1[A, T] {
	return Resource1[A, T]{name: name, fn: fn, words: registerResource(name, fn, opts)}
}

// NewResource2 creates the resource name from fn. See NewResource0.
func NewResource2[A, B, T Value](name string, fn func(cx *Cx, a A, b B) (T, error), opts ...ResourceOption) Resource2[A, B, T] {
	return Resource2[A, B, T]{name: name, fn: fn, words: registerResource(name, fn, opts)}
}

// NewResource3 creates the resource name from fn. See NewResource0.
func NewResource3[A, B, C, T Value](name string, fn func(cx *Cx, a A, b B, c C) (T, error), opts ...ResourceOption) Resource3[A, B, C, T] {
	return Resource3[A, B, C, T]{name: name, fn: fn, words: registerResource(name, fn, opts)}
}

// Get returns the resource's result. ctx is the ctx of a component: in a
// render Get runs the function, once per render for the same arguments,
// and a failure (an error, a panic, cx.Fail, cx.Redirect) ends the render
// as ui.Fail or ui.Redirect would, at any depth. A resource of a package
// behind middleware is read only in a render whose request ran that
// middleware.
//
// Only a consumer read publishes: a read in a reactive expression, a
// derived value, an Effect's value or anywhere in a block, which the
// generator writes as Get(templstackref.Consumed(ctx), ...) (package
// rx/ref), is carried in the page's table, its arguments and its whole
// result (every exported field: return a view type), so the browser binds
// without asking. Any other read, {{ }} outside a block, a static block, a
// component's argument, Go code, never is, whatever else the page reads. In a reactive expression of the browser Get reads the
// page's copy of the result and follows refreshes and changes of the
// arguments;
// in an event handler it waits for the server when the page holds no value
// yet. Outside a render Get panics: call the function itself. An argument
// that holds text that is not UTF-8 (a query value such as %ff passed on)
// ends the render with status 400 and a warning naming the resource and
// the argument's position (not its value), without running the function,
// as the endpoint refuses such text. A result that holds such text fails a
// consumer read as an error of the function does: pass text of unknown
// origin through ValidText in the function.
func (q Resource0[T]) Get(ctx context.Context) T {
	return inline(ctx, q.name, nil, func(cx *Cx) (T, error) { return q.fn(cx) })
}

// Get returns the resource's result for a. See Resource0.Get.
func (q Resource1[A, T]) Get(ctx context.Context, a A) T {
	return inline(ctx, q.name, []any{a}, func(cx *Cx) (T, error) { return q.fn(cx, a) })
}

// Get returns the resource's result for a and b. See Resource0.Get.
func (q Resource2[A, B, T]) Get(ctx context.Context, a A, b B) T {
	return inline(ctx, q.name, []any{a, b}, func(cx *Cx) (T, error) { return q.fn(cx, a, b) })
}

// Get returns the resource's result for a, b and c. See Resource0.Get.
func (q Resource3[A, B, C, T]) Get(ctx context.Context, a A, b B, c C) T {
	return inline(ctx, q.name, []any{a, b, c}, func(cx *Cx) (T, error) { return q.fn(cx, a, b, c) })
}

// Pending reports whether a request of the resource is waiting or under
// way: true in the browser from a change of its arguments or a refresh
// until the answer is shown, for every set of arguments and call site of
// the page together. On the server it is always false.
func (q Resource0[T]) Pending() bool { return false }

// Failed returns why the last request of the resource failed ("status N",
// "network", "malformed response", "timeout"), the empty string after a
// success. On the server it is always empty.
func (q Resource0[T]) Failed() string { return "" }

// Pending reports whether a request is under way. See Resource0.Pending.
func (q Resource1[A, T]) Pending() bool { return false }

// Failed returns why the last request failed. See Resource0.Failed.
func (q Resource1[A, T]) Failed() string { return "" }

// Pending reports whether a request is under way. See Resource0.Pending.
func (q Resource2[A, B, T]) Pending() bool { return false }

// Failed returns why the last request failed. See Resource0.Failed.
func (q Resource2[A, B, T]) Failed() string { return "" }

// Pending reports whether a request is under way. See Resource0.Pending.
func (q Resource3[A, B, C, T]) Pending() bool { return false }

// Failed returns why the last request failed. See Resource0.Failed.
func (q Resource3[A, B, C, T]) Failed() string { return "" }

// refreshResourceOnServer is the panic of a resource's Refresh outside the
// browser.
const refreshResourceOnServer = "ui: Refresh asks the server again for a resource in the browser, in a handler or an Effect function; in a procedure or a form's function, call cx.Refresh"

// Refresh asks the server again for every set of arguments of the resource
// the page shows. It runs in the browser only, in an event handler or an
// Effect function; on the server it panics: a procedure calls cx.Refresh.
func (q Resource0[T]) Refresh() { panic(refreshResourceOnServer) }

// Refresh asks the server again. See Resource0.Refresh.
func (q Resource1[A, T]) Refresh() { panic(refreshResourceOnServer) }

// Refresh asks the server again. See Resource0.Refresh.
func (q Resource2[A, B, T]) Refresh() { panic(refreshResourceOnServer) }

// Refresh asks the server again. See Resource0.Refresh.
func (q Resource3[A, B, C, T]) Refresh() { panic(refreshResourceOnServer) }

// registerResource records fn under name for the resource endpoint and
// returns the words of its options.
func registerResource(name string, fn any, opts []ResourceOption) []string {
	v := namedFunc("resource", name, fn)
	words, live, limit := resourceWords(name, opts)
	p := &proc{fn: v, params: checkedParams("resource", name, v), resource: true, limit: limit}
	if live != nil {
		p.live, p.audience = true, live.audience
	}
	addProc(resourceEndpoint.key, name, p)
	if live != nil && live.ms > 0 {
		reconnectBounds.Store(liveResourceKey(name), live.ms) // Reconnect's bound, written in the open frame
	}
	return words
}

// resourceWords returns the marker words of the options of resource name,
// debounce=MS for a Debounce, limit=MS for a TimeLimit (limitWord), then
// live for Live, its Live option, nil for none, and the TimeLimit's
// milliseconds (limitMillis). Every, an option given
// twice, or one made otherwise, panics.
func resourceWords(name string, opts []ResourceOption) (words []string, live *shardWord, limit int64) {
	var debounce *shardWord
	var limits []LimitOption
	for _, o := range opts {
		if l, ok := o.(LimitOption); ok {
			limits = append(limits, l)
			continue
		}
		s, _ := o.(shardWord)
		var slot **shardWord
		switch s.word {
		case "debounce":
			slot = &debounce
		case liveWord:
			slot = &live
		case "every":
			panic(fmt.Sprintf("ui: resource %q: ui.Every belongs to shards; a live resource (ui.Live) is refreshed by ui.Invalidate", name))
		default:
			panic(fmt.Sprintf("ui: resource %q: an option not made by ui.Debounce, ui.Live or ui.TimeLimit", name))
		}
		if *slot != nil {
			panic(fmt.Sprintf("ui: resource %q: the option %s is given twice", name, s.word))
		}
		*slot = &s
	}
	if debounce != nil {
		words = append(words, "debounce="+strconv.FormatInt(debounce.ms, 10))
	}
	limit = limitMillis("resource", name, limits)
	words = append(words, limitWord(limit)...)
	if live != nil {
		words = append(words, liveWord)
	}
	return words, live, limit
}

// lookupResource returns the resource name, or nil when there is none.
func lookupResource(name string) *proc {
	if p := lookupEntry(name); p != nil && p.resource {
		return p
	}
	return nil
}

func init() {
	render.ResourceOf = func(c any) (string, []string, bool) {
		q, ok := c.(resourceCapture)
		if !ok {
			return "", nil, false
		}
		name, words := q.resourceOf()
		return name, words, true
	}
}

// resourceCapture is implemented by every resource value, so that the
// payload writer recognizes a resource among the captures whatever its type
// parameters, with its name and the words of its options.
type resourceCapture interface {
	resourceOf() (name string, words []string)
}

func (q Resource0[T]) resourceOf() (string, []string)          { return q.name, q.words }
func (q Resource1[A, T]) resourceOf() (string, []string)       { return q.name, q.words }
func (q Resource2[A, B, T]) resourceOf() (string, []string)    { return q.name, q.words }
func (q Resource3[A, B, C, T]) resourceOf() (string, []string) { return q.name, q.words }

// Every resource value is Refreshable, so cx.Refresh takes it.
func (q Resource0[T]) refreshName() (string, string)          { return resourceEndpoint.key, q.name }
func (q Resource1[A, T]) refreshName() (string, string)       { return resourceEndpoint.key, q.name }
func (q Resource2[A, B, T]) refreshName() (string, string)    { return resourceEndpoint.key, q.name }
func (q Resource3[A, B, C, T]) refreshName() (string, string) { return resourceEndpoint.key, q.name }
