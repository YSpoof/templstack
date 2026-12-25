package main

import (
	"strings"

	"github.com/yspoof/templstack/ui"
)

// maxNote is the length of a note the toast repeats, in characters: the
// detail of an event a server sends holds at most 256 bytes.
const maxNote = 40

// save saves nothing, but tells the page it did: the event app:toast, which
// any page shows with a handler on the window, without state shared with
// the caller. The name holds a colon, as the rule asks of a name of the
// application; the detail is text, one at most.
var save = ui.NewProc1("appevents.save", func(cx *ui.Cx, note string) string {
	note = strings.TrimSpace(note)
	if r := []rune(note); len(r) > maxNote {
		note = string(r[:maxNote])
	}
	cx.Emit("app:toast", "saved: "+note)
	return note
})
