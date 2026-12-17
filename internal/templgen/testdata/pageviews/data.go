// Package pageviews is a route tree with a page per verdict of the page
// check: the pages that have a view, and one page per stop.
package pageviews

import "github.com/yspoof/templstack/ui"

// Row is what a row of the list shows.
type Row struct{ ID, Title string }

var listRows = ui.NewResource1("pageviews.list", func(cx *ui.Cx, query string) ([]Row, error) {
	return []Row{{ID: "1", Title: query}}, nil
})

var countRows = ui.NewResource0("pageviews.count", func(cx *ui.Cx) (int, error) { return 1, nil })

var addRow = ui.NewProc1("pageviews.add", func(cx *ui.Cx, title string) string { return title })

var greeting = "hello"

// Signup is the form's input.
type Signup struct{ Email string }

var signup = ui.NewForm("pageviews.signup", func(cx *ui.Cx, in Signup) error { return nil })

var later = ui.NewShard0("pageviews.later", Later)

type person struct{ Name, Email string }

var people = []person{{Name: "ann", Email: "ann@example.com"}}

// Stats are counts of rows.
type Stats struct{ Posts, Drafts int }

var statsRes = ui.NewResource0("pageviews.stats", func(cx *ui.Cx) (Stats, error) { return Stats{Posts: 2, Drafts: 1}, nil })
