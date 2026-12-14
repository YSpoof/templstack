package main

import (
	"slices"
	"strconv"

	"github.com/yspoof/templstack/ui"
)

// rows is the shard that holds its own search field and the rows.
var rows = ui.NewShard3("morph.rows", Rows)

// maxAdded is the most rows the page adds above the base rows.
const maxAdded = 50

// rowsFor returns added new rows above the base rows, newest first, all
// reversed when reverse is set. added comes from the browser: clamped.
func rowsFor(added int, reverse bool) []string {
	var found []string
	for i := min(max(added, 0), maxAdded); i > 0; i-- {
		found = append(found, "new"+strconv.Itoa(i))
	}
	found = append(found, "apple", "bread", "cheese", "dates", "eggs", "flour")
	if reverse {
		slices.Reverse(found)
	}
	return found
}
