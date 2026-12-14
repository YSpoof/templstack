// Package share is feature code outside both trees. The root of lan
// attaches it (//templstack:attach), so its procedure belongs to lan and
// is served by lan's handler only; without the directive no handler would
// serve it.
package share

import "github.com/yspoof/templstack/ui"

// Open answers the LAN page.
var Open = ui.NewProc1("share.open", func(cx *ui.Cx, token string) string { return "Opened " + token + "." })
