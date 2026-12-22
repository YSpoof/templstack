// Package sharedkit declares the URL state and the snapshot that a layout
// and its pages share (sharedkeys, sharedclash).
package sharedkit

import "github.com/yspoof/templstack/rx"

var (
	// Q is the search box's text.
	Q = rx.NewQueryState("q", "")
	// Open is a presence flag.
	Open = rx.NewQueryFlagState("open")
	// Draft is a snapshot.
	Draft = rx.NewSnapshotState("draft", "")
	// Filter is used twice in one body.
	Filter = rx.NewQueryState("filter", "")
	// Sort has the key a layout declares directly (sharedclash).
	Sort = rx.NewQueryState("sort", "")
)
