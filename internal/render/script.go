package render

import "context"

// ScriptServed returns an error when the render of ctx may not write a
// marker of an expression of the table key: the handler serving the request
// does not serve that table in its exprs.js, so the browser could not run
// it. Package ui sets it; rx/ref calls it where it writes a marker.
var ScriptServed = func(ctx context.Context, key string) error { return nil }

// EventServed returns an error when the render of ctx may not write a
// handler of the server event name: one not declared with ui.NewEvent, or
// one its handler's route tree does not serve. Package ui sets it.
var EventServed = func(ctx context.Context, name string) error { return nil }
