// Package widgets is another module: it declares a handle that an
// application's pages use.
package widgets

import "github.com/yspoof/templstack/rx"

// Playing is the track that plays.
var Playing = rx.NewMemoryState("widgets:playing", "")
