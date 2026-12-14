package main

import (
	"net/url"
	"strconv"
	"strings"
)

// words are what the search looks through.
var words = strings.Fields(`apple apricot avocado banana blackberry blueberry cherry coconut cranberry date
dragonfruit elderberry fig gooseberry grape grapefruit guava honeydew jackfruit kiwi
kumquat lemon lime lychee mango melon mulberry nectarine olive orange
papaya passionfruit peach pear persimmon pineapple plum pomegranate quince raspberry
redcurrant salak satsuma soursop starfruit strawberry tamarind tangerine watermelon yuzu`)

// perPage is how many words a page of results shows.
const perPage = 10

// search returns the words that contain q, the page-th page of them (from
// 1), and the number of pages.
func search(q string, page int) (found []string, pages int) {
	var all []string
	for _, w := range words {
		if strings.Contains(w, strings.ToLower(q)) {
			all = append(all, w)
		}
	}
	pages = max(1, (len(all)+perPage-1)/perPage)
	page = min(max(page, 1), pages)
	return all[min((page-1)*perPage, len(all)):min(page*perPage, len(all))], pages
}

// pageOf reads the page number of the query, 1 when absent or not one.
func pageOf(text string) int {
	n, err := strconv.Atoi(text)
	if err != nil || n < 1 {
		return 1
	}
	return n
}

// pageURL is the address of the page-th page of the results for q.
func pageURL(q string, page int) string {
	return "/?" + url.Values{"q": {q}, "page": {strconv.Itoa(page)}}.Encode()
}
