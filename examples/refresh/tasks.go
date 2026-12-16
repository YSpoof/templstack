package main

import (
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/yspoof/templstack/ui"
)

// task is one entry of the list kept on the server.
type task struct {
	ID    int
	Title string
	Done  bool
}

// tasks holds the list in memory, for as long as the server runs. It keeps
// the most recent maxTasks entries only: the procedures are open to anyone
// who can load the page, so an unbounded list would let a visitor fill the
// server's memory.
var tasks struct {
	sync.Mutex
	items []task
	next  int // the ID of the next entry; IDs are never reused
}

const (
	maxTasks = 50 // how many entries the list keeps
	maxTitle = 80 // the longest title, in characters
)

// list is the shard that lists the entries. Its own handlers refresh it, so
// it would refer to itself and Go would stop with an initialization cycle:
// it is assigned in init, and the generator still recognizes its component.
var list ui.Shard0

func init() { list = ui.NewShard0("refresh.list", List) }

// add adds an entry. Its argument comes from the browser, so it is checked
// here. A refused title is an ordinary answer: the text says why, and an
// empty text means added. Only a change asks for the list to render again:
// cx.Refresh names the shard. add declares the list with ui.Refreshes, so
// the browser sends the list's request with the call and the answer carries
// its new content: one round trip. The list is assigned in init, so the
// declaration takes its address.
var add = ui.NewProc1("refresh.add", func(cx *ui.Cx, title string) string {
	title = strings.TrimSpace(title)
	switch {
	case title == "":
		return "Write a title first."
	case utf8.RuneCountInString(title) > maxTitle:
		return "That title is too long."
	}
	addTitle(title)
	cx.Refresh(list)
	return ""
}, ui.Refreshes(&list))

// toggle flips the entry with this ID. The ID comes from the browser: one
// that names no kept entry changes nothing and answers false.
var toggle = ui.NewProc1("refresh.toggle", func(cx *ui.Cx, id int) bool { return toggleID(id) })

// addTitle adds an entry, dropping the oldest ones over the cap.
func addTitle(title string) {
	tasks.Lock()
	defer tasks.Unlock()
	tasks.next++
	tasks.items = append(tasks.items, task{ID: tasks.next, Title: title})
	if len(tasks.items) > maxTasks {
		tasks.items = slices.Delete(tasks.items, 0, len(tasks.items)-maxTasks)
	}
}

// toggleID flips the entry with this ID and reports whether there was one.
func toggleID(id int) bool {
	tasks.Lock()
	defer tasks.Unlock()
	i := slices.IndexFunc(tasks.items, func(t task) bool { return t.ID == id })
	if i < 0 {
		return false
	}
	tasks.items[i].Done = !tasks.items[i].Done
	return true
}

// currentTasks returns a copy of the list, for a render.
func currentTasks() []task {
	tasks.Lock()
	defer tasks.Unlock()
	return slices.Clone(tasks.items)
}
