// Package item is an int directory parameter whose layout takes it, with an
// error page of its own.
package item

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:param id int

//templstack:layout
func Layout(id int) templ.Component { return templ.Layout("item.Layout(" + strconv.Itoa(id) + ")") }

//templstack:page
func Show(id int) templ.Component { return templ.Text("item.Show " + strconv.Itoa(id)) }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("item.Oops " + strconv.Itoa(status)) }
