package main

import (
	"sync"
	"unicode/utf8"

	"github.com/yspoof/templstack/ui"
)

// maxDraft is the longest draft kept, in characters: the text comes from
// the browser.
const maxDraft = 10_000

// draft is the one draft, the note published last and the kept step of
// this example, in memory; an application keeps them per visitor.
var draft struct {
	sync.Mutex
	text      string
	published string
	step      string
}

// lastDraft is the draft kept last, which the note starts from.
var lastDraft = ui.NewResource0("leave.lastDraft", func(cx *ui.Cx) (string, error) {
	draft.Lock()
	defer draft.Unlock()
	return draft.text, nil
})

// saveDraft keeps text as the draft. The note's leave handler calls it; it
// reports whether the text was kept.
var saveDraft = ui.NewProc1("leave.saveDraft", func(cx *ui.Cx, text string) bool {
	if utf8.RuneCountInString(text) > maxDraft {
		return false
	}
	draft.Lock()
	defer draft.Unlock()
	draft.text = text
	cx.Refresh(lastDraft)
	return true
})

// lastPublished is the note published last.
var lastPublished = ui.NewResource0("leave.lastPublished", func(cx *ui.Cx) (string, error) {
	draft.Lock()
	defer draft.Unlock()
	return draft.published, nil
})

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

// lastStep is the name the steps page kept last.
var lastStep = ui.NewResource0("leave.lastStep", func(cx *ui.Cx) (string, error) {
	draft.Lock()
	defer draft.Unlock()
	return draft.step, nil
})

// keepStep keeps name, the first step of a creation. The steps page's leave
// handler calls it before the next page is fetched (on.BeforeFetch).
var keepStep = ui.NewProc1("leave.keepStep", func(cx *ui.Cx, name string) bool {
	if utf8.RuneCountInString(name) > maxDraft {
		return false
	}
	draft.Lock()
	defer draft.Unlock()
	draft.step = name
	cx.Refresh(lastStep)
	return true
})
