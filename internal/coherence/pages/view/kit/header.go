package kit

import (
	"strconv"

	"github.com/yspoof/templstack/ui"
)

// Person is what greeting returns; Header shows its Name only.
type Person struct {
	Name  string
	Email string
}

// greeting is read by Header's form as a hidden handle, by its parameters.
var greeting = ui.NewResource2("pages.greeting", func(cx *ui.Cx, title string, n int) (Person, error) {
	return Person{Name: title + " #" + strconv.Itoa(n), Email: "x@example.com"}, nil
})

// badge is read by Badge, which Header renders.
var badge = ui.NewResource1("pages.badge", func(cx *ui.Cx, n int) (int, error) { return n * 10, nil })
