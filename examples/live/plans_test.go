package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// knownTeam starts a test from the team as the tool starts it.
func knownTeam(t *testing.T) {
	t.Helper()
	known(t)
	resetTeam()
	t.Cleanup(resetTeam)
}

// TestPlansPage renders /plans: the plan checked, the members, the board
// placed live.
func TestPlansPage(t *testing.T) {
	knownTeam(t)
	answer := uitest.New(t, Handler()).Get("/plans")
	page := answer.Clean()
	for _, want := range []string{"live.board 0.1 live=", `<p class="saves">Saved 0 times</p>`, "remove-bob"} {
		if !strings.Contains(answer.Body, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
	if answer.Status != http.StatusOK {
		t.Errorf("status %d", answer.Status)
	}
}

// TestPlansProcedures: a plan and a member are changed or refused, with the
// reason as the answer; a refusal changes nothing.
func TestPlansProcedures(t *testing.T) {
	knownTeam(t)
	c := uitest.New(t, Handler())
	for _, step := range []struct {
		got, want string
	}{
		{uitest.Value[string](c.Call(choose, "pro")), ""},
		{uitest.Value[string](c.Call(choose, "team")), "The team plan needs an invoice address first."},
		{uitest.Value[string](c.Call(choose, "gold")), "There is no such plan."},
		{uitest.Value[string](c.Call(remove, "ann")), "The owner stays."},
		{uitest.Value[string](c.Call(remove, "bob")), ""},
	} {
		if step.got != step.want {
			t.Errorf("answer %q, want %q", step.got, step.want)
		}
	}
	if !uitest.Value[bool](c.Call(save)) {
		t.Error("save answered false")
	}
	if now := teamNow(); now.plan != "pro" || now.saves != 1 || strings.Join(now.members, ",") != "ann,cy" {
		t.Errorf("team %+v", now)
	}
}
