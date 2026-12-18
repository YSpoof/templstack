# Testing guards

For someone who has read `docs/testing.md` and `docs/middleware.md`. A guard
is a directory's middleware or the check inside a function: this page tests
the middleware through the client, one at a time or all the resources at once,
and the check inside a function behind the guards that would answer first.

## Every resource refuses an anonymous visitor

`c.Resources()` lists the resources the client's handler serves (those its
route tree owns), sorted by name, each a `uitest.ResourceInfo`: `Name`, `Args`
(the Go type of each argument, as text), `Live` and `ZeroArgs()`.
`c.ResourceByName(name, args...)` reads one as `c.Resource` does. Procedures,
shards, forms and streams are other endpoints and are not listed.

```go
func TestResourcesRefuseAnonymous(t *testing.T) {
	c := uitest.New(t, Handler()) // no cookie: an anonymous visitor
	// the resources meant for everyone:
	open := map[string]bool{"data.where": true, "fixture.mine": true, "fixture.visits": true}
	for _, r := range c.Resources() {
		a := c.ResourceByName(r.Name, r.ZeroArgs()...)
		if !open[r.Name] && a.Status == http.StatusOK {
			t.Errorf("%s (%v) answers an anonymous visitor", r.Name, r.Args)
		}
	}
}
```

It proves that a guard in the package's middleware refuses the visitor: the
middleware runs before the arguments are read, so zero values are as good as
any. It does not prove the check inside the function: that runs after
decoding, on zero values, and an answer other than 200 may come from the
function failing for them (`cx.Fail(404)` for page 0) rather than from the rule.
Test those resources with arguments of a real record, by handle, past the
guards (Testing the check inside the function).
`ResourceByName` fails the test for a name the handler does not serve.
`Resources()`, and `ResourceByName` through it, finds the route tree with a
probe request sent through the client's handler without the client's cookies
or headers: a wrapper around `Handler()` that answers that request itself,
such as one that refuses anonymous requests with 401, hides the tree, and the
test fails with `uitest.Resources: the client's handler reaches no route tree
at /`; list and read by name on a client of the bare `Handler()`, and send the
requests through the full handler by handle (`c.Resource(handle, args...)`).

## Testing the check inside the function

A declaration behind a guarded directory checks twice: the directory's
middleware, and the check inside its function, on the visitor's arguments.
With the plain client the guard answers first for every visitor the
function's check would refuse. `c.PastGuards(stand)` returns a copy of `c`
whose requests run behind `stand` wherever they would run behind a directory's
middleware: a stand-in the test writes, which puts in the context what the
real guard puts there for the viewer under test, and refuses nobody. Every
helper then reaches the function, and the answer is the function's own.

```go
func TestOwnerOnly(t *testing.T) {
	as := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r.WithContext(owned.WithViewer(r.Context(), name)))
			})
		}
	}
	c := uitest.New(t, owned.Handler())
	if a := c.PastGuards(as("bob")).Call(owned.Rename, "new"); a.Status != http.StatusNotFound {
		t.Errorf("bob renames: %d", a.Status) // the function's cx.Fail(404)
	}
	if a := c.PastGuards(as("ann")).Resource(owned.Note); a.Status != http.StatusOK {
		t.Errorf("ann, the owner: %d", a.Status)
	}
}
```

The stand-in counts as the chain that ran, so a page past the guards places
the shards and reads the resources of its directory. Everything else stays
real: the origin and token checks (`From` of the copy is still refused 403),
decoding, bounds, the endpoint's request. A client `With` or `From` makes of
the copy is past the guards too; `c` is not. The stand-in travels in the
context of the client's requests: no request from the network can carry it.

A passing test proves that the function's own check refuses that viewer, or
answers for it. It does not prove that the real guard and the function agree
on who the viewer is: what `stand` puts in the context is the test's claim.
Test the guard with the plain client.

## Testing one middleware

`c.PastGuards(mw)` runs one directory's middleware alone, in place of every
chain, on a real request of each kind to a page of its directory, where the
`ui` helpers of a served request work. A closure around `next` records what it
handed on; here `membership` (example_test.go) refuses an anonymous visitor
with `ui.ErrorPage(w, r, 404)` and answers a view navigation with the page.

```go
func TestMembership(t *testing.T) {
	ui.ServerNavigation(false) // view navigations are off by default
	t.Cleanup(func() { ui.ServerNavigation(true) })
	var handed *http.Request // the request membership handed on
	c := uitest.New(t, owned.Handler()).PastGuards(func(next http.Handler) http.Handler {
		return membership(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handed = r; next.ServeHTTP(w, r) }))
	})
	if a := c.Get("/note"); a.Status != http.StatusNotFound || handed != nil {
		t.Errorf("anonymous: %d", a.Status)
	}
	c.SetCookie("user", "ann")
	if a := c.Get("/"); a.Status != http.StatusOK || handed == nil || owned.Viewer(handed.Context()) != "ann" {
		t.Errorf("a document load: %d", a.Status)
	}
	if a := c.ViewNavigate(c.Get("/"), "/note", uitest.Read(owned.Note)); a.Viewed() {
		t.Error("a view navigation got the frame document, not the whole page")
	}
}
```

This proves what the middleware answers and hands on; its `ui.ErrorPage` is
the innermost guarded directory's page. It does not prove its place in the real
chain, which it replaces whole: stand `first(mw(next))` for an outer one's
context values. A client none of whose requests runs behind a chain fails.
With a middleware at the tree's root every route runs behind a chain, so the
stand-in always runs and that check never fires: it protects a tree with
routes behind no middleware.
