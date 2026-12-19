package storedclash

import "github.com/yspoof/templstack/rx"

var (
	playing = rx.NewMemory("storedclash:playing", "")
	volume  = rx.NewMemory("storedclash:volume", 0)
	// muted is set in init.
	muted rx.Stored[bool]
)

func init() { muted = rx.NewSession("storedclash:muted", false) }

// mutedToo has muted's key.
var mutedToo = rx.NewSession("storedclash:muted", false)
