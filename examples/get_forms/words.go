package main

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// words are what the search looks through.
var words = strings.Fields(`apple apricot avocado banana blackberry blueberry cherry coconut cranberry date
dragonfruit elderberry fig gooseberry grape grapefruit guava honeydew jackfruit kiwi
kumquat lemon lime lychee mango melon mulberry nectarine olive orange
papaya passionfruit peach pear persimmon pineapple plum pomegranate quince raspberry
redcurrant salak satsuma soursop starfruit strawberry tamarind tangerine watermelon yuzu`)

// perPage is how many words a page of results shows.
const perPage = 10

// Results is the page-th page of the words that contain the query, and the
// number of pages.
type Results struct {
	Found []string
	Pages int
}

// search finds the words that contain q (from page 1); page is clamped here,
// since the resource never sees the page's URL.
var search = ui.NewResource2("get_forms.search", func(cx *ui.Cx, q string, page int) (Results, error) {
	var all []string
	for _, w := range words {
		if strings.Contains(w, strings.ToLower(q)) {
			all = append(all, w)
		}
	}
	pages := max(1, (len(all)+perPage-1)/perPage)
	page = min(max(page, 1), pages)
	return Results{Found: all[min((page-1)*perPage, len(all)):min(page*perPage, len(all))], Pages: pages}, nil
})

// pageURL is the address of the page-th page of the results for q.
func pageURL(q string, page int) string {
	return "/?q=" + url.QueryEscape(q) + "&page=" + strconv.Itoa(page)
}
