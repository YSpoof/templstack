package main

import (
	"strconv"
	"sync/atomic"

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
