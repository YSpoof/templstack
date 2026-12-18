package uitest

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/args"
)

// A handler that reaches no route tree has no resources to list: the test
// fails with the message of Resources, whichever helper asked.
func TestResourcesNoRouteTree(t *testing.T) {
	plain := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { rw.WriteHeader(http.StatusNoContent) })
	mustFail(t, func(ft testing.TB) { New(ft, plain).Resources() }, "uitest.Resources", "the client's handler reaches no route tree at /")
	mustFail(t, func(ft testing.TB) { New(ft, plain).ResourceByName("fixture.posts", 1) }, "uitest.Resources", "reaches no route tree")
}

// The resources of internal/args take a slice, a struct, a bool and a
// float: their argument types are listed as Go writes them, ZeroArgs gives
// each zero value, and ResourceByName sends both those and given values.
func TestResourcesOfOtherArgumentTypes(t *testing.T) {
	c := New(t, args.Handler())
	list := c.Resources()
	if got, want := names(list), []string{"args.flag", "args.scale", "args.sum", "args.where"}; !slices.Equal(got, want) {
		t.Fatalf("resources %q, want %q", got, want)
	}
	byName := map[string]ResourceInfo{}
	for _, r := range list {
		byName[r.Name] = r
	}
	for name, want := range map[string]struct {
		args []string
		zero []any
	}{
		"args.sum":   {[]string{"[]int"}, []any{[]int(nil)}},
		"args.where": {[]string{"args.Point"}, []any{args.Point{}}},
		"args.flag":  {[]string{"bool"}, []any{false}},
		"args.scale": {[]string{"float64"}, []any{0.0}},
	} {
		if got := byName[name].Args; !slices.Equal(got, want.args) {
			t.Errorf("%s args %q, want %q", name, got, want.args)
		}
		if got := byName[name].ZeroArgs(); !reflect.DeepEqual(got, want.zero) {
			t.Errorf("%s zero args %#v, want %#v", name, got, want.zero)
		}
	}
	// The zero arguments of every resource make a request it answers.
	for _, r := range list {
		if a := c.ResourceByName(r.Name, r.ZeroArgs()...); a.Status != http.StatusOK {
			t.Errorf("%s with its zero arguments: %d %q", r.Name, a.Status, a.Body)
		}
	}
	if got := Value[int](c.ResourceByName("args.sum", []int{1, 2, 3})); got != 6 {
		t.Errorf("args.sum: %d", got)
	}
	if got := Value[string](c.ResourceByName("args.where", args.Point{X: 3, Y: 4})); got != "3,4" {
		t.Errorf("args.where: %q", got)
	}
	if got := Value[string](c.ResourceByName("args.flag", true)); got != "flag true" {
		t.Errorf("args.flag: %q", got)
	}
	if got := Value[float64](c.ResourceByName("args.scale", 1.5)); got != 3 {
		t.Errorf("args.scale: %v", got)
	}
	// An argument of another type is refused as Call refuses it.
	mustFail(t, func(ft testing.TB) { New(t, args.Handler()).With(ft).ResourceByName("args.flag", "yes") }, "uitest.ResourceByName", "string")
}
