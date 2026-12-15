package main

import (
	_ "embed"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/ui"
)

// slowDown is how long the failing procedure takes.
var slowDown = 600 * time.Millisecond

// renders counts the renders of the shard, for the stamp it shows.
var renders atomic.Int64

// stamp is the shard the button renders again.
var stamp = ui.NewShard0("runtimeevents.stamp", Stamp)

// ticks and presses count the renders of the polled shard and the presses
// of its button.
var ticks, presses atomic.Int64

// ticker renders again every second; events.js holds its update while a
// pointer is down inside it.
var ticker = ui.NewShard0("runtimeevents.ticker", Ticker, ui.Every(time.Second))

// press counts a press of the ticker's button; the next render shows it.
var press = ui.NewProc0("runtimeevents.press", func(cx *ui.Cx) bool {
	presses.Add(1)
	return true
})

// broken always fails with a 500, after slowDown: the bar of
// data-templstack-busy shows meanwhile, then the page's script shows one
// message for it, as for any failed request.
var broken = ui.NewProc0("runtimeevents.broken", func(cx *ui.Cx) bool {
	time.Sleep(slowDown)
	cx.Fail(http.StatusInternalServerError)
	return false
})

// script is the page's own JavaScript, the one file this application holds.
//
//go:embed events.js
var script string

// app is the generated handler with events.js beside it.
func app() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /events.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(script))
	})
	mux.Handle("/", Handler())
	return mux
}
