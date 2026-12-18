package main

import (
	"slices"
	"strings"
	"sync"

	"github.com/yspoof/templstack/ui"
)

// Row is a row of the shelf; Rename is what its form sends.
type (
	Row    struct{ ID, Title string }
	Rename struct{ Title string }
)

// shelf is the rows, each renamed by its own instance of renameRow, the
// form placed once per row with renameRow.At(row.ID): a stand-in for a
// database.
var shelf = struct {
	sync.Mutex
	rows []Row
}{rows: []Row{{"1", "Milk"}, {"2", "Bread"}, {"3", "Eggs"}}}

// renameRow renames the row its instance was placed for. The key comes
// back from the visitor: it is checked like any input.
var renameRow = ui.NewForm("forms.renameRow", func(cx *ui.Cx, in Rename) error {
	title := strings.TrimSpace(in.Title)
	if title == "" || len(title) > 40 {
		return ui.Invalid("Title", "is required, at most 40 characters")
	}
	shelf.Lock()
	defer shelf.Unlock()
	i := slices.IndexFunc(shelf.rows, func(r Row) bool { return r.ID == cx.FormKey() })
	if i < 0 {
		return ui.Invalid("", "no such row")
	}
	shelf.rows[i].Title = title
	cx.Stay(ui.KeepValues)
	return nil
})

// shelved reads the rows.
var shelved = ui.NewResource0("forms.shelved", func(cx *ui.Cx) ([]Row, error) {
	shelf.Lock()
	defer shelf.Unlock()
	return slices.Clone(shelf.rows), nil
})
