// Package rowstate sets per-row state after a procedure call or a
// resource read: the generator warns, as the row may have moved while the
// call waited.
package rowstate

import "github.com/yspoof/templstack/ui"

// Pick answers the channel a peer shows.
var Pick = ui.NewProc1("templgenTest.rowstatePick", func(cx *ui.Cx, id int) string { return "a" })

// Name answers the name of a row a block keeps by key.
var Name = ui.NewProc1("templgenTest.rowstateName", func(cx *ui.Cx, id string) string { return id })

// Price is a resource a handler reads, which waits for its answer.
var Price = ui.NewResource1("templgenTest.rowstatePrice", func(cx *ui.Cx, id int) (string, error) { return "1", nil })
