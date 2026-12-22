package ui

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// liveWord is the marker word of a live shard, live=GEN, and the word of a
// live resource's payload entry, live.
const liveWord = "live"

// LiveOption tunes a live shard or resource; Reconnect and Audience make
// one.
type LiveOption interface {
	liveOption()
}

// liveAudienceMax is the size of an audience at most, in bytes.
const liveAudienceMax = 256

// audience is the option Audience makes.
type audience struct {
	fn func(ctx context.Context) string
}

func (audience) liveOption() {}

// Audience scopes the frames of a live shard, a live resource or a server
// event: fn names whom a page belongs to (an account's id). It runs with
// the request's context after the item's middleware at each connect, and
// with the render's context each time a shard is placed or a render first
// reads a resource. "" means no audience: only Invalidate, or Emit,
// reaches that page.
//
// fn runs once per placement or read and once per name at each connect:
// keep it cheap, such as ui.Session and a lookup in the application's
// store. An audience over 256 bytes, or a panic, refuses the name at
// connect and fails the render at placement or read. A nil fn panics.
func Audience(fn func(ctx context.Context) string) LiveOption {
	if fn == nil {
		panic("ui.Audience: the function is nil")
	}
	return audience{fn}
}

// audienceOf returns the audience of a page for the request of ctx by fn,
// the function of a live shard's, a live resource's or an event's
// Audience: "" for a nil fn;
// an error when it is over liveAudienceMax bytes.
func audienceOf(ctx context.Context, fn func(ctx context.Context) string) (string, error) {
	if fn == nil {
		return "", nil
	}
	a := fn(ctx)
	if len(a) > liveAudienceMax {
		return "", fmt.Errorf("ui.Audience returned %d bytes, more than %d bytes", len(a), liveAudienceMax)
	}
	return a, nil
}

// The range of Reconnect's bound; reconnectMax is also the bound without
// it, the browser's (browser/live.js).
const (
	reconnectMin = time.Second
	reconnectMax = 30 * time.Second
)

// reconnect is the option Reconnect makes: the bound in milliseconds.
type reconnect int64

func (reconnect) liveOption() {}

// Reconnect bounds the wait of a page that lost its live connection: it
// tries again at least every d, so it shows the current state at most
// about d after the server answers again. The wait starts at 1 s and
// doubles up to d. A page that shows several live shards uses the smallest
// bound among them; without the option the bound is 30 s. d is rounded to
// milliseconds and must be from 1 s to 30 s.
//
// Every open page that shows the shard asks that often while the server is
// down: on a public site with many visitors, a low bound is load when it
// comes back.
func Reconnect(d time.Duration) LiveOption {
	d = d.Round(time.Millisecond)
	if d < reconnectMin || d > reconnectMax {
		panic(fmt.Sprintf("ui: Reconnect(%v): the bound must be from %v to %v", d, reconnectMin, reconnectMax))
	}
	return reconnect(d.Milliseconds())
}

// reconnectBounds holds the Reconnect bound of each live shard or resource
// that has one, by its key in the hub (liveResourceKey), in milliseconds.
var reconnectBounds sync.Map // string -> int64

// keptFrame returns the frame, kind, of a connection that kept the live
// shards and resources of keys, the hub's keys, and the server events
// events: its first frame, ["open", SHARDS, EVENTS, BOUND, ID], last its
// id, or the frame of its names changed in place, ["names", SHARDS, EVENTS,
// BOUND, TOKEN], last the update's token. BOUND is as reconnectBound says;
// RESOURCES follows last when withResources, the body listed some.
func keptFrame(kind string, keys, events []string, last string, withResources bool) []byte {
	shards, resources := splitKeys(keys)
	// A nil list would be null: the page reads arrays.
	fields := []any{kind, shards, append([]string{}, events...), reconnectBound(keys, events), last}
	if withResources {
		fields = append(fields, resources)
	}
	return liveFrame(fields...)
}

// reconnectBound returns the smallest Reconnect bound among the live
// shards and resources of keys, the hub's keys, and the server events
// events in milliseconds, else that of a page without one.
func reconnectBound(keys, events []string) int64 {
	bound := reconnectMax.Milliseconds()
	for _, key := range keys {
		if ms, ok := reconnectBounds.Load(key); ok && ms.(int64) < bound {
			bound = ms.(int64)
		}
	}
	for _, name := range events {
		if ev := lookupEvent(name); ev != nil && ev.ms != 0 && ev.ms < bound {
			bound = ev.ms
		}
	}
	return bound
}

// Live makes the shard live: a page that shows it and is visible holds one
// connection to the server, and Invalidate makes every such page render
// the shard again through an ordinary shard request, so middleware and
// rendering stay those of a shard request. Only the shard's name and a
// generation travel on the connection for it, never its content.
//
// Without Audience, every invalidation costs a render in every connected
// page that shows the shard, whatever visitor it is for: fit for content
// all visitors share, such as the progress of a job. Content of one
// visitor or account takes Audience and InvalidateFor. See
// docs/liveshards.md.
//
// Given to a resource (NewResource0 to NewResource3), Live makes every page
// that shows it ask again for the argument sets it shows, through the
// resource's endpoint, at each Invalidate: one request per page, data
// instead of HTML. See docs/resources.md.
func Live(options ...LiveOption) ShardOption {
	live := shardWord{word: liveWord}
	live.ms, live.audience = liveOptions("ui.Live", options)
	return live
}

// liveOptions returns the Reconnect bound of options in milliseconds, 0
// for none, and the function of its Audience, nil for none. It panics,
// naming caller, on a nil option or an option given twice.
func liveOptions(caller string, options []LiveOption) (ms int64, audienceFn func(ctx context.Context) string) {
	for _, o := range options {
		switch o := o.(type) {
		case nil:
			panic(caller + ": a nil option")
		case reconnect:
			if ms != 0 {
				panic(caller + ": the option Reconnect is given twice")
			}
			ms = int64(o)
		case audience:
			if audienceFn != nil {
				panic(caller + ": the option Audience is given twice")
			}
			audienceFn = o.fn
		}
	}
	return ms, audienceFn
}

// Invalidate tells every open page that shows it, a live shard or a live
// resource, that it is stale: each renders the shard again with an
// ordinary shard request, or asks again for the argument sets of the
// resource it shows with an ordinary resource request. It is safe from any
// goroutine, inside a request or not, and never waits for a connection. At
// most one frame per shard or resource is written every 100 ms; the last
// call is always followed by one. A shard or resource on the pages of any
// route tree is reached, whatever handler served the request that called
// it. A shard and a resource of one name are apart.
//
// One registered without Live is a mistake: Invalidate panics in
// development mode and in a test binary, naming it; otherwise it does
// nothing, logs an error once per name and tells the error hook (OnError)
// once, with kind "live", the name, status 0 and a nil request.
//
// Invalidate reaches every page whatever its audience (Audience), and every
// page that shows it asks again. A resource's function must not call it:
// any visitor may call a resource, 32 sets per request, and would make
// every page that shows it ask again; it cannot refuse the call, as it
// takes no context.
func Invalidate(it Refreshable) {
	t := liveTargetOf(it)
	if !t.live {
		misusedLive(t.kind, t.name, fmt.Sprintf("ui.Invalidate: %s %q is not live; register it with ui.Live", t.kind, t.name))
		return
	}
	hub.invalidate(t.key)
}

// InvalidateFor tells the open pages that show it, a live shard or a live
// resource, and whose audience is audience, that it is stale; others learn
// nothing. Same guarantees as Invalidate. Invalidate(it) still reaches
// every page, whatever its audience. A page of that audience hidden at the
// call asks again when it is shown.
//
// The rate rule holds per audience, beside the frames for everyone: at most
// one frame for an audience every 100 ms, the last call always followed by
// one; a busy audience delays no other. One without Audience, an empty
// audience or one over 256 bytes is a mistake, which fails as Invalidate of
// one that is not live does.
func InvalidateFor(it Refreshable, audience string) {
	t := liveTargetOf(it)
	switch {
	case !t.live:
		misusedLive(t.kind, t.name, fmt.Sprintf("ui.InvalidateFor: %s %q is not live; register it with ui.Live", t.kind, t.name))
	case t.audience == nil:
		misusedLive(t.kind, t.name, fmt.Sprintf("ui.InvalidateFor: %s %q has no audience; register it with ui.Live(ui.Audience(...))", t.kind, t.name))
	case audience == "":
		misusedLive(t.kind, t.name, fmt.Sprintf("ui.InvalidateFor: the audience for %s %q is empty; ui.Invalidate reaches every page", t.kind, t.name))
	case len(audience) > liveAudienceMax:
		misusedLive(t.kind, t.name, fmt.Sprintf("ui.InvalidateFor: the audience for %s %q is longer than %d bytes", t.kind, t.name, liveAudienceMax))
	default:
		hub.invalidateFor(t.key, audience)
	}
}

// inTest reports whether the program is a test binary: go test's flags are
// registered when its main starts, before any test runs. Package testing is
// not imported for it, so that no program links it through this package. A
// variable so that a test can play a production build.
var inTest = func() bool { return flag.Lookup("test.v") != nil }

// misused holds the messages of the misuses reported.
var misused sync.Map // string -> struct{}

// misusedLive reports a misuse of Invalidate, InvalidateFor, Emit or
// EmitFor for name, a shard's, a resource's or an event's as kind says, told by message:
// a panic in development mode and in a test binary, else one error and one
// call of the error hook per message.
func misusedLive(kind, name, message string) {
	if render.Dev || inTest() {
		panic(message)
	}
	if _, reported := misused.LoadOrStore(message, struct{}{}); reported {
		return
	}
	slog.Error(message, kind, name)
	tell(nil, Failure{Kind: "live", Name: name, Err: errors.New(message)})
}

// sessionWarned holds the names of the live shards whose session read was
// reported.
var sessionWarned sync.Map // string -> struct{}

// warnLiveSession warns once per shard, in development mode, when the
// render of a live shard without Audience reads the session: its frames
// reach every listener of the name, and each costs a render in every
// connected page, whichever visitor changed.
func warnLiveSession(ctx context.Context) {
	if !render.Dev {
		return
	}
	name, _ := render.ShardIn(ctx)
	if sh := lookupShard(name); sh == nil || !sh.live || sh.audience != nil {
		return
	}
	if _, warned := sessionWarned.LoadOrStore(name, struct{}{}); !warned {
		slog.WarnContext(ctx, "ui: a live shard reads the session (see docs/liveshards.md): give it ui.Audience, or every ui.Invalidate renders it for every visitor", "shard", name)
	}
}
