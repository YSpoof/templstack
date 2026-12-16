package main

import (
	"fmt"
	"net/http"
	"slices"
	"sync"

	"github.com/yspoof/templstack/ui"
)

// kept is how many failures the page lists.
const kept = 20

// failure is what the page shows of one: never the stack, which names the
// server's files.
type failure struct {
	Kind, Name, Method, Path, Error string
	Status                          int
}

// recent holds the last failures, the newest last.
var recent struct {
	sync.Mutex
	list []failure
}

// The hook is registered when the program starts, before it serves.
func init() { ui.OnError(remember) }

// remember is the error hook: it runs after the answer, once per failure,
// for many requests at once, so it only takes the lock and appends.
func remember(r *http.Request, f ui.Failure) {
	text := f.Err.Error()
	if f.Panic != nil {
		text = fmt.Sprint("panic: ", f.Panic) // the error's text holds the stack
	}
	recent.Lock()
	defer recent.Unlock()
	recent.list = append(recent.list, failure{f.Kind, f.Name, r.Method, r.URL.Path, text, f.Status})
	if len(recent.list) > kept {
		recent.list = recent.list[1:]
	}
}

// lastFailures returns the failures kept, the newest first.
func lastFailures() []failure {
	recent.Lock()
	defer recent.Unlock()
	list := slices.Clone(recent.list)
	slices.Reverse(list)
	return list
}
