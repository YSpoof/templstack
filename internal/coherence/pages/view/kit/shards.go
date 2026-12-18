package kit

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

var (
	// feed is read by Feed's form as a handle of this package.
	feed = ui.NewShard0("pages.feed", Items)

	// Notes is placed by a page of another package (foreignislands.templ).
	Notes = ui.NewShard1("pages.notes", Note, ui.Debounce(120*time.Millisecond))
)
