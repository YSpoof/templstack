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

// twice is a helper that calls f twice during the render.
func twice(f func() int) int { return 2 * f() }
