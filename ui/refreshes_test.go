package ui

import (
	"slices"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The shards and declarations of the tests of ui.Refreshes.
var (
	refreshesList    = NewShard0("uiRefreshesTest.list", func() templ.Component { return templ.Raw("") })
	refreshesSummary = NewShard0("uiRefreshesTest.summary", func() templ.Component { return templ.Raw("") })

	refreshesAdd  = NewProc1("uiRefreshesTest.add", func(cx *Cx, s string) string { return s }, Refreshes(refreshesList, refreshesSummary))
	refreshesDrop = NewProc0("uiRefreshesTest.drop", func(cx *Cx) int { return 0 }, Drop, Refreshes(refreshesList))

	// refreshesPosts is a resource the declarations below name, beside a
	// shard or alone.
	refreshesPosts = NewResource1("uiRefreshesTest.posts", func(cx *Cx, page int) (string, error) { return "", nil })
	refreshesBoth  = NewProc0("uiRefreshesTest.both", func(cx *Cx) int { return 0 }, Refreshes(refreshesPosts, refreshesList))
	refreshesRes   = NewProc0("uiRefreshesTest.res", func(cx *Cx) int { return 0 }, Queue, Refreshes(&refreshesPosts))

	// refreshesLate is assigned in init, as a shard whose component calls
	// a procedure that refreshes it must be: the declaration takes its
	// address.
	refreshesLate     Shard0
	refreshesLateProc = NewProc0("uiRefreshesTest.late", func(cx *Cx) int { return 0 }, Refreshes(&refreshesLate))

	// refreshesNever is never assigned: its declaration panics at first
	// use.
	refreshesNever Shard1[int]
	_              = NewProc0("uiRefreshesTest.never", func(*Cx) int { return 0 }, Refreshes(&refreshesNever))
)

func init() {
	refreshesLate = NewShard0("uiRefreshesTest.lateList", func() templ.Component { return templ.Raw("") })
}

// Scenarios "Procedure entry" and "Declaration with a policy": a declared
// procedure's entry is [NAME, POLICY, SHARDS], the policy written out.
func TestRefreshesInPayload(t *testing.T) {
	for _, c := range []struct {
		proc any
		want string
	}{
		{refreshesAdd, `[["uiRefreshesTest.add","overlap",["uiRefreshesTest.list","uiRefreshesTest.summary"]]]`},
		{refreshesDrop, `[["uiRefreshesTest.drop","drop",["uiRefreshesTest.list"]]]`},
		{refreshesLateProc, `[["uiRefreshesTest.late","overlap",["uiRefreshesTest.lateList"]]]`},
		{policyDrop, `[["uiPolicyTest.drop","drop"]]`},
		{refreshesBoth, `[["uiRefreshesTest.both","overlap",["uiRefreshesTest.list"],["uiRefreshesTest.posts"]]]`},
		{refreshesRes, `[["uiRefreshesTest.res","queue",[],["uiRefreshesTest.posts"]]]`},
	} {
		got, err := render.Payload([]any{c.proc})
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("payload %s, want %s", got, c.want)
		}
	}
	if got := lookupProc("uiRefreshesTest.drop"); got.policy != Drop || !slices.Equal(got.refreshes().shards, []string{"uiRefreshesTest.list"}) {
		t.Errorf("drop: policy %v, refreshes %v", got.policy, got.refreshes())
	}
}

// Scenarios "Refreshes without a shard", "A shard named twice", "Refreshes
// given twice" and "Shard not created yet": each panics at declaration,
// naming the procedure or form, and registers nothing.
func TestRefreshesRefused(t *testing.T) {
	var zero Shard0
	type input struct{ Name string }
	ok := func(*Cx, input) error { return nil }
	for _, c := range []struct {
		name    string
		declare func()
		wants   []string
	}{
		{"uiRefreshesTest.none", func() { NewProc0("uiRefreshesTest.none", func(*Cx) int { return 0 }, Refreshes()) }, []string{`procedure "uiRefreshesTest.none"`, "names no shard"}},
		{"uiRefreshesTest.twice", func() {
			NewProc0("uiRefreshesTest.twice", func(*Cx) int { return 0 }, Refreshes(refreshesList), Refreshes(refreshesSummary))
		}, []string{`procedure "uiRefreshesTest.twice"`, "ui.Refreshes is given 2 times"}},
		{"uiRefreshesTest.duplicate", func() {
			NewProc0("uiRefreshesTest.duplicate", func(*Cx) int { return 0 }, Refreshes(refreshesList, refreshesList))
		}, []string{`procedure "uiRefreshesTest.duplicate"`, `names shard "uiRefreshesTest.list" twice`}},
		{"uiRefreshesTest.zero", func() { NewProc0("uiRefreshesTest.zero", func(*Cx) int { return 0 }, Refreshes(zero)) }, []string{`procedure "uiRefreshesTest.zero"`, "not created yet", "ui.Refreshes(&list)"}},
		{"uiRefreshesTest.formTwice", func() { NewForm("uiRefreshesTest.formTwice", ok, Refreshes(refreshesList), Refreshes(refreshesList)) }, []string{`form "uiRefreshesTest.formTwice"`, "given 2 times"}},
		{"uiRefreshesTest.formNone", func() { NewForm("uiRefreshesTest.formNone", ok, Refreshes()) }, []string{`form "uiRefreshesTest.formNone"`, "names no shard"}},
		{"uiRefreshesTest.zeroResource", func() {
			NewProc0("uiRefreshesTest.zeroResource", func(*Cx) int { return 0 }, Refreshes(Resource0[int]{}))
		}, []string{`procedure "uiRefreshesTest.zeroResource"`, "a resource that is not created yet"}},
		{"uiRefreshesTest.resourceTwice", func() {
			NewForm("uiRefreshesTest.resourceTwice", ok, Refreshes(refreshesPosts, refreshesList, refreshesPosts))
		}, []string{`form "uiRefreshesTest.resourceTwice"`, `names resource "uiRefreshesTest.posts" twice`}},
		{"uiRefreshesTest.policies", func() {
			NewProc0("uiRefreshesTest.policies", func(*Cx) int { return 0 }, Drop, Refreshes(refreshesList), Queue)
		}, []string{"2 policies"}},
	} {
		mustPanic(t, c.name, c.declare, c.wants...)
		if lookupEntry(c.name) != nil || lookupForm(c.name) != nil {
			t.Errorf("%s: registered despite the panic", c.name)
		}
	}
}

// Scenario "Shard assigned in init": a shard passed by address is read at
// first use; one still not created then panics there, naming the
// procedure.
func TestRefreshesResolvedLate(t *testing.T) {
	if got := lookupProc("uiRefreshesTest.late").refreshes().shards; !slices.Equal(got, []string{"uiRefreshesTest.lateList"}) {
		t.Errorf("late: %v", got)
	}
	mustPanic(t, "never", func() { lookupProc("uiRefreshesTest.never").refreshes() }, `procedure "uiRefreshesTest.never"`, "not created yet")
	// The panic repeats: every use of the declaration fails the same way.
	mustPanic(t, "never again", func() { lookupProc("uiRefreshesTest.never").refreshes() }, "not created yet")
}

// The shared table's limit and entries: what the server writes is a valid
// entry of browser/testdata/procedures.json.
func TestSharedSingleFlight(t *testing.T) {
	table := readProcedures(t)
	if table.SingleFlight.MaxRiders != maxRiders || table.SingleFlight.MaxResourceSets != maxResourceSets {
		t.Errorf("maxRiders %d and maxResourceSets %d, the server's %d and %d", table.SingleFlight.MaxRiders, table.SingleFlight.MaxResourceSets, maxRiders, maxResourceSets)
	}
	if len(table.SingleFlight.Entries) < 8 {
		t.Errorf("%d entries", len(table.SingleFlight.Entries))
	}
	for _, e := range table.SingleFlight.Entries {
		names, ok := e.Value[len(e.Value)-1].([]any)
		if !e.Valid || !ok {
			continue
		}
		for _, n := range names {
			if s, _ := n.(string); !namePattern.MatchString(s) {
				t.Errorf("valid entry %v holds the name %v, which no shard has", e.Value, n)
			}
		}
	}
}
