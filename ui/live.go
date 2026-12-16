package ui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// liveWord is the marker word of a live shard, live=GEN.
const liveWord = "live"

// LiveOption tunes a live shard; Reconnect and Audience make one.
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

// Audience scopes the frames of a live shard: fn names whom a page belongs
// to (an account's id). It runs with the request's context after the
// shard's middleware at each connect, and with the render's context each
// time the shard is placed. "" means no audience: only Invalidate reaches
// that page.
//
// fn runs once per placement and once per name at each connect: keep it
// cheap, such as ui.Session and a lookup in the application's store. An
// audience over 256 bytes, or a panic, refuses the name at connect and
// fails the render at placement. A nil fn panics.
func Audience(fn func(ctx context.Context) string) LiveOption {
	if fn == nil {
		panic("ui.Audience: the function is nil")
	}
	return audience{fn}
}

// audienceOf returns the audience of a page for the request of ctx by fn,
// the function of a live shard's or an event's Audience: "" for a nil fn;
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

// reconnectBounds holds the Reconnect bound of each live shard that has
// one, by name, in milliseconds.
var reconnectBounds sync.Map // string -> int64

// openFrame returns the first frame of the connection id that kept the
// live shards shards and the server events events: ["open", SHARDS,
// EVENTS, BOUND, ID], BOUND as reconnectBound says.
func openFrame(shards, events []string, id string) []byte {
	// A nil list would be null: the page reads arrays.
	return liveFrame(liveFrameOpen, append([]string{}, shards...), append([]string{}, events...), reconnectBound(shards, events), id)
}

// namesFrame returns the frame of a connection whose names changed in
// place to the live shards shards and the server events events by the
// update of token: ["names", SHARDS, EVENTS, BOUND, TOKEN], BOUND as
// reconnectBound says.
func namesFrame(shards, events []string, token string) []byte {
	return liveFrame(liveFrameNames, append([]string{}, shards...), append([]string{}, events...), reconnectBound(shards, events), token)
}

// reconnectBound returns the smallest Reconnect bound among the live
// shards shards and the server events events in milliseconds, else that
// of a page without one.
func reconnectBound(shards, events []string) int64 {
	bound := reconnectMax.Milliseconds()
	for _, name := range shards {
		if ms, ok := reconnectBounds.Load(name); ok && ms.(int64) < bound {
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
func Live(options ...LiveOption) ShardOption {
	live := ShardOption{word: liveWord}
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

// Invalidate tells every open page that shows the live shard s that it is
// stale: each renders it again with an ordinary shard request. It is safe
// from any goroutine, inside a request or not, and never waits for a
// connection. At most one frame per shard is written every 100 ms; the
// last call is always followed by one. A shard on the pages of any route
// tree is reached, whatever handler served the request that called it.
//
// A shard registered without Live is a mistake: Invalidate panics in
// development mode and in a test binary, naming the shard; otherwise it
// does nothing, logs an error once per shard and tells the error hook
// (OnError) once, with kind "live", the shard's name, status 0 and a nil
// request.
//
// Invalidate reaches every page whatever its audience (Audience), and every
// page of the shard renders again. A resource's function must not call it:
// any visitor may call a resource, 32 sets per request, and would make
// every page of the shard render it again; it cannot refuse the call, as
// it takes no context.
func Invalidate(s Shard) {
	name := s.shardName()
	if sh := lookupShard(name); sh == nil || !sh.live {
		misusedLive("shard", name, fmt.Sprintf("ui.Invalidate: shard %q is not live; register it with ui.Live", name))
		return
	}
	hub.invalidate(name)
}

// InvalidateFor tells the open pages of s whose audience is audience that s
// is stale; others learn nothing. Same guarantees as Invalidate.
// Invalidate(s) still reaches every page, whatever its audience. A page
// of that audience hidden at the call renders s when it is shown again.
//
// The rate rule holds per audience, beside the frames for everyone: at most
// one frame for an audience every 100 ms, the last call always followed by
// one; a busy audience delays no other. A shard without Audience, an empty audience or one over 256 bytes
// is a mistake, which fails as Invalidate of a shard that is not live does.
func InvalidateFor(s Shard, audience string) {
	name := s.shardName()
	sh := lookupShard(name)
	switch {
	case sh == nil || !sh.live:
		misusedLive("shard", name, fmt.Sprintf("ui.InvalidateFor: shard %q is not live; register it with ui.Live", name))
	case sh.audience == nil:
		misusedLive("shard", name, fmt.Sprintf("ui.InvalidateFor: shard %q has no audience; register it with ui.Live(ui.Audience(...))", name))
	case audience == "":
		misusedLive("shard", name, fmt.Sprintf("ui.InvalidateFor: the audience for shard %q is empty; ui.Invalidate reaches every page", name))
	case len(audience) > liveAudienceMax:
		misusedLive("shard", name, fmt.Sprintf("ui.InvalidateFor: the audience for shard %q is longer than %d bytes", name, liveAudienceMax))
	default:
		hub.invalidateFor(name, audience)
	}
}

// inTest reports whether the program is a test binary; a variable so that
// a test can play a production build.
var inTest = testing.Testing

// misused holds the messages of the misuses reported.
var misused sync.Map // string -> struct{}

// misusedLive reports a misuse of Invalidate, InvalidateFor, Emit or
// EmitFor for name, a shard's or an event's as kind says, told by message:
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
	tellNoRequest(Failure{Kind: "live", Name: name, Err: errors.New(message)})
}

// tellNoRequest tells the error hook of f, a failure without a request. A
// panic of the hook is logged and not reported, as tell does.
func tellNoRequest(f Failure) {
	hook := errorHook.Load()
	if hook == nil {
		return
	}
	defer func() {
		if v := recover(); v != nil {
			slog.ErrorContext(context.Background(), "ui: error hook panicked", "error", &panicError{value: v, stack: stack()})
		}
	}()
	(*hook)(nil, f)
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
