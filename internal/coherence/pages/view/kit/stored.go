package kit

import (
	"strconv"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// Playing is the track that plays, declared once for the layout and the
// pages of stored: the key and the initial value the player's pages
// declare by direct calls, so it is one signal with theirs.
var Playing = rx.NewMemoryState("playing", "t7")

// Size is a session value a page's read depends on.
var Size = rx.NewSessionState("stored:size", 3)

// Echo writes its argument back.
var Echo = ui.NewResource1("pages.kit.echo", func(cx *ui.Cx, n int) (string, error) { return "echo " + strconv.Itoa(n), nil })
