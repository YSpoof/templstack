package rx

import (
	"context"
	"fmt"

	"github.com/yspoof/templstack/internal/render"
)

// Snapshot returns a signal of the render, like State, whose value is kept
// with the history entry: {{ draft := Snapshot(ctx, "draft", "") }}. When
// the visitor leaves the page, its value is stored for the entry in the
// tab's session storage; back or forward to that entry restores it. A
// fresh visit (a link, ui.Go, a reload) starts from initial. T is any value
// type the codec carries. key follows the rule of Query, declared once per
// page. Snapshot state belongs to the page render: inside a shard Snapshot
// panics; declare it in the page and pass the signal to the shard as an
// argument. Never keep a password or a secret in one: the tab's storage is
// readable by any script of the origin.
func Snapshot[T any](ctx context.Context, key string, initial T) Signal[T] {
	if !render.ValidStateKey(key) {
		panic(fmt.Sprintf("Snapshot: key %q is not an ASCII letter followed by ASCII letters, digits, -, _ and ., at most 32 bytes", key))
	}
	s := State(ctx, initial)
	rc := s.state.rc
	if s.state.id.Instance != "" || rc.ShardRender {
		panic(fmt.Sprintf("Snapshot declares snapshot state %q inside shard instance %s; declare it in the page and pass the signal as an argument", key, s.state.id.Instance))
	}
	if !rc.DeclareState("s", key) {
		panic(fmt.Sprintf("Snapshot: key %q declared twice in this page; declare it once and pass the signal", key))
	}
	s.state.binding = []any{"s", key}
	return s
}
