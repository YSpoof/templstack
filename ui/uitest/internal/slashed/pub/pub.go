// Package pub is the public page /pub/ of the tree slashed and its
// resource, which every visitor reads.
package pub

import "github.com/yspoof/templstack/ui"

// Notes are the public notes.
var Notes = ui.NewResource0("slashed.notes", func(cx *ui.Cx) (string, error) {
	return "the public notes", nil
})
