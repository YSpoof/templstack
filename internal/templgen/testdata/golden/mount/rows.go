// Package mount has a row that takes focus once and fills itself from a
// stream when it is first bound.
package mount

import "github.com/yspoof/templstack/ui"

// Seen counts the rows shown.
var Seen = ui.NewProc1("templgenTest.seen", func(cx *ui.Cx, title string) int { return len(title) })

// Words sends the words of a title.
var Words = ui.NewStream1("templgenTest.words", func(cx *ui.Cx, title string, send func(string) error) error { return send(title) })
