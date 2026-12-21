// Package renderkeys is a route tree of pages that declare URL state and
// read it where the browser follows it or does not: a key read where the
// browser does not follow it is a render key.
package renderkeys

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

var items = ui.NewResource1("renderkeys.items", func(cx *ui.Cx, page int) ([]string, error) { return []string{"a"}, nil })

var cards = ui.NewShard1("renderkeys.cards", Cards)

// offset is a helper that reads the page's signal.
func offset(page rx.Signal[int]) int { return (page.Get() - 1) * 10 }

// found is a search's results, as one text.
var found = ui.NewResource1("renderkeys.found", func(cx *ui.Cx, q string) (string, error) { return q, nil })

// plusOne is a helper of a seed.
func plusOne(n int) int { return n + 1 }

// pick is a helper that returns one of rows.
func pick(rows []rx.Signal[int], i int) rx.Signal[int] { return rows[i] }

// shownDialog names the dialog the address opens.
func shownDialog(add bool, rename string) string {
	if add {
		return "add"
	}
	return rename
}

// twice is a helper that calls f twice during the render.
func twice(f func() int) int { return 2 * f() }

// stepOptions are the options of a list of steps, the current one a signal.
type stepOptions struct {
	Step rx.Signal[int]
	Edit bool
}
