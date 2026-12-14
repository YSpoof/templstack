package main

import (
	"strings"
	"unicode/utf8"

	"github.com/yspoof/templstack/ui"
)

// words is what count searches: a fixed list in memory.
var words = []string{"effect", "event", "go", "gopher", "server", "shard", "signal", "state"}

// maxTerm is the longest term count looks for, in characters.
const maxTerm = 40

// count is called by the page's second effect each time the term changes.
// Its argument comes from the browser, so the work is bounded: a term
// longer than maxTerm characters counts nothing, and the list is fixed.
var count = ui.NewProc1("effects.count", func(cx *ui.Cx, term string) int {
	if utf8.RuneCountInString(term) > maxTerm {
		return 0
	}
	n := 0
	for _, word := range words {
		if strings.Contains(word, strings.ToLower(term)) {
			n++
		}
	}
	return n
})
