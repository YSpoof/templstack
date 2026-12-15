// Package leavebeforefetch has a leave handler that saves a draft before
// the destination is fetched.
package leavebeforefetch

import "github.com/yspoof/templstack/ui"

// SaveDraft keeps the text of an unfinished note.
var SaveDraft = ui.NewProc1("templgenTest.saveDraftFirst", func(cx *ui.Cx, text string) bool { return text != "" })
