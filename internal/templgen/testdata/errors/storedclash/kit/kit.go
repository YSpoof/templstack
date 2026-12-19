// Package kit declares a handle under a key its importer's handle has.
package kit

import "github.com/yspoof/templstack/rx"

// Playing has the key of the importer's playing.
var Playing = rx.NewMemoryState("storedclash:playing", "")

// Volume has a key of the importer's in another kind: no clash.
var Volume = rx.NewLocalState("storedclash:volume", 0)
