// Package other is a second route tree for the tests of package uitest: a
// client of one tree's handler does not reach another tree's names.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/other
package other

import "github.com/yspoof/templstack/ui"

// Ping answers "pong".
var Ping = ui.NewProc0("other.ping", func(cx *ui.Cx) string { return "pong" })
