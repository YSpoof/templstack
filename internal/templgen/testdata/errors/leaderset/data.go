package leaderset

import (
	"context"

	"github.com/yspoof/templstack/rx"
)

var kept = rx.NewBroadcastState("kept", "")

type props struct{ On rx.Signal[bool] }

func clear(s rx.Signal[bool]) { s.Set(false) }

// direct sets a leader signal in Go.
func direct(ctx context.Context) int {
	leads := rx.Leader(ctx, "direct")
	leads.Set(true)
	return 1
}
