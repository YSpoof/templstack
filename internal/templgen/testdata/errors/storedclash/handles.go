package storedclash

import "github.com/yspoof/templstack/rx"

var (
	playing = rx.NewMemoryState("storedclash:playing", "")
	volume  = rx.NewMemoryState("storedclash:volume", 0)
	// muted is set in init.
	muted rx.StoredHandle[bool]
)

func init() { muted = rx.NewSessionState("storedclash:muted", false) }

// mutedToo has muted's key.
var mutedToo = rx.NewSessionState("storedclash:muted", false)
