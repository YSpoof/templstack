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

// wordList is the words: the pages read them through a resource, so the
// browser has them as the server does.
var wordList = ui.NewResource0("structure.words", func(cx *ui.Cx) ([]word, error) {
	return words, nil
})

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

// manyRows are the first n rows of /many (1000 at most): the page reads 1000
// for its start and its "1000 rows" button, 100 for its "100 rows" button.
var manyRows = ui.NewResource1("structure.rows", func(cx *ui.Cx, n int) ([]word, error) {
	list := make([]word, min(max(n, 0), 1000))
	for i := range list {
		list[i] = word{ID: strconv.Itoa(i), Text: "row " + strconv.Itoa(i)}
	}
	return list, nil
})

// The changes of /many, which the browser runs: each copies the list once,
// except evens and backwards, which append row by row.

// editMiddle returns list with the text of its middle row changed.
func editMiddle(list []word) []word {
	i := len(list) / 2
	return rx.With(list, i, word{ID: list[i].ID, Text: list[i].Text + "!"})
}

// withExtra returns list with a row added at its end.
func withExtra(list []word) []word {
	return rx.Append(list, word{ID: "extra", Text: "extra row"})
}

// withoutLast returns list without its last row.
func withoutLast(list []word) []word {
	return rx.Without(list, len(list)-1)
}

// evens returns the rows of list at even positions.
func evens(list []word) []word {
	var out []word
	for i := 0; i < len(list); i += 2 {
		out = rx.Append(out, list[i])
	}
	return out
}

// backwards returns list in the other order.
func backwards(list []word) []word {
	var out []word
	for i := len(list) - 1; i >= 0; i-- {
		out = rx.Append(out, list[i])
	}
	return out
}

// shelf is a shard: the server renders it again when its argument changes;
// the block inside it follows its own state in the browser.
var shelf = ui.NewShard1("structure.shelf", Shelf)
