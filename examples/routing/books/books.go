// Package books is the directory /books of the route tree.
package books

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

// find returns the book with id, and whether there is one.
func find(id int) (book, bool) {
	for _, b := range shelf {
		if b.ID == id {
			return b, true
		}
	}
	return book{}, false
}
