// Package ariastates is a route tree whose view writes ARIA states with a
// value: aria-busy from a shard's Pending with strconv.FormatBool,
// aria-current from a comparison with If.
package ariastates

import "github.com/yspoof/templstack/ui"

var results = ui.NewShard0("ariastates.results", Results)
