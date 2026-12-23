// Package layoutframe is a layout that uses one key of URL state per shape,
// and a page that reads them all in a statement, so each is a render key:
// which of them the layout's frame counts (TestLayoutFrameCountsAKey).
package layoutframe

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// The keys, named after what the layout does with them.
var (
	text             = rx.NewQueryState("text", "")
	attribute        = rx.NewQueryState("attribute", "")
	toggle           = rx.NewQueryState("toggle", "")
	box              = rx.NewQueryState("box", "")
	check            = rx.NewQueryFlagState("check")
	derivedText      = rx.NewQueryState("derivedText", "")
	handler          = rx.NewQueryState("handler", "")
	followedByCallee = rx.NewQueryState("followedByCallee", "")
	textInABlock     = rx.NewQueryState("textInABlock", "")

	statement      = rx.NewQueryState("statement", "")
	argument       = rx.NewQueryState("argument", "")
	resource       = rx.NewQueryState("resource", "")
	block          = rx.NewQueryState("block", "")
	blockOnDerived = rx.NewQueryState("blockOnDerived", "")
	elseIf         = rx.NewQueryState("elseIf", "")
	static         = rx.NewQueryState("static", "")
	readInABlock   = rx.NewQueryState("readInABlock", "")
	givenInABlock  = rx.NewQueryState("givenInABlock", "")
	selected       = rx.NewQueryState("selected", "")
	area           = rx.NewQueryState("area", "")
	selectInCallee = rx.NewQueryState("selectInCallee", "")
	blockInCallee  = rx.NewQueryState("blockInCallee", "")
	shard          = rx.NewQueryState("shard", "")
	className      = rx.NewQueryState("className", "")
	conditional    = rx.NewQueryState("conditional", "")
	spread         = rx.NewQueryState("spread", "")
	goComponent    = rx.NewQueryState("goComponent", "")
)

// found is a resource, island a shard.
var (
	found  = ui.NewResource1("layoutframe.found", func(cx *ui.Cx, q string) (string, error) { return q, nil })
	island = ui.NewShard1("layoutframe.island", Island)
)

// titled returns attributes that write s's value.
func titled(s rx.Signal[string]) templ.Attributes { return templ.Attributes{"title": s.Get()} }

// shows is a component written in Go.
func shows(s rx.Signal[string]) templ.Component { return templ.Raw(templ.EscapeString(s.Get())) }
