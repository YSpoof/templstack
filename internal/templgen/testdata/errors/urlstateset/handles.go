package urlstateset

import (
	"context"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// search is the key the layout and the error page share.
var search = rx.NewQueryState("search", "")

var results = ui.NewShard1("templgenTest.urlStateSet", Results)

var counter = ui.NewShard2("templgenTest.urlStateSetCounter", Counter)

// inline is a shard of a literal, which sets its argument.
var inline = ui.NewShard1("templgenTest.urlStateSetInline", func(n rx.Signal[int]) templ.Component {
	n.Set(4)
	return shown(n)
})

type pagerProps struct{ Page, Other rx.Signal[int] }

func clampPage(p rx.Signal[int], last int) {
	if q := p; q.Get() > last {
		q.Set(last)
	}
}

// clamped sets its second parameter through clampPage.
func clamped(last int, p rx.Signal[int]) int {
	clampPage(p, last)
	return p.Get()
}

func clearFlag(on rx.Signal[bool]) { on.Set(false) }

func reads(p rx.Signal[int]) int { return p.Get() }

// GoPager is a component written in Go that sets its parameter.
func GoPager(p rx.Signal[int]) templ.Component {
	p.Set(1)
	return shown(p)
}

// writer sets its parameter when it renders.
func writer(p rx.Signal[int]) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		p.Set(2)
		return nil
	})
}
