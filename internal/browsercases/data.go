// Package browsercases is a route tree of pages the browser renders on
// navigation, for its end-to-end tests: page-level on.Flash, on.Failure
// and on.Leave (/hooks), and raw HTML from a resource (/raw).
package browsercases

import (
	"maps"
	"sync"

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
