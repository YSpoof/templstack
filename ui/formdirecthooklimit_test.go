package ui

import (
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// The direct forms of the tests of DirectUpload's HookLimit.
var (
	hookLimitForm   = NewForm("formsDirectHookLimit", saveDirect, Direct(DirectUpload{Begin: directHooks.Begin, Complete: directHooks.Complete, Abort: directHooks.Abort, HookLimit: 2*time.Minute + 1500*time.Microsecond}))
	hookLimitFree   = NewForm("formsDirectHookLimitFree", saveDirect, Direct(DirectUpload{Begin: directHooks.Begin, Complete: directHooks.Complete, Abort: directHooks.Abort, HookLimit: NoLimit}), TimeLimit(time.Minute))
	hookLimitAction = NewForm("formsDirectHookLimitAction", saveDirect, Direct(DirectUpload{Begin: directHooks.Begin, Complete: directHooks.Complete, Abort: directHooks.Abort, HookLimit: time.Millisecond}), Action("/upload"))
)

// A form's hook limit is the tenth member of its marker and of its
// descriptor, in whole milliseconds, 0 for NoLimit; the default writes
// nothing (formsDirect, formsDirectNoSign).
func TestDirectHookLimitMember(t *testing.T) {
	_, _, _ = hookLimitForm, hookLimitFree, hookLimitAction
	cover := []string{"Cover", "Files"}
	for _, c := range []struct {
		name   string
		marker []any
		wire   []any
	}{
		{"formsDirectHookLimit", []any{"formsDirectHookLimit", 0, "", cover, []string{}, []string{}, []string{}, nil, nil, 120001}, []any{"formsDirectHookLimit", false, 0, cover, nil, nil, nil, nil, nil, 120001}},
		{"formsDirectHookLimitFree", []any{"formsDirectHookLimitFree", 0, "", cover, []string{}, []string{}, []string{}, 60000, nil, 0}, []any{"formsDirectHookLimitFree", false, 0, cover, nil, nil, nil, 60000, nil, 0}},
		{"formsDirectHookLimitAction", []any{"formsDirectHookLimitAction", 0, "", cover, []string{}, []string{}, []string{}, nil, "/upload", 1}, []any{"formsDirectHookLimitAction", false, 0, cover, nil, nil, nil, nil, "/upload", 1}},
		{"formsDirect", []any{"formsDirect", 0, "", cover}, []any{"formsDirect", false, 0, cover, nil, nil, nil}},
		{"formsDirectNoSign", []any{"formsDirectNoSign", 0, "", cover}, []any{"formsDirectNoSign", false, 0, cover, nil, nil, nil}},
	} {
		d := render.DescribeForm(c.name)
		if got := d.Marker(""); !equalJSON(t, got, c.marker) {
			t.Errorf("%s: marker %#v, want %#v", c.name, got, c.marker)
		}
		if got := d.Wire(); !equalJSON(t, got, c.wire) {
			t.Errorf("%s: descriptor %#v, want %#v", c.name, got, c.wire)
		}
	}
}

// A hook limit below 1ms or above 2^31-1 ms, other than NoLimit, panics at
// the form's declaration, naming it, as ui.TimeLimit does.
func TestDirectHookLimitRefused(t *testing.T) {
	with := func(d time.Duration) DirectUpload {
		return DirectUpload{Begin: directHooks.Begin, Complete: directHooks.Complete, Abort: directHooks.Abort, HookLimit: d}
	}
	for _, c := range []struct {
		name  string
		limit time.Duration
		wants []string
	}{
		{"formsDirectHookLimitNegative", -time.Second, []string{`ui: form "formsDirectHookLimitNegative": ui.DirectUpload's HookLimit -1s is out of range: give from 1ms to 596h31m23.647s, or ui.NoLimit for no limit`}},
		{"formsDirectHookLimitShort", 999 * time.Microsecond, []string{`ui: form "formsDirectHookLimitShort": ui.DirectUpload's HookLimit 999µs is out of range`}},
		{"formsDirectHookLimitOver", maxTimeLimit + time.Millisecond, []string{`ui: form "formsDirectHookLimitOver": ui.DirectUpload's HookLimit `, "is out of range"}},
	} {
		mustPanic(t, c.name, func() { NewForm(c.name, saveDirect, Direct(with(c.limit))) }, c.wants...)
		if lookupForm(c.name) != nil {
			t.Errorf("%s: registered despite the panic", c.name)
		}
	}
}
