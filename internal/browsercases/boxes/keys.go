// Package boxes is a page under a layout of its own whose boxes write the
// page's render keys: one the layout follows, one its frame counts.
package boxes

import "github.com/yspoof/templstack/rx"

// word and plain are the texts of the layout's boxes.
var (
	word  = rx.NewQueryState("word", "")
	plain = rx.NewQueryState("plain", "")
)
