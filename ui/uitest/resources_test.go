package uitest

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed"
)

// names returns the names of list, in its order.
func names(list []ResourceInfo) []string {
	var out []string
	for _, r := range list {
		out = append(out, r.Name)
	}
	return out
}

// The list holds exactly the resources of the client's tree, sorted, with
// their argument types and whether they are live.
func TestResourcesListTheTree(t *testing.T) {
	list := New(t, fixture.App()).Resources()
	want := []string{"data.posts", "data.where", "fixture.mine", "fixture.posts", "fixture.visits", "guarded.secret", "guarded.tally", "share.files"}
	if got := names(list); !slices.Equal(got, want) {
		t.Fatalf("resources %q, want %q", got, want)
	}
	byName := map[string]ResourceInfo{}
	for _, r := range list {
		byName[r.Name] = r
	}
	if got := byName["fixture.posts"].Args; !slices.Equal(got, []string{"int"}) {
		t.Errorf("fixture.posts args %q", got)
	}
	if got := byName["data.where"].Args; len(got) != 0 {
		t.Errorf("data.where args %q", got)
	}
	if got := byName["share.files"].ZeroArgs(); len(got) != 1 || got[0] != "" {
		t.Errorf("share.files zero args %v", got)
	}
	for name, live := range map[string]bool{"fixture.visits": true, "guarded.tally": true, "fixture.mine": true, "fixture.posts": false} {
		if byName[name].Live != live {
			t.Errorf("%s live %t", name, !live)
		}
	}
}

// A resource of a guarded directory refuses the anonymous request; an open
// one answers, and so does the guarded one for a visitor the guard admits.
func TestResourceByNameAnonymous(t *testing.T) {
	c := New(t, fixture.App())
	if a := c.ResourceByName("guarded.secret"); a.Status != http.StatusForbidden {
		t.Errorf("guarded.secret anonymous: %d %q", a.Status, a.Body)
	}
	if a := c.ResourceByName("guarded.tally"); a.Status != http.StatusForbidden {
		t.Errorf("guarded.tally anonymous: %d %q", a.Status, a.Body)
	}
	if a := c.ResourceByName("data.where"); a.Status != http.StatusOK || Value[string](a) == "" {
		t.Errorf("data.where anonymous: %d %q", a.Status, a.Body)
	}
	c.SetCookie("member", "1")
	if a := c.ResourceByName("guarded.secret"); a.Status != http.StatusOK || Value[string](a) != "the members' secret" {
		t.Errorf("guarded.secret as a member: %d %q", a.Status, a.Body)
	}
}

// Given arguments are those Resource sends; the zero arguments of every
// resource make the request the guide's test sends.
func TestResourceByNameArguments(t *testing.T) {
	c := New(t, fixture.App())
	if got, want := Value[[]fixture.PostRow](c.ResourceByName("fixture.posts", 1)), Value[[]fixture.PostRow](c.Resource(fixture.Posts, 1)); !reflect.DeepEqual(got, want) || len(got) != 2 {
		t.Errorf("by name %v, by handle %v", got, want)
	}
	if a := c.ResourceByName("fixture.posts", 0); a.Status != http.StatusNotFound {
		t.Errorf("fixture.posts 0: %d", a.Status)
	}
	for _, r := range c.Resources() {
		if a := c.ResourceByName(r.Name, r.ZeroArgs()...); a.Status == 0 {
			t.Errorf("%s: no answer", r.Name)
		}
	}
}

// A name no tree of the handler serves fails the test, as the other
// helpers' misuse does, and so does a wrong argument count.
func TestResourceByNameMisuse(t *testing.T) {
	mustFail(t, func(ft testing.TB) { New(t, fixture.App()).With(ft).ResourceByName("nothing.here") }, `serves no resource "nothing.here"`)
	mustFail(t, func(ft testing.TB) { New(t, fixture.App()).With(ft).ResourceByName("slashed.notes") }, `serves no resource "slashed.notes"`)
	mustFail(t, func(ft testing.TB) { New(t, fixture.App()).With(ft).ResourceByName("fixture.posts") }, "takes 1 argument, got 0")
}

// Two trees in one test binary: each client lists its own tree's resources
// and reaches none of the other's.
func TestResourcesTwoTrees(t *testing.T) {
	fix, sl := New(t, fixture.App()), New(t, slashed.Handler())
	slashedWant := []string{"slashed.detail", "slashed.notes", "slashed.secret", "slashed.where"}
	if got := names(sl.Resources()); !slices.Equal(got, slashedWant) {
		t.Errorf("slashed resources %q, want %q", got, slashedWant)
	}
	for _, name := range names(fix.Resources()) {
		if slices.Contains(slashedWant, name) {
			t.Errorf("the fixture lists %s", name)
		}
	}
	if a := sl.ResourceByName("slashed.secret"); a.Status != http.StatusForbidden {
		t.Errorf("slashed.secret anonymous: %d %q", a.Status, a.Body)
	}
	if a := sl.ResourceByName("slashed.notes"); a.Status != http.StatusOK {
		t.Errorf("slashed.notes anonymous: %d %q", a.Status, a.Body)
	}
}
