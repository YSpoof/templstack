package ui

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
)

// ProcOption changes a procedure created by NewProc0 to NewProc3: a
// CallPolicy, Refreshes or TimeLimit.
type ProcOption interface{ procOption() }

func (CallPolicy) procOption() {}

// FormOption changes a form created by NewForm: UploadLimit, Direct,
// Sensitive, Action, Refreshes or TimeLimit.
type FormOption interface{ formOption() }

// RefreshOption is what Refreshes returns: an option of a procedure and of
// a form.
type RefreshOption struct{ items []Refreshable }

func (RefreshOption) procOption() {}
func (RefreshOption) formOption() {}

// Refreshes declares the shards and resources whose new content the answer
// of a procedure or form may carry: when its function calls cx.Refresh for
// one of them, the answer holds the new content of each instance of a
// shard, and the new result of each set of arguments of a resource, that
// the page shows, instead of the browser asking for each afterwards. One
// round trip instead of two. The browser sends the requests of those shard
// instances, and those resource sets, with the call, or with a submission
// in place. A shard renders as its own request would, inline only when its
// middleware ran for the mutation's request (a page could place it there),
// else the browser asks for it as before; a resource runs as its endpoint
// would run it for the visitor, behind its own middleware. One the
// function does not name with cx.Refresh comes back with nothing.
//
// A shard assigned in an init function (one whose component calls the
// procedure, and so refers to itself) is passed by address:
// ui.Refreshes(&list). Refreshes with nothing, an item named twice, a
// second Refreshes in one declaration and a shard or resource not created
// yet panic, naming the procedure or form; one passed by address is read
// when the declaration is first used, and panics there when it is still
// not created.
func Refreshes(items ...Refreshable) RefreshOption {
	return RefreshOption{items: slices.Clone(items)}
}

// declared is what a Refreshes declaration names: shard names and resource
// names, each in the order given, nil for none.
type declared struct{ shards, resources []string }

// declaredItems returns what the declaration kind ("procedure" or "form")
// name declares through opts, read once at first use (an item passed by
// address may be assigned in init), or a function returning nothing
// without Refreshes. It panics as Refreshes says; without an item passed
// by address, at once.
func declaredItems(kind, name string, opts []RefreshOption) func() declared {
	switch {
	case len(opts) == 0:
		return func() declared { return declared{} }
	case len(opts) > 1:
		panic(fmt.Sprintf("ui: %s %q: ui.Refreshes is given %d times; give it once with every shard and resource", kind, name, len(opts)))
	case len(opts[0].items) == 0:
		panic(fmt.Sprintf("ui: %s %q: ui.Refreshes names no shard or resource", kind, name))
	}
	items := opts[0].items
	read := sync.OnceValue(func() declared {
		var d declared
		for _, it := range items {
			what, list := "shard", &d.shards
			if _, ok := it.(resourceCapture); ok {
				what, list = "resource", &d.resources
			}
			n := ""
			if v := reflect.ValueOf(it); v.IsValid() && (v.Kind() != reflect.Pointer || !v.IsNil()) {
				_, n = it.refreshName()
			}
			switch {
			case n == "":
				panic(fmt.Sprintf("ui: %s %q: ui.Refreshes got a %s that is not created yet; one assigned in init (a shard that refers to itself) is passed by address: ui.Refreshes(&list)", kind, name, what))
			case slices.Contains(*list, n):
				panic(fmt.Sprintf("ui: %s %q: ui.Refreshes names %s %q twice", kind, name, what, n))
			}
			*list = append(*list, n)
		}
		return d
	})
	if !slices.ContainsFunc(items, func(it Refreshable) bool { return reflect.ValueOf(it).Kind() == reflect.Pointer }) {
		read()
	}
	return read
}
