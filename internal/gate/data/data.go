// Package data holds the views and the resources of the gate pages
// (internal/gate): deterministic data generated in memory, so a
// measurement runs no database and reads only what the pages show.
package data

import (
	"fmt"
	"strconv"

	"github.com/yspoof/templstack/ui"
)

// RowView is one rich row of the list page: close to the row of the
// client rendering spike, with nothing a template does not show.
type RowView struct {
	ID     string
	Title  string
	Author string
	Date   string // a date already formatted as text
	Count  int
	Flag   bool
	TagA   string
	TagB   string
}

// ItemView is the detail page's item.
type ItemView struct {
	ID       string
	Title    string
	Author   string
	Editor   string
	Created  string
	Updated  string
	Status   string
	Count    int
	Rating   int
	Flag     bool
	Category string
	Summary  string
	Body     string
}

// Small is the small page's one value.
type Small struct{ Greeting string }

var (
	titles   = []string{"Quarterly report", "Server move", "Café menu & prices", "Invoice <draft>", "Hiring plan", "Roadmap \"Q3\"", "Office plants", "Backup check"}
	authors  = []string{"Ana Souza", "Bruno Lima", "Carla Dias", "Davi Rocha", "Elisa Prado"}
	tags     = []string{"finance", "ops", "people", "design", "security", "planning"}
	statuses = []string{"open", "late", "done", "review"}
)

// makeRows builds n deterministic rows.
func makeRows(n int) []RowView {
	rows := make([]RowView, n)
	for i := range rows {
		rows[i] = RowView{
			ID:     strconv.Itoa(1000 + i),
			Title:  titles[i%len(titles)] + " " + strconv.Itoa(i),
			Author: authors[i%len(authors)],
			Date:   fmt.Sprintf("2026-%02d-%02d", 1+i%12, 1+i%28),
			Count:  (i * 7919) % 1000,
			Flag:   i%3 == 0,
			TagA:   tags[i%len(tags)],
			TagB:   tags[(i/2+1)%len(tags)],
		}
	}
	return rows
}

// makeItem builds the item id.
func makeItem(id int) ItemView {
	return ItemView{
		ID:       strconv.Itoa(id),
		Title:    titles[id%len(titles)] + " " + strconv.Itoa(id),
		Author:   authors[id%len(authors)],
		Editor:   authors[(id+1)%len(authors)],
		Created:  fmt.Sprintf("2026-%02d-%02d", 1+id%12, 1+id%28),
		Updated:  fmt.Sprintf("2026-%02d-%02d", 1+(id+3)%12, 1+(id+5)%28),
		Status:   statuses[id%len(statuses)],
		Count:    (id * 7919) % 1000,
		Rating:   1 + id%5,
		Flag:     id%2 == 1,
		Category: tags[id%len(tags)],
		Summary:  "A short summary of the item, as a list would show it.",
		Body: "The item holds a paragraph of text, as a detail page shows one: it says what the item is, " +
			"who worked on it, what changed since the last review and what the next step is. " +
			"The text is long enough to weigh as a real paragraph does, and it holds a few characters " +
			"that HTML escapes: <tags>, \"quotes\" & ampersands.",
	}
}

// List answers the n rows of the list page.
var List = ui.NewResource1("rows.list", func(cx *ui.Cx, n int) ([]RowView, error) {
	return makeRows(min(max(n, 0), 100000)), nil
})

// Item answers the item of the detail page.
var Item = ui.NewResource1("rows.item", func(cx *ui.Cx, id int) (ItemView, error) {
	return makeItem(id), nil
})

// Greeting answers the small page's value.
var Greeting = ui.NewResource0("small.greeting", func(cx *ui.Cx) (Small, error) {
	return Small{Greeting: "Hello from the small page"}, nil
})
