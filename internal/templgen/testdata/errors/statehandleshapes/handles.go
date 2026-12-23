package statehandleshapes

import (
	"os"

	"github.com/yspoof/templstack/rx"
)

// kit holds a handle in a field.
var kit = struct{ Q rx.QueryHandle[string] }{rx.NewQueryState("field", "")}

// handle returns a handle.
func handle() rx.SnapshotHandle[string] { return rx.NewSnapshotState("result", "") }

// computed starts from the environment, which no view can write.
var computed = rx.NewQueryState("computed", os.Getenv("COMPUTED"))
