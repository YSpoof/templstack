package statehandleshapes

import "github.com/yspoof/templstack/rx"

// kit holds a handle in a field.
var kit = struct{ Q rx.QueryHandle[string] }{rx.NewQueryState("field", "")}

// handle returns a handle.
func handle() rx.SnapshotHandle[string] { return rx.NewSnapshotState("result", "") }
