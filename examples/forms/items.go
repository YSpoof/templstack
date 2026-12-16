package main

import (
	"slices"
	"strings"
	"sync"

	"github.com/yspoof/templstack/ui"
)

// Item is what the dialog's form sends.
type Item struct {
	Name string
}

// maxItems bounds the list kept in memory: a stand-in for a database.
const maxItems = 50

// items is the list the dialog adds to, the oldest first.
var items struct {
	sync.Mutex
	names []string
}

// listed returns the names on the list.
func listed() []string {
	items.Lock()
	defer items.Unlock()
	return slices.Clone(items.names)
}

// itemList is the shard of the list, rendered again after each item added.
var itemList = ui.NewShard0("forms.items", Items)

// addItem adds an item and keeps the dialog open for the next one: the
// runtime clears the form's errors, resets its field, renders the list
// again, then shows the flash and dispatches app:added. The list is
// declared with ui.Refreshes, so the submission carries its request and
// the stay answer its new content: one round trip. Without JavaScript the
// browser goes back to the page, which shows the flash.
var addItem = ui.NewForm("forms.addItem", func(cx *ui.Cx, in Item) error {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 40 {
		return ui.Invalid("Name", "is required, at most 40 characters")
	}
	items.Lock()
	defer items.Unlock()
	if slices.Contains(items.names, name) {
		return ui.Invalid("Name", "is already on the list")
	}
	items.names = append(items.names, name)
	if len(items.names) > maxItems {
		items.names = items.names[1:]
	}
	cx.Refresh(itemList)
	cx.Emit("app:added", name)
	ui.Flash(cx, "success", "Added "+name+".")
	cx.Stay()
	return nil
}, ui.Refreshes(itemList))
