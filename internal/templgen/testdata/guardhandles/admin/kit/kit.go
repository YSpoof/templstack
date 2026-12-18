// Package kit is behind admin's middleware.
package kit

import "github.com/yspoof/templstack/ui"

// Person is what Viewer returns.
type Person struct{ Name, Email string }

// Viewer is a resource of a guarded package.
var Viewer = ui.NewResource0("kit.viewer", func(cx *ui.Cx) (Person, error) { return Person{}, nil })

// Secret is a shard of a guarded package: a request for it runs admin's
// middleware, and ui refuses to place it in a render that did not.
var Secret = ui.NewShard1("kit.secret", Plain)
