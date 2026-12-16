package main

import (
	"strings"
	"time"

	"github.com/yspoof/templstack/ui"
)

// like counts every click: with ui.Overlap, the default, each call is sent
// at once and each answer reaches its own handler.
var like = ui.NewProc0("procpolicy.like", func(cx *ui.Cx) int {
	time.Sleep(300 * time.Millisecond)
	return 1
}, ui.Overlap)

// pay takes a moment, as a payment service would, so a second click comes
// while the first payment is under way: with ui.Drop the browser does not
// send it. The policy is the browser's; a real payment would also refuse a
// repeat on the server, with an idempotency key.
var pay = ui.NewProc0("procpolicy.pay", func(cx *ui.Cx) int {
	time.Sleep(300 * time.Millisecond)
	return 1
}, ui.Drop)

// search answers a short query late, so typing makes calls that overlap:
// with ui.Latest a new call aborts the one under way, and the page shows
// the answer to the last query only. It waits on cx, so an aborted call
// stops instead of running to its end.
var search = ui.NewProc1("procpolicy.search", func(cx *ui.Cx, query string) string {
	if len([]rune(query)) < 2 {
		select {
		case <-cx.Done():
			return ""
		case <-time.After(400 * time.Millisecond):
		}
	}
	return strings.ToUpper(query)
}, ui.Latest)

// save saves edit n, the earlier ones taking longer: with ui.Queue each call
// is sent when the earlier ones have ended, so they arrive, and answer, in
// the order they were made.
var save = ui.NewProc1("procpolicy.save", func(cx *ui.Cx, n int) int {
	time.Sleep(time.Duration(max(0, 4-n)) * 60 * time.Millisecond)
	return n
}, ui.Queue)
