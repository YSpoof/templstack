package main

import (
	"strings"

	"github.com/yspoof/templstack/ui"
)

// results is the shard the search field renders again.
var results = ui.NewShard1("transitions.results", Results)

// words are what the search looks through.
var words = []string{"generate", "golang", "gopher", "router", "shard", "signal", "state", "stream", "templ", "template", "transition"}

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
