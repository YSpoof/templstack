package main

import (
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/yspoof/templstack/ui"
)

// todo is one item of the list: all of it is what the page shows.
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

// Tally is what the server counts.
type Tally struct {
	Done, Total int
}

// todos is the list, for every visitor of this process.
var todos = ui.NewResource0("optimistic.todos", func(cx *ui.Cx) ([]todo, error) {
	store.Lock()
	defer store.Unlock()
	return slices.Clone(store.items), nil
})

// tally is the count of items done, as the server knows it.
var tally = ui.NewResource0("optimistic.tally", func(cx *ui.Cx) (Tally, error) {
	store.Lock()
	defer store.Unlock()
	t := Tally{Total: len(store.items)}
	for _, item := range store.items {
		if item.Done {
			t.Done++
		}
	}
	return t, nil
})

// toggle flips an item on the server and returns its new state. The answer
// carries the tally, which the browser shows again (ui.Refreshes): the layer
// on the button ends when both have landed. ui.Queue sends quick clicks one
// after the other, so their answers arrive in order and the page ends on the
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
			cx.Refresh(tally)
			return store.items[i].Done
		}
	}
	cx.Fail(http.StatusNotFound)
	return false
}, ui.Queue, ui.Refreshes(tally))
