package main

import (
	"strings"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/ui"
)

// results asks the server 300 ms after the last change of its query, not
// after every keystroke.
var results = ui.NewShard1("shardoptions.results", Results, ui.Debounce(300*time.Millisecond))

// clock renders again every second while the page is visible.
var clock = ui.NewShard0("shardoptions.clock", Clock, ui.Every(time.Second))

// comments loads when its placeholder comes near the viewport.
var comments = ui.NewShard0("shardoptions.comments", Comments)

// words are what the search looks through.
var words = []string{"generate", "golang", "gopher", "router", "shard", "signal", "state", "stream", "templ", "template"}

// matches returns the words that contain query, all for an empty one.
func matches(query string) []string {
	var found []string
	for _, w := range words {
		if strings.Contains(w, strings.ToLower(query)) {
			found = append(found, w)
		}
	}
	return found
}

// renders counts the clock's renders, for every visitor together.
var renders atomic.Int64

// tick counts one more render of the clock.
func tick() int64 { return renders.Add(1) }
