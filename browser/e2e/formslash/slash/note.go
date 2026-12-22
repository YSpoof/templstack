// Package slash is a route tree whose page addresses end in a slash (//templstack:slash),
// for the tests of a form's fixed action beside the tree's spelling
// (ui/uitest/formslashtree_test.go). Regenerate its Go with
//
//	go run ./cmd/templstack generate browser/e2e/formslash/plain browser/e2e/formslash/slash
package slash

import (
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// Ran counts the runs of each form's function.
var Ran struct{ Same, Other atomic.Int64 }

// NoteInput is what both forms send.
type NoteInput struct{ Text string }

// Same succeeds; its action is /note/, the page's address in this tree.
var Same = ui.NewForm("formslash.slashSame", func(*ui.Cx, NoteInput) error {
	Ran.Same.Add(1)
	return nil
}, ui.Action("/note/"))

// Other succeeds; its action is /note, not the page's address in this tree.
var Other = ui.NewForm("formslash.slashOther", func(*ui.Cx, NoteInput) error {
	Ran.Other.Add(1)
	return nil
}, ui.Action("/note"))
