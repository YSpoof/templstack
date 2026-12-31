package templgen

import (
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// noJSErrors generates the package in dir and returns its errors by file,
// each "L:C: MSG", and its verdicts' stops by page name.
func noJSErrors(t *testing.T, dir string) (errs map[string][]string, stops map[string]string) {
	t.Helper()
	g := New()
	_, _, err := g.Package(dir)
	errs, stops = map[string][]string{}, map[string]string{}
	if err != nil {
		list, ok := err.(ErrorList)
		if !ok {
			t.Fatalf("error %v is not an ErrorList", err)
		}
		for _, e := range list {
			name := filepath.Base(e.File)
			errs[name] = append(errs[name], strconv.Itoa(e.Line)+":"+strconv.Itoa(e.Column)+": "+e.Msg)
		}
	}
	for component, v := range g.Verdicts() {
		stops[component[strings.LastIndexByte(component, '.')+1:]] = v.Stop
	}
	return errs, stops
}

// Each construct of a csr=false page that only the runtime makes work
// (design-pages-islands.md 5.3) is an error at its line, one fixture file
// per construct: what the error names, at line:column. A construct in a
// component of the package the page calls counts; Query read by Get, a
// resource beside, does not; a handler of a component that calls a
// procedure of its package, a hidden handle, does. on.Window, a handler
// inside it and its options are each one error.
func TestNoRuntimeRefused(t *testing.T) {
	errs, _ := noJSErrors(t, "testdata/gapsnojs/refused")
	want := map[string][]string{
		"derived.templ":   {"9:10: Derived"},
		"session.templ":   {"9:10: SessionStorage"},
		"memory.templ":    {"9:10: Memory"},
		"local.templ":     {"9:10: LocalStorage"},
		"broadcast.templ": {"9:10: Broadcast"},
		"leader.templ":    {"9:10: Leader"},
		"snapshot.templ":  {"9:10: Snapshot"},
		"effect.templ":    {"10:3: Effect"},
		"ref.templ":       {"9:10: Ref"},
		"leave.templ":     {"9:10: ConfirmLeave"},
		"bind.templ":      {"10:11: Bind"},
		"bindgroup.templ": {"10:33: BindGroup"},
		"bindat.templ":    {"9:13: State", "10:11: BindAt"},
		"bindfield.templ": {"9:10: State", "10:11: BindField"},
		"keep.templ":      {"9:19: Keep"},
		"livestate.templ": {"9:10: LiveState"},
		"lazy.templ":      {"7:3: plain.Lazy"},
		"defer.templ":     {"7:3: plain.Defer"},
		"live.templ":      {"7:3: the shard liveShard, with Live, Every or Debounce,"},
		"every.templ":     {"7:3: the shard everyShard, with Live, Every or Debounce,"},
		"debounce.templ":  {"7:3: the shard debounceShard, with Live, Every or Debounce,"},
		"handler.templ":   {"9:11: on.Input"},
		"mount.templ":     {"9:9: on.Mount"},
		"visible.templ":   {"9:9: on.Visible"},
		"window.templ":    {"9:9: on.Window", "9:19: on.KeyDown", "9:41: on.Keys"},
		"called.templ":    {"13:9: Keep"},
		"handles.templ":   {"15:12: on.Click"},
	}
	for file, list := range want {
		for i, w := range list {
			at, what, _ := strings.Cut(w, ": ")
			list[i] = at + ": csr=false page: " + what + " needs the browser runtime, which this page does not load"
		}
		if got := errs[file]; !slices.Equal(got, list) {
			t.Errorf("%s: errors\n%s\nwant\n%s", file, strings.Join(got, "\n"), strings.Join(list, "\n"))
		}
	}
	for _, file := range slices.Sorted(maps.Keys(errs)) {
		if want[file] == nil {
			t.Errorf("%s: errors %v, want none", file, errs[file])
		}
	}
}

// Each construct that works without the runtime passes on a csr=false
// page, one fixture file per construct: a resource read, in the page and
// in a component of the package it calls, Query and QueryFlag read by Get,
// a form's Attrs, Field and Error, ui.Head, a shard placed with Component,
// ui.Fail and ui.Redirect, a component whose browser form takes a
// procedure and a form of its package as hidden handles. The page has no
// view: its stop is StopNoRuntime.
func TestNoRuntimeAllowed(t *testing.T) {
	errs, stops := noJSErrors(t, "testdata/gapsnojs/allowed")
	if len(errs) != 0 {
		t.Errorf("errors %v, want none", errs)
	}
	pages := []string{"Read", "Search", "Signup", "Titled", "Inline", "Missing", "Calling", "Handled"}
	if len(stops) != len(pages) {
		t.Errorf("verdicts %v, want %v", stops, pages)
	}
	for _, page := range pages {
		if stop, ok := stops[page]; !ok || stop != StopNoRuntime {
			t.Errorf("%s: stop %q, want %q", page, stop, StopNoRuntime)
		}
	}
}
