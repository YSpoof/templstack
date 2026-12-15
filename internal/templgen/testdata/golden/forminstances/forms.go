// Package forminstances renders one form per row, each an instance with
// the row's key (ui.Form.At): its attributes, error, values and pending
// state, on the server and in the browser.
package forminstances

import "github.com/yspoof/templstack/ui"

type Rename struct{ Title string }

type Row struct{ ID, Title string }

var rename = ui.NewForm("templgenTest.rename", func(cx *ui.Cx, in Rename) error { return nil })
