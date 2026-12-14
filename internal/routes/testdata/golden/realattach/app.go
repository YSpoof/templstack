//templstack:attach github.com/yspoof/templstack/internal/routes/testdata/attachlib/realfeature

// Package realattach is a tree of the real ui that attaches a feature
// package at its root and imports a library with templates; reallan is the
// second tree beside it (handlertest: TestTreesOnTwoServers).
package realattach

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/attachlib/reallib"
	"github.com/yspoof/templstack/ui"
)

var (
	ping  = ui.NewProc0("realattach.ping", func(*ui.Cx) string { return "attach" })
	clock = ui.NewShard0("realattach.clock", func() templ.Component { return templ.Raw("clock") })
	feed  = ui.NewStream0("realattach.feed", func(cx *ui.Cx, send func(string) error) error { return send("item") })
	note  = ui.NewForm("realattach.note", func(cx *ui.Cx, in struct{ Text string }) error { return nil })
)

//templstack:page
func Home() templ.Component { return reallib.Card() }
