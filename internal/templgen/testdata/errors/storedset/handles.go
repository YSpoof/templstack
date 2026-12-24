package storedset

import (
	"context"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

const theme = "theme"

var (
	kept    = rx.NewLocalState("kept", "")
	tab     = rx.NewSessionState("tab", 1)
	playing = rx.NewMemoryState("playing", false)
	// again is a handle whose declaration the generator does not read.
	again = playing
)

var results = ui.NewShard1("templgenTest.storedSet", Results)

type props struct{ Theme rx.Signal[string] }

// clear sets its parameter, and through gives it to clear.
func clear(s rx.Signal[string]) { s.Set("") }

func through(s rx.Signal[string]) int {
	clear(s)
	return 1
}

// opened declares the state it sets, and later gives it to a handler alone.
func opened(ctx context.Context) int {
	open := rx.Memory(ctx, "opened", false)
	open.Set(true)
	return 1
}

func later(ctx context.Context) func() {
	s := kept.Use(ctx)
	return func() { clear(s); s.SetOptimistic("x"); s.Set("y") }
}

// guess shows a guess for its parameter: refused here, whatever it is given.
func guess(s rx.Signal[int]) { s.SetOptimistic(2) }
