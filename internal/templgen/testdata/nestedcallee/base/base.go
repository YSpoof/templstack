// Package base holds a view type and a shard that the components of
// another package read and place for the pages of a third.
package base

import "github.com/yspoof/templstack/ui"

// Item is a view type: Show shows Title, kit.ShowNote shows Note; Extra is
// shown by no component.
type Item struct {
	Title, Note, Extra string
}

// Spot is a shard that kit.Place places.
var Spot = ui.NewShard1("nestedcallee.spot", SpotBody)
