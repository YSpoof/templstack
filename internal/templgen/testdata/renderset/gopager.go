package renderset

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// GoPager is Pager written in Go: the same warning.
func GoPager(p rx.Signal[int], last int) templ.Component {
	p.Set(min(p.Get(), last))
	return shown(p)
}

func closeIt(open rx.Signal[bool]) { open.Set(false) }
