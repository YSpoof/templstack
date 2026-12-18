package api

// Shelf holds a Tagged, which embeds Money, as a field.
type Shelf struct{ Item Tagged }

var shelf Shelf

// Promoted calls a method promoted from an embedded field on a field path:
// the receiver, the embedded field, is captured as a path of its own.
var Promoted = map[string]any{
	"methodPromotedPath": shelf.Item.Label(),
}
