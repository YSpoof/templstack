// Package passedfields has pages whose views read resources and pass their
// results whole to components: a field counts as read when a component the
// value is passed to reads it, or every field when the generator cannot
// read the callee.
package passedfields

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/templgen/testdata/passedfields/kit"
	"github.com/yspoof/templstack/ui"
)

// Shelf holds a track, passed on to kit.Row as a field.
type Shelf struct {
	Name string
	Top  kit.Track
}

// Deal is passed whole to a shard placement.
type Deal struct {
	Item, Price string
}

// Local is passed whole to a component of this package.
type Local struct {
	Label, Note string
}

var (
	cards  = ui.NewResource0("passedfields.cards", func(cx *ui.Cx) ([]kit.Card, error) { return nil, nil })
	shelf  = ui.NewResource0("passedfields.shelf", func(cx *ui.Cx) (Shelf, error) { return Shelf{}, nil })
	deal   = ui.NewResource0("passedfields.deal", func(cx *ui.Cx) (Deal, error) { return Deal{}, nil })
	local  = ui.NewResource0("passedfields.local", func(cx *ui.Cx) (Local, error) { return Local{}, nil })
	top    = ui.NewResource0("passedfields.top", func(cx *ui.Cx) (kit.Card, error) { return kit.Card{}, nil })
	secret = ui.NewResource0("passedfields.secret", func(cx *ui.Cx) (kit.Secret, error) { return kit.Secret{}, nil })
)

var dealShard = ui.NewShard1("passedfields.deal", dealView)

func dealView(d Deal) templ.Component { return templ.Raw(d.Item) }
