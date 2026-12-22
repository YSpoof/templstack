package statekey

import "github.com/yspoof/templstack/rx"

// bad has a key outside the rule.
var bad = rx.NewQueryState("_x", "")
