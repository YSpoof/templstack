// Package thing is the directory /thing of the route tree.
package thing

import "github.com/yspoof/templstack/ui"

// thing returns the thing called name, "" for a name this example does not
// know.
var thing = ui.NewResource1("statuses.thing", func(cx *ui.Cx, name string) (string, error) {
	switch name {
	case "kettle", "lamp":
		return name, nil
	}
	return "", nil
})
