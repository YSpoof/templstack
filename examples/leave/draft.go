package main

import (
	"sync"
	"unicode/utf8"

	"github.com/yspoof/templstack/ui"
)

// maxDraft is the longest draft kept, in characters: the text comes from
// the browser.
const maxDraft = 10_000

// draft is the one draft and the note published last of this example, in
// memory; an application keeps them per visitor.
var draft struct {
	sync.Mutex
	text      string
	published string
}

// lastDraft returns the draft kept last.
func lastDraft() string {
	draft.Lock()
	defer draft.Unlock()
	return draft.text
}

// saveDraft keeps text as the draft. The note's leave handler calls it; it
// reports whether the text was kept.
var saveDraft = ui.NewProc1("leave.saveDraft", func(cx *ui.Cx, text string) bool {
	if utf8.RuneCountInString(text) > maxDraft {
		return false
	}
	draft.Lock()
	defer draft.Unlock()
	draft.text = text
	return true
})

// lastPublished returns the note published last.
func lastPublished() string {
	draft.Lock()
	defer draft.Unlock()
	return draft.published
}

// publish publishes text, drops the draft, and goes to the other page: a
// redirect that leaves the note's page, whose leave handler then skips the
// draft.
var publish = ui.NewProc1("leave.publish", func(cx *ui.Cx, text string) bool {
	if utf8.RuneCountInString(text) > maxDraft {
		return false
	}
	draft.Lock()
	draft.published, draft.text = text, ""
	draft.Unlock()
	cx.Redirect("/other")
	return true
})
