package templgen

import (
	"strings"
	"testing"
)

// A component that declares one key of URL state (Query, QueryFlag) or of
// a snapshot twice where it evaluates both declarations exactly once, by
// itself or through a template of its package it renders there (also of
// another file, a generic one, or one in an unconditional cycle), is
// refused at generation, first and second in Go's order of evaluation: the
// server panics on the second declaration in one render. A body's scan
// stops where it ends the render unconditionally (ui.Fail, ui.Redirect,
// ui.Moved, or a template that does), which the server never passes;
// ui.NotFound only sets the status, and an end inside an if may not run, so
// the second declaration after them is refused. Different keys, URL
// state and a snapshot of one key, storage signals and declarations that
// may not run (a branch, a loop, a component's children, a function
// literal, the right of && or ||, a callee's branch, a component value, a
// method template) are not: testdata/keytwice.
func TestKeyDeclaredTwice(t *testing.T) {
	const tail = ", where the server panics: declare it once and pass the signal, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template\n"
	flagTail, snapTail := strings.Replace(tail, "NewQueryState(KEY, INITIAL)", "NewQueryFlagState(KEY)", 1), strings.Replace(tail, "NewQueryState", "NewSnapshotState", 1)
	want := `page.templ:13:10: Query declares the key "k" a second time in this render (first by Query at 12:10)` + tail +
		`page.templ:21:9: Query declares the key "i" a second time in this render (first by Query at 20:9)` + tail +
		`page.templ:28:9: Query declares the key "m" a second time in this render (first by Query at 26:10)` + tail +
		`page.templ:34:10: QueryFlag declares the key "f" a second time in this render (first by Query at 33:10)` + flagTail +
		`page.templ:43:9: Snapshot declares the key "d" a second time in this render (first by Snapshot at 41:10)` + snapTail +
		`page.templ:49:3: @filter (its Query) declares the key "tag" a second time in this render (first by @filter (its Query) at 48:3)` + tail +
		`page.templ:56:3: @filter (its Query) declares the key "tag" a second time in this render (first by Query at 54:10)` + tail +
		`page.templ:62:3: @filter (its Query) declares the key "tag" a second time in this render (first by @outer (its Query) at 61:3)` + tail +
		`page.templ:124:3: @far (its Query) declares the key "far" a second time in this render (first by @far (its Query) at 123:3)` + tail +
		`page.templ:138:3: @gen (its Query) declares the key "gen" a second time in this render (first by @gen (its Query) at 137:3)` + tail +
		`page.templ:144:3: @withKey (its Query) declares the key "arg" a second time in this render (first by Query at 144:11)` + tail +
		`page.templ:217:3: @ping (its Query) declares the key "pong" a second time in this render (first by Query at 216:9)` + tail +
		`page.templ:297:9: Query declares the key "nf" a second time in this render (first by Query at 295:9)` + tail +
		`page.templ:307:9: Query declares the key "maybeEnd" a second time in this render (first by Query at 303:9)` + tail
	if got := errorLines(t, "testdata/keytwice"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
