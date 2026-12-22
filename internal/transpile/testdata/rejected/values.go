package rejected

import (
	"time"

	"github.com/a-h/templ"
)

// Post holds a field that does not travel, as an application's catalog
// row with a time.
type Post struct {
	Title     string
	CreatedAt time.Time
}

// Category holds a pointer.
type Category struct {
	Name  string
	Cover *Post
}

// PopoverOptions holds a component, which is no value.
type PopoverOptions struct {
	Title   string
	Actions templ.Component
}

// Panel is a struct of values.
type Panel struct {
	Title string
	Wide  bool
}

var (
	posts   []Post
	parents []Category
)

// Values lists structs and slices whose type keeps a field that is no
// value: each refusal names the field and says what to write.
var Values = []any{
	func() int { return len(posts) },          // want "len of []rejected.Post with the field Post.CreatedAt of type time.Time is not supported in a reactive expression; the browser holds"
	func() { _ = parents },                    // want "capturing parents of type []rejected.Category with the field Category.Cover of type *rejected.Post is not supported in a reactive expression; the browser holds"
	func() { _ = PopoverOptions{Title: "x"} }, // want "composite literal of type rejected.PopoverOptions with the field PopoverOptions.Actions of type templ.Component is not supported"
	func() { b := &Panel{}; _ = b },           // want "taking the address of a value is not supported in a reactive expression: the browser holds no pointers; pass the value"
	func() { _ = map[string]int{"a": 1} },     // want "composite literal of type map[string]int is not supported in a reactive expression; build a slice of structs"
	func() { _ = [2]int{1, 2} },               // want "composite literal of type [2]int is not supported in a reactive expression; build a slice"
	func(p Post) {},                           // want "parameter of type rejected.Post with the field Post.CreatedAt of type time.Time"
	func() int { // want "range loop over []rejected.Post with the field Post.CreatedAt of type time.Time"
		n := 0
		for range posts {
			n++
		}
		return n
	},
}
