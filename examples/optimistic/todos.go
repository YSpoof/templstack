package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/yspoof/templstack/ui"
)

// todo is one item of the list.
type todo struct {
	ID    int
	Title string
	Done  bool
}

// broken is the item whose toggle always fails, to show the old value
// coming back.
const broken = 3

// delay stands for a slow server, so the guess shows for a moment; the tests
// set it to zero.
var delay = 800 * time.Millisecond

// store holds the list for every visitor of this process.
var store = struct {
	sync.Mutex
	items []todo
}{items: []todo{
	{1, "Buy milk", false},
	{2, "Write the report", true},
	{3, "Fix the bike (fails on the server)", false},
}}

// items returns a copy of the list.
func items() []todo {
	store.Lock()
	defer store.Unlock()
	return append([]todo(nil), store.items...)
}

// toggle flips an item on the server and returns its new state. The answer
// names the summary, which the browser renders again: the layer on the
// button ends when both have landed. ui.Queue sends quick clicks one after
// the other, so their answers arrive in order and the page ends on the
// server's state.
var toggle = ui.NewProc1("optimistic.toggle", func(cx *ui.Cx, id int) bool {
	time.Sleep(delay)
	if id == broken {
		cx.Fail(http.StatusInternalServerError)
		return false
	}
	store.Lock()
	defer store.Unlock()
	for i := range store.items {
		if store.items[i].ID == id {
			store.items[i].Done = !store.items[i].Done
			cx.Refresh(summary)
			return store.items[i].Done
		}
	}
	cx.Fail(http.StatusNotFound)
	return false
}, ui.Queue)

// summary is a shard: the count of items done, as the server knows it.
var summary ui.Shard0

func init() { summary = ui.NewShard0("optimistic.summary", Summary) }

// doneCount counts the items done.
func doneCount() int {
	n := 0
	for _, item := range items() {
		if item.Done {
			n++
		}
	}
	return n
}
