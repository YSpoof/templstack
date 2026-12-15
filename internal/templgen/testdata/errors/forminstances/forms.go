package forminstances

import "github.com/yspoof/templstack/ui"

type Rename struct{ Title string }

var rename = ui.NewForm("templgenTest.badRename", func(cx *ui.Cx, in Rename) error { return nil })
