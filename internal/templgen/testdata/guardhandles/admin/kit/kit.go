// Package kit is behind admin's middleware.
package kit

import "github.com/yspoof/templstack/ui"

// Person is what Viewer returns.
type Person struct{ Name, Email string }

// Viewer is a resource of a guarded package.
var Viewer = ui.NewResource0("kit.viewer", func(cx *ui.Cx) (Person, error) { return Person{}, nil })
