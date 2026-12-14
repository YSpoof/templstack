package integration

import (
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/yspoof/templstack/ui"
)

// task is one entry of the todo list kept on the server.
type task struct {
	ID    int
	Title string
	Done  bool
}

// tasks holds the todo list in memory, for as long as the server runs. It
// keeps the most recent maxTasks entries only: the procedures are open to
// anyone who can load the page, so an unbounded list would let a visitor
// fill the server's memory.
var tasks struct {
	sync.Mutex
	items []task
	next  int // the ID of the next entry; IDs are never reused
}

const (
	maxTasks = 50 // how many entries the list keeps
	maxTitle = 80 // the longest title, in characters
)

// addTask is called by the add button. Its argument comes from the
// browser, so it is checked here. A refused title is an ordinary answer,
// not a failure: the page shows the text, and an empty text means added;
// then the answer names the list stale, and the browser renders it again.
var addTask = ui.NewProc1("integration.addTask", func(cx *ui.Cx, title string) string {
	answer := addTitle(title)
	if answer == "" {
		cx.Refresh(todoList)
	}
	return answer
})

// toggleTask is called by an entry's checkbox. The ID comes from the
// browser: one that names no kept entry changes nothing and answers false.
var toggleTask = ui.NewProc1("integration.toggleTask", func(cx *ui.Cx, id int) bool { return toggleID(id) })

// todoList is the shard that lists the entries, rendered again after each
// call. Its checkboxes refresh it, so its component refers to it: assigned
// in init, since a package-level initializer would be an initialization
// cycle.
var todoList ui.Shard0

func init() { todoList = ui.NewShard0("integration.todos", TodoList) }

// addTitle adds an entry and returns "" or why the title is refused.
func addTitle(title string) string {
	title = strings.TrimSpace(title)
	switch {
	case title == "":
		return "Write a title first."
	case utf8.RuneCountInString(title) > maxTitle:
		return "That title is too long."
	}
	tasks.Lock()
	defer tasks.Unlock()
	tasks.next++
	tasks.items = append(tasks.items, task{ID: tasks.next, Title: title})
	if len(tasks.items) > maxTasks {
		tasks.items = slices.Delete(tasks.items, 0, len(tasks.items)-maxTasks)
	}
	return ""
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
