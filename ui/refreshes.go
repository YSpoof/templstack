package ui

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
)

// ProcOption changes a procedure created by NewProc0 to NewProc3: a
// CallPolicy, or Refreshes.
type ProcOption interface{ procOption() }

func (CallPolicy) procOption() {}

// FormOption changes a form created by NewForm: UploadLimit, Direct,
// Sensitive or Refreshes.
type FormOption interface{ formOption() }

// maxRiders is how many shard instances one call or submission may carry
// (browser/testdata/procedures.json, singleFlight).
const maxRiders = 16

// RefreshOption is what Refreshes returns: an option of a procedure and of
// a form.
type RefreshOption struct{ shards []Shard }

func (RefreshOption) procOption() {}
func (RefreshOption) formOption() {}

// Refreshes declares the shards whose render the answer of a procedure or
// form may carry: when its function calls cx.Refresh for one of them, the
// answer holds the new content of each instance of it the page shows,
// instead of the browser asking for each afterwards. One round trip
// instead of two. The browser sends the requests of those instances with
// the call, or with a submission in place, so the shard renders as its own
// request would; it renders inline only when the shard's middleware ran
// for the mutation's request (a page could place it there), else the
// browser asks for it as before. A shard the function does not name with
// cx.Refresh renders nothing.
//
// A shard assigned in an init function (one whose component calls the
// procedure, and so refers to itself) is passed by address:
// ui.Refreshes(&list). Refreshes with no shard, a shard named twice, a
// second Refreshes in one declaration and a shard not created yet panic,
// naming the procedure or form; a shard passed by address is read when the
// declaration is first used, and panics there when it is still not
// created.
func Refreshes(shards ...Shard) RefreshOption {
	return RefreshOption{shards: slices.Clone(shards)}
}

// declaredShards returns the names of the shards the declaration kind
// ("procedure" or "form") name declares through opts, read once at first
// use (a shard passed by address may be assigned in init), or a function
// returning nil without Refreshes. It panics as Refreshes says; without a
// shard passed by address, at once.
func declaredShards(kind, name string, opts []RefreshOption) func() []string {
	switch {
	case len(opts) == 0:
		return func() []string { return nil }
	case len(opts) > 1:
		panic(fmt.Sprintf("ui: %s %q: ui.Refreshes is given %d times; give it once with every shard", kind, name, len(opts)))
	case len(opts[0].shards) == 0:
		panic(fmt.Sprintf("ui: %s %q: ui.Refreshes names no shard", kind, name))
	}
	shards := opts[0].shards
	names := sync.OnceValue(func() []string {
		out := make([]string, 0, len(shards))
		for _, s := range shards {
			n := ""
			if v := reflect.ValueOf(s); v.IsValid() && (v.Kind() != reflect.Pointer || !v.IsNil()) {
				n = s.shardName()
			}
			if n == "" {
				panic(fmt.Sprintf("ui: %s %q: ui.Refreshes got a shard that is not created yet; a shard assigned in init (one that refers to itself) is passed by address: ui.Refreshes(&list)", kind, name))
			}
			if slices.Contains(out, n) {
				panic(fmt.Sprintf("ui: %s %q: ui.Refreshes names shard %q twice", kind, name, n))
			}
			out = append(out, n)
		}
		return out
	})
	if !slices.ContainsFunc(shards, func(s Shard) bool { return reflect.ValueOf(s).Kind() == reflect.Pointer }) {
		names()
	}
	return names
}
