package rx

import "context"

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
	s := pageState(ctx, "Snapshot", "snapshot state", "s", key, initial)
	s.state.binding = []any{"s", key}
	return s
}
