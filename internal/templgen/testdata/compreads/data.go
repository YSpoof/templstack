// Package compreads has pages whose components read resources: at page
// level and exactly, the reads join the page's reads export; otherwise the
// page navigates through the server, saying why.
package compreads

import "github.com/yspoof/templstack/ui"

// Person is what Viewer returns.
type Person struct {
	Name  string
	Email string
}

// Viewer is a resource the components of this package read by a
// parameter.
var Viewer = ui.NewResource1("compreads.viewer", func(cx *ui.Cx, id int) (Person, error) {
	return Person{Name: "p", Email: "e"}, nil
})
