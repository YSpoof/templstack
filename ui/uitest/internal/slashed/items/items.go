// Package items is the parameter route /items/{id}/ of the tree slashed
// and its resources, which every visitor reads.
package items

import (
	"strconv"

	"github.com/yspoof/templstack/ui"
)

// Detail is the detail of the item id.
var Detail = ui.NewResource1("slashed.detail", func(cx *ui.Cx, id int) (string, error) {
	return "the detail of item " + strconv.Itoa(id), nil
})

// Where is the path of the request the resource runs with and its path
// value id.
var Where = ui.NewResource0("slashed.where", func(cx *ui.Cx) (string, error) {
	return cx.Request().URL.Path + " " + cx.Request().PathValue("id"), nil
})
