package main

import (
	"strings"

	"github.com/yspoof/templstack/ui"
)

// results is the shard that lists the matches: the page passes it the URL
// state, so a change of either renders it again.
var results = ui.NewShard2("urlstate.results", Results)

var words = strings.Fields(`apple apricot avocado banana blackberry blueberry cherry coconut cranberry date
dragonfruit elderberry fig gooseberry grape grapefruit guava honeydew jackfruit kiwi
kumquat lemon lime lychee mango melon mulberry nectarine olive orange
papaya passionfruit peach pear persimmon pineapple plum pomegranate quince raspberry`)

// perPage is how many matches a page of results shows.
const perPage = 5

// search returns the words that contain q, the page-th page of them (from
// 1, clamped), its number and the number of pages.
func search(q string, page int) (found []string, shown, pages int) {
	var all []string
	for _, w := range words {
		if strings.Contains(w, strings.ToLower(q)) {
			all = append(all, w)
		}
	}
	pages = max(1, (len(all)+perPage-1)/perPage)
	shown = min(max(page, 1), pages)
	return all[min((shown-1)*perPage, len(all)):min(shown*perPage, len(all))], shown, pages
}
