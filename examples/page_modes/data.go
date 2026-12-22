package main

import (
	"strconv"
	"sync/atomic"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// pages is how many pages the list has.
const pages = 3

// items is one page of the list: three items.
var items = ui.NewResource1("pagemodes.items", func(cx *ui.Cx, page int) ([]string, error) {
	page = min(max(page, 1), pages)
	list := make([]string, 3)
	for i := range list {
		list[i] = "Item " + strconv.Itoa((page-1)*3+i+1)
	}
	return list, nil
})

// tipReads counts the reads of tip: the tool page's function runs only
// when it renders, which on a document load of an ssr=false page it does
// not.
var tipReads atomic.Int64

// tip is what the tool page shows.
var tip = ui.NewResource0("pagemodes.tip", func(cx *ui.Cx) (string, error) {
	tipReads.Add(1)
	return "Rendered by the browser", nil
})

// summary is an island: a shard the page places with Defer.
var summary = ui.NewShard1("pagemodes.summary", Summary)

// search is the filter text, ?q= in the address: the layout's search box
// and the pages that read it declare it through this one handle, so all of
// them hold one signal (docs/urlstate.md, "One key for a layout and its
// pages").
var search = rx.NewQueryState("q", "")

// note is a draft the layout's note box and the list and about pages share,
// a snapshot: kept by the history entry, restored by Back and Forward
// (docs/reactivity.md, "Snapshots").
var note = rx.NewSnapshotState("note", "")
