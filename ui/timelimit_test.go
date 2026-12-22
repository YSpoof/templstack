package ui

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// The procedures of the tests of ui.TimeLimit.
var (
	limitMinute = NewProc0("uiTimeLimitTest.minute", func(*Cx) int { return 0 }, TimeLimit(3*time.Minute))
	limitNone   = NewProc0("uiTimeLimitTest.none", func(*Cx) int { return 0 }, Drop, TimeLimit(NoLimit))
	limitShards = NewProc0("uiTimeLimitTest.shards", func(*Cx) int { return 0 }, TimeLimit(1500*time.Microsecond), Refreshes(refreshesList))
	limitLong   = NewProc0("uiTimeLimitTest.long", func(*Cx) int { return 0 }, Queue, Refreshes(refreshesPosts), TimeLimit(maxTimeLimit))
)

// A declared limit travels last in the procedure's entry, in whole
// milliseconds rounded down, 0 for none; the default travels as nothing.
func TestTimeLimitInPayload(t *testing.T) {
	for _, c := range []struct {
		proc any
		want string
	}{
		{policyDefault, `["uiPolicyTest.default"]`},
		{policyDrop, `[["uiPolicyTest.drop","drop"]]`},
		{limitMinute, `[["uiTimeLimitTest.minute","overlap",180000]]`},
		{limitNone, `[["uiTimeLimitTest.none","drop",0]]`},
		{limitShards, `[["uiTimeLimitTest.shards","overlap",["uiRefreshesTest.list"],1]]`},
		{limitLong, `[["uiTimeLimitTest.long","queue",[],["uiRefreshesTest.posts"],2147483647]]`},
	} {
		got, err := render.Payload([]any{c.proc})
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("payload %s, want %s", got, c.want)
		}
	}
	// NoLimit is an untyped -1: as a Duration, one nanosecond below zero.
	if TimeLimit(-1*time.Nanosecond) != TimeLimit(NoLimit) {
		t.Error("TimeLimit(-1ns) differs from TimeLimit(NoLimit)")
	}
}

// A limit out of range and a second TimeLimit panic at declaration, naming
// the procedure, and register nothing.
func TestTimeLimitRefused(t *testing.T) {
	for _, c := range []struct {
		name  string
		opts  []ProcOption
		wants []string
	}{
		{"uiTimeLimitTest.zero", []ProcOption{TimeLimit(0)}, []string{`procedure "uiTimeLimitTest.zero"`, "ui.TimeLimit(0s) is out of range", "from 1ms to 596h31m23.647s", "ui.NoLimit"}},
		{"uiTimeLimitTest.short", []ProcOption{TimeLimit(time.Millisecond - 1)}, []string{"ui.TimeLimit(999.999µs) is out of range"}},
		{"uiTimeLimitTest.negative", []ProcOption{TimeLimit(-time.Second)}, []string{"ui.TimeLimit(-1s) is out of range"}},
		{"uiTimeLimitTest.over", []ProcOption{TimeLimit(maxTimeLimit + time.Millisecond)}, []string{"is out of range", "ui.NoLimit for no limit"}},
		{"uiTimeLimitTest.twice", []ProcOption{TimeLimit(time.Second), Drop, TimeLimit(time.Minute)}, []string{`procedure "uiTimeLimitTest.twice" is declared with 2 ui.TimeLimit; give at most one`}},
	} {
		mustPanic(t, c.name, func() { NewProc0(c.name, func(*Cx) int { return 0 }, c.opts...) }, c.wants...)
		if lookupEntry(c.name) != nil {
			t.Errorf("%s: registered despite the panic", c.name)
		}
	}
}

// The shared table's limits: NoLimit's member, and the whole numbers of
// milliseconds the browser takes are those a declaration accepts.
func TestSharedTimeLimits(t *testing.T) {
	table := readProcedures(t).TimeLimits
	if got, err := render.Payload([]any{limitNone}); err != nil || !strings.HasSuffix(got, fmt.Sprintf(",%d]]", table.NoLimit)) {
		t.Errorf("NoLimit travels as in %s (%v), the table's %d", got, err, table.NoLimit)
	}
	accepted := func(ms float64) (ok bool) {
		defer func() { ok = recover() == nil }()
		d := time.Duration(ms) * time.Millisecond
		if ms == float64(table.NoLimit) {
			d = NoLimit
		}
		TimeLimit(d).millis("procedure", "x")
		return true
	}
	numbers := 0
	for _, c := range table.Values {
		if ms, ok := c.Value.(float64); ok && ms == math.Trunc(ms) {
			numbers++
			if accepted(ms) != c.Valid {
				t.Errorf("%v: the table says valid %v", ms, c.Valid)
			}
		}
	}
	if numbers < 6 {
		t.Errorf("%d whole numbers in the table", numbers)
	}
	for _, e := range table.Entries {
		if ms, ok := e.Value[len(e.Value)-1].(float64); ok && e.Valid && !accepted(ms) {
			t.Errorf("valid entry %v holds a limit no declaration gives", e.Value)
		}
	}
}
