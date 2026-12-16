package main

import (
	"slices"
	"sync"

	"github.com/yspoof/templstack/ui"
)

// board shows the team's plan, saves and members on /plans. It is live:
// each procedure that changes the team calls ui.Invalidate(board), and
// every window showing it renders it again, the caller's too, often before
// the call's answer arrives. Its procedures refer to it and it to them, so
// it is assigned in init, or Go would stop with an initialization cycle.
var board ui.Shard0

func init() { board = ui.NewShard0("live.board", Board, ui.Live()) }

// plans are the plans a team may choose.
var plans = []string{"basic", "pro", "team"}

// owner is the member who cannot be removed.
const owner = "ann"

// team is the one team the tool shows, kept in memory.
var team struct {
	sync.Mutex
	plan    string
	saves   int
	members []string
}

func init() { resetTeam() }

// resetTeam puts the team as the tool starts it.
func resetTeam() {
	team.Lock()
	defer team.Unlock()
	team.plan, team.saves, team.members = "basic", 0, []string{owner, "bob", "cy"}
}

// teamState is the team as a render reads it.
type teamState struct {
	plan    string
	saves   int
	members []string
}

// teamNow returns a copy of the team, for a render.
func teamNow() teamState {
	team.Lock()
	defer team.Unlock()
	return teamState{team.plan, team.saves, slices.Clone(team.members)}
}

// answering runs in each procedure of the board just before it answers. A
// test holds it there to render the board again during the call, as a
// change in another window does.
var answering = func() {}

// choose sets the team's plan. Its argument comes from the browser, so it
// is checked here; the team plan is refused, with the reason as the answer.
var choose = ui.NewProc1("live.choose", func(cx *ui.Cx, plan string) string {
	defer answering()
	switch {
	case !slices.Contains(plans, plan):
		return "There is no such plan."
	case plan == "team":
		return "The team plan needs an invoice address first."
	}
	team.Lock()
	team.plan = plan
	team.Unlock()
	ui.Invalidate(board)
	return ""
})

// save counts a save and answers true.
var save = ui.NewProc0("live.save", func(cx *ui.Cx) bool {
	defer answering()
	team.Lock()
	team.saves++
	team.Unlock()
	ui.Invalidate(board)
	return true
})

// remove removes a member; the owner stays, with the reason as the answer.
var remove = ui.NewProc1("live.remove", func(cx *ui.Cx, member string) string {
	defer answering()
	if member == owner {
		return "The owner stays."
	}
	team.Lock()
	team.members = slices.DeleteFunc(team.members, func(m string) bool { return m == member })
	team.Unlock()
	ui.Invalidate(board)
	return ""
})
