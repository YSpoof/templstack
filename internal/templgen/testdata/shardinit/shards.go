// Package shardinit has a page per shard declared in an init function, the
// shape a shard takes when its component or a procedure's options refer to
// it: readable when its name and words are constants, refused otherwise.
package shardinit

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

// pause is a constant duration.
const pause = 300 * time.Millisecond

// listName is a constant name.
const listName = "shardinit.list"

// list refreshes itself: set in init among other statements, its address
// taken by a procedure's Refreshes and by Invalidate, options in any
// order.
var list ui.Shard0

// board is set in init; a procedure's Refreshes takes its address with
// another shard's.
var board ui.Shard0

// named is set in init with a name that is not a constant.
var named ui.Shard0

// slowly is set in init with a Debounce whose duration is not a constant.
var slowly ui.Shard0

// optioned is set in init with an option a helper makes.
var optioned ui.Shard0

// nested is set inside an if of an init.
var nested ui.Shard0

// handed is set in init, and its address goes to a function of the package,
// which may assign it.
var handed ui.Shard0

// late is set by a function literal of a package variable, which an init
// does not run.
var late ui.Shard0

// limited has a constant TimeLimit; lifted NoLimit; unbound a TimeLimit
// whose duration is not a constant.
var limited, lifted, unbound ui.Shard0

// delay is a variable, not a constant.
var delay = 300 * time.Millisecond

func init() {
	count := 0
	count++
	list = ui.NewShard0(listName, List, ui.Live(), ui.Debounce(pause))
	board = ui.NewShard0("shardinit.board", List, ui.Every(2*time.Second), ui.Debounce(pause))
	named = ui.NewShard0(nameOf(count), List)
	slowly = ui.NewShard0("shardinit.slowly", List, ui.Debounce(delay))
	optioned = ui.NewShard0("shardinit.optioned", List, steady())
	if count > 0 {
		nested = ui.NewShard0("shardinit.nested", List)
	}
	handed = ui.NewShard0("shardinit.handed", List)
	keep(&handed)
	limited = ui.NewShard0("shardinit.limited", List, ui.Live(), ui.TimeLimit(pause), ui.Every(2*time.Second))
	lifted = ui.NewShard0("shardinit.lifted", List, ui.TimeLimit(ui.NoLimit))
	unbound = ui.NewShard0("shardinit.unbound", List, ui.TimeLimit(delay))
}

var setLate = func() { late = ui.NewShard0("shardinit.late", List) }

func nameOf(n int) string { return "shardinit.named" + string(rune('0'+n)) }

func steady() ui.ShardOption { return ui.Every(2 * time.Second) }

func keep(s *ui.Shard0) { _ = s }

// add refreshes list and board: their addresses go to Refreshes.
var add = ui.NewProc0("shardinit.add", func(cx *ui.Cx) bool {
	cx.Refresh(list)
	ui.Invalidate(&list)
	return true
}, ui.Refreshes(&list, &board))
