// Package kit declares handles that direct calls of its importer disagree
// with.
package kit

import "github.com/yspoof/templstack/rx"

// Playing starts from "a".
var Playing = rx.NewMemoryState("storeddisagree:playing", "a")

// Size is an int.
var Size = rx.NewSessionState("storeddisagree:size", 0)

// Cart starts from 0 in every tab.
var Cart = rx.NewBroadcastState("storeddisagree:cart", 0)
