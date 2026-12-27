package uitest

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Answer is what the handler answered a client's request: the status, the
// headers and the body as the handler wrote them. Its methods and Value,
// Frames and Embedded read it; a failure reports to the t of the client
// that made the request.
type Answer struct {
	Status int
	Header http.Header
	Body   string

	t testing.TB
	// method and target are the request's method and request target (path
	// and query) of an answer a client served, which Follow reads; "" for
	// an answer of no request of its own.
	method, target string
	// derived: the answer stands for a part of another (Item, Carried,
	// Rendered, a read of a frame document), whose headers it may have;
	// false for a whole answer, a client's or one built by hand.
	derived bool
	// typ is the registered type of the result of a call or a resource
	// read, or of a stream's values, nil for an answer of Do.
	typ reflect.Type
	// cut: StreamFirst cancelled the stream after its values.
	cut bool
	// plain: the client is on a plain HTTP page outside the local machine;
	// local: on the local machine (NewPlain).
	plain, local bool
	// item is the [TYPE, VALUE] of a resource's answer (Resource,
	// ResourceByName, Item, Carried), which Value reads; nil for any other
	// answer.
	item []byte
	// sent are the sets of ShowingResources the request carried, which
	// Carried finds the answer's items by.
	sent []readKey
	// items are the items of a page data answer (PageData) or of a frame
	// document (ViewNavigate, PrefetchView), which Item returns.
	items []*Answer
}

// part returns an answer that stands for a part of a (derived), of the
// same client: it reports to a's t.
func (a *Answer) part(status int, h http.Header, body string) *Answer {
	return &Answer{Status: status, Header: h, Body: body, t: a.t, derived: true, plain: a.plain, local: a.local}
}

// Event is an application event an answer carries: its name and its
// detail, "" when it has none.
type Event struct{ Name, Detail string }

// Clean returns Body without what the framework owns: the marker comments
// and the data-ts- attributes that carry the token of the answer's render
// (every one when it has no token, as a page whose runtime script elements
// announce different tokens has none), every attribute named data-templstack
// or starting with data-templstack-, author written ones included, the
// runtime's script element (in the runtime directory or at the plain path)
// and recover.js's, the preload links of ui.Scripts, whose URLs name the framework's version,
// and the stylesheet's link element. Nothing else changes, so an assertion
// on exact markup depends on nothing of the framework, across upgrades too. A marker attribute without the
// token, such as one in visitor data, stays, as the browser ignores it; of
// an answer that has no token it goes too, planted or not.
//
// The signal table is one of the marker comments: it holds the values the
// page's expressions capture and the results the page carries for the
// browser (Embedded), which a visitor reads in the page's source. A test
// that a value does not reach a visitor asserts on Body, never on Clean.
func (a *Answer) Clean() string {
	a.t.Helper()
	return render.StripFramework(a.Body, link.ReadToken(a.Header, a.Body))
}

// Redirect returns where the answer redirects: the Location of a 3xx, the
// destination of the runtime's 204 redirect answer (a procedure call, a
// resource read, a shard, a stream, Navigate, a page data request, a view
// navigation or a submission in place), else "".
func (a *Answer) Redirect() string {
	a.t.Helper()
	return link.ReadRedirect(a.Status, a.Header)
}

// Refreshes reports whether the answer asks the browser to render the
// shard declared as item again, or to read the resource declared as item
// again, as cx.Refresh does.
func (a *Answer) Refreshes(item any) bool {
	a.t.Helper()
	if name, _, ok := render.ResourceOf(item); ok {
		return name != "" && slices.Contains(link.ReadResources(a.Header), name)
	}
	return slices.Contains(link.ReadRefresh(a.Header), shardName(a.t, "uitest.Refreshes", item))
}

// RefreshesPage reports whether the answer asks the browser to refresh the
// page on screen, as cx.RefreshPage does.
func (a *Answer) RefreshesPage() bool {
	a.t.Helper()
	return link.ReadRefreshPage(a.Header)
}

// Emitted returns the events the answer carries, as cx.Emit emitted them,
// in order; none when it carries none.
func (a *Answer) Emitted() []Event {
	a.t.Helper()
	pairs, err := link.ReadEmits(a.Header)
	if err != nil {
		a.t.Fatalf("uitest.Emitted: %v", err)
	}
	var events []Event
	for _, p := range pairs {
		events = append(events, Event{Name: p[0], Detail: p[1]})
	}
	return events
}

// Value returns the result of the procedure call or resource read
// (Resource) that a is the answer to, as a value of type R. It fails the
// test when a is not a 200 result, such as a redirect or a failure, or when
// the result type is not R. For an answer of Do, which names no procedure,
// R is checked only as far as the wire tells: a named type reads as its
// underlying type.
func Value[R any](a *Answer) R {
	a.t.Helper()
	want := reflect.TypeFor[R]()
	body := []byte(a.Body)
	if a.item != nil {
		body = a.item
	}
	v, err := link.ReadResult(a.Status, a.Header, body, want)
	if err == nil && a.typ != nil && a.typ != want {
		err = fmt.Errorf("the result is of type %s, not %s", a.typ, want)
	}
	if err != nil {
		a.t.Fatalf("uitest.Value: %v", err)
	}
	return v.Interface().(R)
}

// shardName returns the name of the declared shard, and fails the test,
// naming helper, for any other value.
func shardName(t testing.TB, helper string, shard any) string {
	t.Helper()
	name, ok := render.ShardOf(shard)
	if !ok || name == "" {
		t.Fatalf("%s: %T is no declared shard", helper, shard)
	}
	return name
}
