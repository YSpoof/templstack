// Package browsercases is a route tree of pages the browser renders on
// navigation, for its end-to-end tests: page-level on.Flash, on.Failure
// and on.Leave (/hooks), raw HTML from a resource (/raw), and the render
// after a write of a render key (/filter, /record, and, under a layout that
// holds the keys too, /boxes), and forms of a layout that post to the page on
// screen (/account).
package browsercases

import (
	"maps"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/ui"
)

// cheer answers with a flash, which the runtime delivers to on.Flash.
var cheer = ui.NewProc0("browsercases.cheer", func(cx *ui.Cx) bool {
	ui.Flash(cx, "info", "Cheers")
	return true
})

// broken fails, which the runtime delivers to on.Failure.
var broken = ui.NewProc0("browsercases.broken", func(cx *ui.Cx) bool {
	cx.Fail(503)
	return false
})

// runs counts the runs of each handler of Hooks that called seen.
var runs struct {
	sync.Mutex
	by map[string]int
}

// seen counts a run of the handler kind.
var seen = ui.NewProc1("browsercases.seen", func(cx *ui.Cx, kind string) bool {
	runs.Lock()
	defer runs.Unlock()
	if runs.by == nil {
		runs.by = map[string]int{}
	}
	runs.by[kind]++
	return true
})

// Seen returns the runs seen counted, by handler kind.
func Seen() map[string]int {
	runs.Lock()
	defer runs.Unlock()
	return maps.Clone(runs.by)
}

// Snippet is the raw HTML /raw writes: entities, void elements, a comment,
// a script that counts its runs in a global, and an unclosed element.
var Snippet = ui.NewResource0("browsercases.snippet", func(cx *ui.Cx) (string, error) {
	return `a &amp; b &lt;i&gt;&nbsp;c<br><img src="data:," alt="x"><!-- note --><script>globalThis.e2eRawRan = (globalThis.e2eRawRan ?? 0) + 1</script><b>open`, nil
})

// saves counts the runs of slow.
var saves atomic.Int64

// slow takes 800 ms and gives how many times it ran.
var slow = ui.NewProc0("browsercases.slow", func(cx *ui.Cx) int {
	time.Sleep(800 * time.Millisecond)
	return int(saves.Add(1))
})

// blankDraft is the draft of the record id before it is edited: empty for
// each.
func blankDraft(id int) string { return "" }

// bodyOf is the body of the record id as it is stored.
func bodyOf(id int) string { return "body " + strconv.Itoa(id) }

// stored are the drafts store saved, as "ID DRAFT", and those left noted, as
// "left ID DRAFT".
var stored struct {
	sync.Mutex
	list []string
}

// store saves the draft of the record id.
var store = ui.NewProc2("browsercases.store", func(cx *ui.Cx, id int, draft string) bool {
	stored.Lock()
	defer stored.Unlock()
	stored.list = append(stored.list, strconv.Itoa(id)+" "+draft)
	return true
})

// left notes the draft of the record id as the record is left.
var left = ui.NewProc2("browsercases.left", func(cx *ui.Cx, id int, draft string) bool {
	stored.Lock()
	defer stored.Unlock()
	stored.list = append(stored.list, "left "+strconv.Itoa(id)+" "+draft)
	return true
})
