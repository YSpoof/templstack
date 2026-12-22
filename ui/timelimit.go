package ui

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// LimitOption is what TimeLimit returns: an option of a procedure, a
// form, a resource and a shard.
type LimitOption struct{ d time.Duration }

func (LimitOption) procOption()     {}
func (LimitOption) formOption()     {}
func (LimitOption) resourceOption() {}
func (LimitOption) shardOption()    {}

// maxTimeLimit is the longest limit the browser's timer holds: 2^31-1
// milliseconds, about 24.8 days.
const maxTimeLimit = (1<<31 - 1) * time.Millisecond

// TimeLimit sets the time the browser waits for the answer of a request,
// given where the request's target is declared: a procedure (NewProc0 to
// NewProc3), a form (NewForm), a resource (NewResource0 to NewResource3)
// or a shard (NewShard0 to NewShard3):
//
//	var export = ui.NewProc1("x.export", exportFn, ui.TimeLimit(3*time.Minute))
//
// Without it a request waits 30 seconds, from the moment it is sent until
// its answer is read whole: a call waiting in a Queue takes none of it; a
// shard's includes its resends and the code its answer names; a form's
// sets the wait for the answer once the body is sent, while a body with
// files may also go 60 seconds without upload progress. Past it the
// browser aborts the request, which cancels its cx.Context(), and the
// request fails with the reason "timeout", never sent again; the server
// may still run it to its end. TimeLimit(NoLimit) lifts the limit;
// NoLimit is an untyped -1, so TimeLimit(-1 * time.Nanosecond) is the same
// value. The limit travels in whole milliseconds, rounded down: a duration
// from 1ms to about 24.8 days (2^31-1 ms), other than NoLimit, and a
// second TimeLimit in one declaration panic, naming it. The server
// enforces nothing: see docs/timelimits.md.
func TimeLimit(d time.Duration) LimitOption { return LimitOption{d} }

// millis returns the limit as it travels (limitAsSent), naming the
// declaration kind name on one out of range.
func (o LimitOption) millis(kind, name string) int64 {
	return limitAsSent(o.d, kind, name, fmt.Sprintf("ui.TimeLimit(%v)", o.d))
}

// limitAsSent returns the limit d as it travels, in whole milliseconds, -1
// for NoLimit, and panics on one out of range, naming the declaration kind
// name and what gave d.
func limitAsSent(d time.Duration, kind, name, what string) int64 {
	switch {
	case d == NoLimit:
		return -1
	case d < time.Millisecond || d > maxTimeLimit:
		panic(fmt.Sprintf("ui: %s %q: %s is out of range: give from 1ms to %v, or ui.NoLimit for no limit", kind, name, what, maxTimeLimit))
	}
	return d.Milliseconds()
}

// limitMillis returns the milliseconds of the TimeLimit among the options
// of the declaration kind name, 0 for none (the browser's default), and
// panics on more than one or one out of range.
func limitMillis(kind, name string, limits []LimitOption) int64 {
	switch len(limits) {
	case 0:
		return 0
	case 1:
		return limits[0].millis(kind, name)
	}
	panic(fmt.Sprintf("ui: %s %q is declared with %d ui.TimeLimit; give at most one", kind, name, len(limits)))
}

// limitsAmong returns the TimeLimit options among opts.
func limitsAmong[O any](opts []O) []LimitOption {
	var limits []LimitOption
	for _, o := range opts {
		if l, ok := any(o).(LimitOption); ok {
			limits = append(limits, l)
		}
	}
	return limits
}

// limitWord returns the marker word of a limit of ms milliseconds as
// limitMillis returns it: limit=MS with 0 for NoLimit (render.WireLimit),
// none for the default.
func limitWord(ms int64) []string {
	if ms == 0 {
		return nil
	}
	return []string{"limit=" + strconv.FormatInt(render.WireLimit(ms), 10)}
}

// declaredLimits returns the time limits the declarations of this process
// name, as ui/uitest DeclaredTimeLimits lists them: procedures, forms,
// resources and shards declared with TimeLimit, and the hook limits of
// forms (DirectUpload's HookLimit) as the kind "upload", by kind, then
// name; a stream takes none.
func declaredLimits() []link.DeclaredLimit {
	var list []link.DeclaredLimit
	add := func(kind, name string, ms int64) {
		switch {
		case ms == 0:
		case ms < 0:
			list = append(list, link.DeclaredLimit{Kind: kind, Name: name, Limit: NoLimit})
		default:
			list = append(list, link.DeclaredLimit{Kind: kind, Name: name, Limit: time.Duration(ms) * time.Millisecond})
		}
	}
	procs.RLock()
	for name, p := range procs.byName {
		switch {
		case p.stream != nil:
		case p.resource:
			add("resource", name, p.limit)
		default:
			add("procedure", name, p.limit)
		}
	}
	procs.RUnlock()
	forms.RLock()
	for name, f := range forms.byName {
		add("form", name, f.timeLimit)
		add("upload", name, f.hookLimit)
	}
	forms.RUnlock()
	shards.RLock()
	for name, s := range shards.byName {
		add("shard", name, s.limit)
	}
	shards.RUnlock()
	slices.SortFunc(list, func(a, b link.DeclaredLimit) int {
		return cmp.Or(strings.Compare(a.Kind, b.Kind), strings.Compare(a.Name, b.Name))
	})
	return list
}

func init() {
	link.DeclaredLimits = declaredLimits
	render.ProcTimeLimit = func(name string) int64 {
		if p := lookupProc(name); p != nil {
			return p.limit
		}
		return 0
	}
	render.FormTimeLimit = func(name string) int64 {
		if f := lookupForm(name); f != nil {
			return f.timeLimit
		}
		return 0
	}
	render.FormHookLimit = func(name string) int64 {
		if f := lookupForm(name); f != nil {
			return f.hookLimit
		}
		return 0
	}
}
