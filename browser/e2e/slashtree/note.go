// Package slashtree is the route tree of slash_e2e_test.go: its page
// addresses end in a slash (//templstack:slash).
package slashtree

import (
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// sent counts the submissions of note.
var sent atomic.Int64

// note succeeds, so its submission returns to the page it was posted to.
var note = ui.NewForm("slashtree.note", func(cx *ui.Cx, in struct{ Text string }) error {
	sent.Add(1)
	return nil
})
