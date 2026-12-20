// Package renderkeys is a route tree whose pages declare render keys, and
// one that seeds from the address with Peek and declares none.
package renderkeys

import "github.com/yspoof/templstack/ui"

// found is a search's results, as one text.
var found = ui.NewResource1("cmdrenderkeys.found", func(cx *ui.Cx, q string) (string, error) { return q, nil })

// shownDialog names the dialog the address opens.
func shownDialog(add bool, rename string) string {
	if add {
		return "add"
	}
	return rename
}
