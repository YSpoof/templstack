package main

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

// report is a shard: a part of the page that the server renders on its
// own. The page defers it, so the slow work does not hold the page.
var report = ui.NewShard0("deferred.report", Report)

// sale is one row of the report.
type sale struct {
	Month string
	Total int
}

// slowSales stands for a slow query or a call to another service.
func slowSales() []sale {
	time.Sleep(500 * time.Millisecond)
	return []sale{{"January", 120}, {"February", 95}, {"March", 140}}
}
