// Package item is an int directory parameter.
package item

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:param n int

// Edit does not take the directory's parameter, which still has to be an
// int for its URL to match.
//
//templstack:page
func Edit() templ.Component { return templ.Text("item.Edit") }
