package ui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// liveWord is the marker word of a live shard, live=GEN.
const liveWord = "live"

// LiveOption tunes a live shard. This version defines none; the type keeps
// room for options without changing Live's signature.
type LiveOption interface {
	liveOption()
}

// Live makes the shard live: a page that shows it and is visible holds one
// connection to the server, and Invalidate makes every such page render
// the shard again through an ordinary shard request, so middleware and
// rendering stay those of a shard request. Only the shard's name and a
// generation travel on the connection, never content.
//
// Live shards are for content that all visitors share, such as the
// progress of a job: every invalidation costs a render in every connected
// page that shows the shard, whatever visitor it is for. See
// docs/shards.md.
func Live(options ...LiveOption) ShardOption {
	for _, o := range options {
		if o == nil {
			panic("ui.Live: a nil option")
		}
	}
	return ShardOption{word: liveWord}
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
func Invalidate(s Shard) {
	name := s.shardName()
	if sh := lookupShard(name); sh == nil || !sh.live {
		misusedLive(name)
		return
	}
	hub.invalidate(name)
}

// inTest reports whether the program is a test binary; a variable so that
// a test can play a production build.
var inTest = testing.Testing

// misused holds the names of the shards whose misuse was reported.
var misused sync.Map // string -> struct{}

// misusedLive reports Invalidate of shard name, which is not live.
func misusedLive(name string) {
	message := fmt.Sprintf("ui.Invalidate: shard %q is not live; register it with ui.Live", name)
	if render.Dev || inTest() {
		panic(message)
	}
	if _, reported := misused.LoadOrStore(name, struct{}{}); reported {
		return
	}
	slog.Error(message, "shard", name)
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
// render of a live shard reads the session: its frames reach every
// listener of the name, and each costs a render in every connected page,
// whichever visitor changed.
func warnLiveSession(ctx context.Context) {
	if !render.Dev {
		return
	}
	name, _ := render.ShardIn(ctx)
	if sh := lookupShard(name); sh == nil || !sh.live {
		return
	}
	if _, warned := sessionWarned.LoadOrStore(name, struct{}{}); !warned {
		slog.WarnContext(ctx, "ui: a live shard reads the session; every ui.Invalidate of it renders it in every connected page, for every visitor (see docs/shards.md)", "shard", name)
	}
}
