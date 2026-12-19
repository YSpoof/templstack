// Package kit declares the state the layout and the pages of sharedstate
// share, once: a page writes {{ playing := kit.Playing.Use(ctx) }}.
package kit

import "github.com/yspoof/templstack/rx"

// Silence is the track of no track: Playing's initial value, a constant
// that resolves here, where Playing is declared.
const Silence = ""

// Playing is the track that plays, in the document's memory.
var Playing = rx.NewMemoryState("playing", Silence)

// Tags are the tags the visitor picked, kept across visits: a literal
// built of constants.
var Tags = rx.NewLocalState("tags", []string{"new", Silence})
