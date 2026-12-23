package stateclash

import (
	"github.com/yspoof/templstack/internal/templgen/testdata/errors/stateclash/kit"
	"github.com/yspoof/templstack/rx"
)

var (
	q      = rx.NewQueryState("q", "")
	qToo   = rx.NewQueryState("q", "")
	qFlag  = rx.NewQueryFlagState("q")
	draft  = rx.NewSnapshotState("draft", "")
	draft2 = rx.NewSnapshotState("draft", "")
	// Another kind of one key: no clash.
	memory = rx.NewMemoryState("q", "")
)

var _ = kit.Flag
