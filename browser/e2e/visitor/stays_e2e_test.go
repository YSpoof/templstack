//go:build e2e

package visitor

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
)

// The reads of a page of ann's are served once the browser is bob's: its
// live and its polling shard show bob, and each of their answers marks the
// page, which nobody touches.
func TestVisitorReadMarks(t *testing.T) {
	one, two, from := twoWindows(t)
	tag := one.tag()
	two.clickThrough("#signOut", "nobody")
	two.clickThrough("#bob", "bob")
	one.waitFor(shows("bob") + ` && ` + text("#polled", "bob"))
	one.waitFor(marked)
	for _, shard := range []string{"/visitor.who", "/visitor.polled"} {
		one.awaitThat(from, shard+" told changed", func(r request) bool {
			return strings.Contains(r.line, shard) && r.status == 200 && r.word == "changed" && r.tag == tag
		})
	}
	one.stayed(from, nil, nil)
	one.waitFor(marked)
}

// A page of nobody whose form signs in and stays takes the tag its answer
// gives: the next act names it, and works.
func TestVisitorSignInStays(t *testing.T) {
	one := open(t).window("/?window=1", "nobody")
	from := one.watch()
	one.click("#annHere")
	in := one.await(from, "_form=visitor.signInHere")
	if in.status != 204 || in.tag != "" || in.given == "" {
		t.Errorf("the sign-in: %+v, want 204, asked by a page of nobody, and a tag given", in)
	}
	// Not the live shard: in the tab that signed in it keeps its content until
	// its generation moves (docs/liveshards.md, Audiences).
	one.waitFor(text("#polled", "ann"))
	if r := one.renames(t, "by the button", "bob's own"); r.tag != in.given {
		t.Errorf("the act after the sign-in names %q, want the tag given, %q", r.tag, in.given)
	}
	one.stayed(from, nil, nil)
	one.waitFor(unmarked)
}

// A page whose own procedure renews its session acts on.
func TestVisitorRenewedByAnAct(t *testing.T) {
	one, from := oneWindow(t)
	one.click("#renew")
	one.waitFor(text("#renewed", "renewed"))
	renewed := one.await(from, "/visitor.renew")
	if r := one.renames(t, "by the button", "bob's own"); renewed.given == "" || r.tag != renewed.given || r.tag == renewed.tag {
		t.Errorf("the act after the renewal names %q; the renewal was asked with %q and gave %q", r.tag, renewed.tag, renewed.given)
	}
	one.stayed(from, nil, nil)
	one.waitFor(unmarked)
}

// onPrefetch has the middleware do do with a page fetched ahead.
func onPrefetch(do func(context.Context)) func(*http.Request) {
	return func(r *http.Request) {
		if ui.IsPrefetch(r) {
			do(r.Context())
		}
	}
}

// A page acts on when middleware renews the session on a page fetched ahead,
// which is never shown.
func TestVisitorRenewedByAPrefetch(t *testing.T) {
	one, from := oneWindow(t)
	tag := one.tag()
	arrive(onPrefetch(renewed))
	one.point("#toSecond")
	ahead := one.await(from, "GET /second")
	if !ahead.prefetch || ahead.status != 200 || ahead.given == "" || ahead.givenFor != tag {
		t.Errorf("the page fetched ahead: %+v, want a prefetch, 200, a tag given for the page's, %q", ahead, tag)
	}
	one.settle()
	if r := one.renames(t, "by the button", "bob's own"); r.tag != ahead.given {
		t.Errorf("the act after the renewal names %q, want the tag given, %q", r.tag, ahead.given)
	}
	one.stayed(from, nil, []string{"GET /second 200 prefetch=true"})
	one.waitFor(unmarked)
}

// A renewal the application does not declare, StartSession for the same
// person, is another visitor's sign-in as far as the framework knows: the
// page's next poll locks it, until it is refreshed.
func TestVisitorRenewedUndeclared(t *testing.T) {
	one, from := oneWindow(t)
	one.enter("#name", "typed before")
	arrive(onPrefetch(func(ctx context.Context) { start(ctx, "ann") }))
	one.point("#toSecond")
	if ahead := one.await(from, "GET /second"); ahead.given != "" || ahead.givenFor != "" {
		t.Errorf("the page fetched ahead: %+v, want no tag told", ahead)
	}
	one.lockedBy(from, "visitor.polled")
	one.notSent(t, byProcedure)
	one.stayed(from, nil, []string{"GET /second 200 prefetch=true"})
	one.waitFor(value("#name", "typed before") + ` && ` + marked)
	arrive(nil)
	one.refreshed(t, "ann", "by the button", "bob's own")
}

// The same person signed in again in another window has another session: the
// page left open is locked by its next poll until the visitor refreshes it,
// and the refreshed page, of another tag, takes over nothing typed.
func TestVisitorSignedInAgain(t *testing.T) {
	one, two, from := twoWindows(t)
	one.enter("#name", "typed before")
	// The refresh of a page of the same session keeps it.
	one.clickThrough("#refresh", "ann")
	one.waitFor(value("#name", "typed before"))

	again := one.log.len()
	two.clickThrough("#ann", "ann")
	one.lockedBy(again, "visitor.polled")
	one.notSent(t, byProcedure)
	one.waitFor(value("#name", "typed before"))
	one.stayed(from, []string{"refresh"}, []string{"GET /?window=1 200 prefetch=false"})

	one.refreshed(t, "ann", "by the button", "bob's own")
	one.stayed(from, []string{"refresh", "refresh"}, []string{"GET /?window=1 200 prefetch=false", "GET /?window=1 200 prefetch=false"})
	one.waitFor(unmarked)
}
