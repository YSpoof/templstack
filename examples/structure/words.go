package main

import (
	"strconv"
	"strings"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// word is one row of the lists: its ID keys the row, so a row the filter
// keeps stays the same element, with what was typed into it. It is a view
// type: a block puts the whole slice into the page, so it holds only what
// the page shows.
type word struct {
	ID   string
	Text string
}

var words = []word{{"1", "apple"}, {"2", "apricot"}, {"3", "banana"}, {"4", "blueberry"}, {"5", "cherry"}, {"6", "grape"}}

// matching returns the words that contain q. The browser runs it too: it is
// translated with the template's expressions.
func matching(list []word, q string) []word {
	var out []word
	for _, w := range list {
		if strings.Contains(w.Text, q) {
			out = rx.Append(out, w)
		}
	}
	return out
}

// toggled returns list with v added, or removed when it holds v.
func toggled(list []string, v string) []string {
	var out []string
	found := false
	for _, x := range list {
		if x == v {
			found = true
		} else {
			out = rx.Append(out, x)
		}
	}
	if !found {
		out = rx.Append(out, v)
	}
	return out
}

// reversed returns list in the other order.
func reversed(list []string) []string {
	var out []string
	for i := len(list) - 1; i >= 0; i-- {
		out = rx.Append(out, list[i])
	}
	return out
}

// many are the rows of /many.
var many = func() []word {
	list := make([]word, 1000)
	for i := range list {
		list[i] = word{ID: strconv.Itoa(i), Text: "row " + strconv.Itoa(i)}
	}
	return list
}()

// first returns the first n words of list.
func first(list []word, n int) []word {
	var out []word
	for i := 0; i < n && i < len(list); i++ {
		out = rx.Append(out, list[i])
	}
	return out
}

// shelf is a shard: the server renders it again when its argument changes;
// the block inside it follows its own state in the browser.
var shelf = ui.NewShard1("structure.shelf", Shelf)
