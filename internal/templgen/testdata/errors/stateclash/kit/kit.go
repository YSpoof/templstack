// Package kit declares handles under a key its importer's URL state has.
package kit

import "github.com/yspoof/templstack/rx"

// Flag is URL state of the importer's key q, in another package.
var Flag = rx.NewQueryFlagState("q")

// Snap and Local have it in other key spaces: no clash.
var (
	Snap  = rx.NewSnapshotState("q", "")
	Local = rx.NewLocalState("q", "")
)
