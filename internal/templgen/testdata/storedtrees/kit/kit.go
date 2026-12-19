// Package kit declares the state two route trees of one module share.
package kit

import "github.com/yspoof/templstack/rx"

// Playing is the track that plays.
var Playing = rx.NewMemoryState("storedtrees:playing", "")
