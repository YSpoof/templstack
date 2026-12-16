// Package crossshard calls functions of another package of the module in
// expressions that read no state of their own: the server renders them.
package crossshard

import "github.com/yspoof/templstack/ui"

var cart = ui.NewShard1("templgenTest.crossCart", Cart)
