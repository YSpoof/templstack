package tabstate

import "github.com/yspoof/templstack/ui"

var rows = ui.NewResource1("templgenTest.tabRows", func(cx *ui.Cx, all bool) ([]string, error) { return nil, nil })

var note = ui.NewShard1("templgenTest.tabNote", Note)
