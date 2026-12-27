package render

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// ID is the identity of a signal or derived value. The page knows it as N
// outside shards and the page region, as "INSTANCE:N" inside shard
// INSTANCE, and as "0:N" inside the page region (RegionInstance), where N
// counts the identities created in that scope. Key tells the identities of
// one render apart on the server, across scopes; it never reaches the page.
type ID struct {
	Key      int
	Instance string // "" outside shards and the page region
	N        int
}

// RegionInstance is the scope of the page region: the page component's
// output inside its layouts (ui.PageRegion). Its identities are "0:N" and
// the shards placed in it "0.1", "0.2", ..., so the layouts' identities
// never depend on the page, and a region shown in place of another never
// declares an identity of the layouts kept on screen.
const RegionInstance = "0"

// shardInstance reports whether instance names a shard's scope: neither
// the page's ("") nor the page region's.
func shardInstance(instance string) bool {
	return instance != "" && instance != RegionInstance
}

// InShard reports whether the identity was created inside a shard, also one
// placed in the page region.
func (id ID) InShard() bool { return shardInstance(id.Instance) }

// Wire returns the identity as the page writes it: a number outside shards,
// a string inside.
func (id ID) Wire() any {
	if id.Instance == "" {
		return id.N
	}
	return id.Text()
}

// Text returns the identity's text: "N" or "INSTANCE:N", the key of a shard
// request's signal values.
func (id ID) Text() string {
	if id.Instance == "" {
		return strconv.Itoa(id.N)
	}
	return id.Instance + ":" + strconv.Itoa(id.N)
}

func (id ID) String() string { return id.Text() }

// scope is where identities and shard instances are numbered: the page
// (instance ""), the page region (RegionInstance) or one shard instance.
type scope struct {
	rc       *Context // the render the scope belongs to
	instance string
	name     string // the shard's name, "" for the page
	// requested marks the instance a shard request renders again
	// (ShardScope), not a shard placed in it.
	requested bool
	parent    *scope // the enclosing shard's scope, nil outside shards
	ids       int    // identities created in the scope
	shards    int    // shards placed directly in the scope
	signals   int    // signals created in the scope and the shards in it
}

type scopeKey struct{}

// scopeIn returns the scope of rc that ctx is in: a shard's, or the page's.
func (rc *Context) scopeIn(ctx context.Context) *scope {
	if s, ok := ctx.Value(scopeKey{}).(*scope); ok && s.rc == rc {
		return s
	}
	return &rc.page
}

// InShard reports whether ctx is inside a shard of the render it carries:
// a shard placed in the page or its region, at any depth, or the instance a
// shard request renders again. Without a render context it is false.
func InShard(ctx context.Context) bool {
	rc := From(ctx)
	return rc != nil && shardInstance(rc.scopeIn(ctx).instance)
}

// EnterRegion returns ctx with the scope of the page region open: the
// identities and shards created in it are numbered apart from the
// layouts'. A render has one region scope: a layout that places its
// children twice numbers the second copy on from the first, so no identity
// repeats. ctx must not be inside a shard. Without a render context ctx is
// returned as it is.
func EnterRegion(ctx context.Context) (context.Context, error) {
	rc := From(ctx)
	if rc == nil {
		return ctx, nil
	}
	if shardInstance(rc.scopeIn(ctx).instance) {
		return nil, fmt.Errorf("a page region cannot be placed inside a shard")
	}
	if rc.region == nil {
		rc.region = &scope{rc: rc, instance: RegionInstance}
	}
	return context.WithValue(ctx, scopeKey{}, rc.region), nil
}

// NextID returns the render context in ctx and the identity of a new signal
// or derived value in the scope ctx is in. Without a render context it
// panics as Must does, naming caller.
func NextID(ctx context.Context, caller string) (*Context, ID) {
	rc := Must(ctx, caller)
	s := rc.scopeIn(ctx)
	id := ID{Key: rc.NextSignal(), Instance: s.instance, N: s.ids}
	s.ids++
	return rc, id
}

// MaxScopedSignals is how many signal values a shard request may carry:
// those of the instance's scope and of the shards nested in it, which the
// browser sends back with every request.
const MaxScopedSignals = 4096

// NextState is NextID for a signal holding a value of type t. Inside a
// shard it also makes sure that a shard request can carry the signal back,
// as every State of a shard travels, read by a marker or not: a type the
// codec cannot carry (no descriptor: int64, time.Time, a map, a pointer, an
// interface, a struct with an unexported, embedded or tagged field) could
// never keep its value, and a descriptor ValidValue would refuse, or more
// than MaxScopedSignals signals in the scope of an enclosing shard, would
// make every render again of that shard fail with 400. So it panics instead,
// naming the type or the instance and the limit, and the first render
// fails where the developer sees it. Signals outside shards have no limit.
func NextState(ctx context.Context, t reflect.Type) (*Context, ID) {
	rc, id := NextID(ctx, "rx.State")
	s := rc.scopeIn(ctx)
	if !shardInstance(s.instance) {
		return rc, id
	}
	d, err := Descriptor(t)
	if err == nil {
		err = checkDescriptor(d)
	}
	if err != nil {
		panic(fmt.Sprintf("rx.State: signal %s of type %s in shard instance %s: %v; a shard request sends this signal back and could not carry it", id, t, s.instance, err))
	}
	for ; s != nil; s = s.parent {
		if s.signals++; s.signals > MaxScopedSignals {
			panic(fmt.Sprintf("rx.State: shard instance %s creates more than %d signals, with the shards in it; a shard request sends them all back and could not carry them", s.instance, MaxScopedSignals))
		}
	}
	return rc, id
}

// InRegion runs render with the captures it makes counted as the page
// region's: a form captured only there is not one of the layouts'
// (FrameTable). Without a render context it runs render as it is.
func InRegion(ctx context.Context, render func() error) error {
	rc := From(ctx)
	if rc == nil {
		return render()
	}
	rc.regionDepth++
	defer func() { rc.regionDepth-- }()
	return render()
}

// KnownID returns the identity N of scope instance ("" for the page,
// RegionInstance for the page region) with a
// key of rc: the identity of a signal the browser sent, rebuilt for a
// render again.
func (rc *Context) KnownID(instance string, n int) ID {
	return ID{Key: rc.NextSignal(), Instance: instance, N: n}
}

// Limits of shard instances, as a shard request accepts them: at most
// maxShardDepth levels, at most maxShardsPerScope shards in one scope.
const (
	maxShardDepth     = 8
	maxShardsPerScope = 999999
)

// ErrShardNesting is the error EnterShard wraps when a shard would lie
// beyond the limits of shard instances.
var ErrShardNesting = fmt.Errorf("shards nest at most %d deep and at most %d in one place", maxShardDepth, maxShardsPerScope)

// ShardIn returns the name of the shard whose scope ctx is in, "" outside
// every shard, and whether it is the instance a shard request renders
// again rather than a shard placed in a render.
func ShardIn(ctx context.Context) (name string, requested bool) {
	rc := From(ctx)
	if rc == nil {
		return "", false
	}
	s := rc.scopeIn(ctx)
	return s.name, s.requested
}

// EnterShard places the shard name in the scope ctx is in: it returns ctx
// with the shard's own scope open and the shard's instance, "1", "2", ... in
// the page, "0.1", ... in the page region and "2.1", ... inside shard 2, by
// order of placement. The region's prefix is no level of nesting.
func EnterShard(ctx context.Context, name string) (context.Context, string, error) {
	rc := Must(ctx, "ui.Shard")
	parent := rc.scopeIn(ctx)
	parent.shards++
	instance := strconv.Itoa(parent.shards)
	if parent.instance != "" {
		instance = parent.instance + "." + instance
	}
	if parent.shards > maxShardsPerScope || strings.Count(strings.TrimPrefix(instance, RegionInstance+"."), ".") >= maxShardDepth {
		return nil, "", fmt.Errorf("shard instance %s: %w", instance, ErrShardNesting)
	}
	inner := &scope{rc: rc, instance: instance, name: name}
	if shardInstance(parent.instance) {
		inner.parent = parent
	}
	return context.WithValue(ctx, scopeKey{}, inner), instance, nil
}

// ShardScope returns ctx with the scope of instance of shard name open, for
// a render again of that instance alone: identities and nested instances
// then come out as they did on the page.
func ShardScope(ctx context.Context, instance, name string) context.Context {
	rc := Must(ctx, "ui")
	return context.WithValue(ctx, scopeKey{}, &scope{rc: rc, instance: instance, name: name, requested: true})
}

// Package ui reads shard parameters and rebuilds the signals a shard request
// sends through these functions, which package rx sets as it sets SignalOf.
var (
	// SignalType reports whether t is a signal type, and the type of its value.
	SignalType = func(t reflect.Type) (value reflect.Type, ok bool) { return nil, false }
	// DerivedType reports whether t is a derived value's type.
	DerivedType = func(t reflect.Type) bool { return false }
	// MakeSignal returns a signal of type t, a type SignalType accepts, of
	// the render rc with identity id, holding value.
	MakeSignal = func(t reflect.Type, rc *Context, id ID, value reflect.Value) reflect.Value {
		panic("render: MakeSignal is set by package rx")
	}
	// OwnerOf returns the render that created the signal, derived value or
	// element reference c, and nil for any other value.
	OwnerOf = func(c any) *Context { return nil }
)
