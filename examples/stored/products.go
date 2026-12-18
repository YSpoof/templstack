package main

import (
	"fmt"
	"slices"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// product is one card of the listing.
type product struct {
	ID, Name string
}

// products is the catalogue: the server's own data.
var products = []product{
	{"p1", "Kettle"}, {"p2", "Teapot"}, {"p3", "Mug"},
	{"p4", "Grinder"}, {"p5", "Scale"}, {"p6", "Filter"},
}

// catalogue is the products, for the listing page.
var catalogue = ui.NewResource0("stored.catalogue", func(cx *ui.Cx) ([]product, error) {
	return products, nil
})

// grid is the favourites page's shard. Its argument is a storage signal,
// whose value only the browser knows, so the page places it with Defer: the
// browser's request carries the stored ids.
var grid = ui.NewShard1("stored.grid", Grid)

// favorite returns the products whose ids are in ids, in catalogue order.
// ids come from the visitor's browser: unknown ids are ignored.
func favorite(ids []string) []product {
	var out []product
	for _, p := range products {
		if slices.Contains(ids, p.ID) {
			out = append(out, p)
		}
	}
	return out
}

// syncFavorites stands for keeping the favourites with an account. The ids
// are the visitor's input: at most 100, each a known product, counted once.
var syncFavorites = ui.NewProc1("stored.sync", func(cx *ui.Cx, ids []string) string {
	if len(ids) > 100 {
		return "Too many favourites."
	}
	return fmt.Sprintf("Saved %d favourites.", len(favorite(ids)))
})

// has reports whether ids holds id; pressed is its text for aria-pressed.
// Both run in the browser too, so they use what expressions translate.
func has(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func pressed(ids []string, id string) string {
	if has(ids, id) {
		return "true"
	}
	return "false"
}

// toggle returns a new slice: ids without id when it holds it, with id
// added otherwise.
func toggle(ids []string, id string) []string {
	for i, x := range ids {
		if x == id {
			return rx.Without(ids, i)
		}
	}
	return rx.Append(ids, id)
}
