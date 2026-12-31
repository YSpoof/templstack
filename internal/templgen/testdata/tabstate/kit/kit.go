// Package kit declares a signal the origin's tabs share, once.
package kit

import "github.com/yspoof/templstack/rx"

// Cart is the cart's count.
var Cart = rx.NewBroadcastState("cart", 0)
