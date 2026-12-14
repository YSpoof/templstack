package integration

import (
	"strings"

	"github.com/yspoof/templstack/ui"
)

// words is what the search page searches: a fixed list in memory.
var words = []string{
	"go", "gopher", "goroutine", "golang", "generate", "shard", "signal", "server", "search", "state", "templ", "template",
	"binding", "effect", "derived", "handler", "router", "layout", "page", "component", "marker", "token", "render",
	"request", "procedure", "value",
}

// maxResults is the most words a list shows.
const maxResults = 20

// matches returns the first limit words that contain query, ignoring case.
func matches(query string, limit int) []string {
	query = strings.ToLower(query)
	var found []string
	for _, word := range words {
		if len(found) < limit && strings.Contains(word, query) {
			found = append(found, word)
		}
	}
	return found
}

// results is the shard that lists the matches. The browser asks the server
// to render it again whenever the query passed to it changes, and sends
// every argument back with that request: the query and the limit both
// arrive from the browser and are checked like any input.
var results = ui.NewShard2("integration.results", Results)
