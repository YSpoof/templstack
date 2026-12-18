// Package books is the directory /books of the route tree.
package books

import "github.com/yspoof/templstack/ui"

// book is one entry of the shelf.
type book struct {
	ID     int
	Title  string
	Author string
}

// shelf is the data behind the pages; a real application reads a database.
var shelf = []book{
	{1, "Frankenstein", "Mary Shelley"},
	{2, "Middlemarch", "George Eliot"},
	{3, "The Time Machine", "H. G. Wells"},
}

// Entry is what the list shows of a book.
type Entry struct {
	ID    int
	Title string
}

// Detail is what a book's page shows.
type Detail struct {
	Title  string
	Author string
}

// bookList is the shelf, as the list shows it. The pages read the data
// through resources, so the server and the browser render them alike.
var bookList = ui.NewResource0("books.list", func(cx *ui.Cx) ([]Entry, error) {
	entries := make([]Entry, 0, len(shelf))
	for _, b := range shelf {
		entries = append(entries, Entry{ID: b.ID, Title: b.Title})
	}
	return entries, nil
})

// bookByID is the book with id; an id without a book fails with 404.
var bookByID = ui.NewResource1("books.byID", func(cx *ui.Cx, id int) (Detail, error) {
	for _, b := range shelf {
		if b.ID == id {
			return Detail{Title: b.Title, Author: b.Author}, nil
		}
	}
	cx.Fail(404)
	return Detail{}, nil
})
