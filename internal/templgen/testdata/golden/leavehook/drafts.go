// Package leavehook has a leave handler that saves a draft.
package leavehook

import "github.com/yspoof/templstack/ui"

// SaveDraft keeps the text of an unfinished note.
var SaveDraft = ui.NewProc1("templgenTest.saveDraft", func(cx *ui.Cx, text string) bool { return text != "" })
