package templgen

import (
	"slices"
	"strings"
	"testing"
)

// The warning of a view's read counts what the page renders, not what its
// file reads: a field that only a //templstack:server component of the
// file reads (marked.templ), or only a Go function a component the page
// does not render calls (gofunc.templ), travels with the whole result on a
// navigation, so the warning names it. A field a method the page calls
// reads (method.templ: Name), or a component of another file it renders
// (whole.templ: Name), is read.
func TestViewReadsCountThePageOnly(t *testing.T) {
	_, warnings := generateIn(t, New(), "testdata/viewfields")
	warn := func(file, resource, page, fields string) string {
		return file + ":5:10: the resource " + resource + " is read by the view of page " + page +
			", so its whole result reaches the browser on a navigation: " + fields + " read nowhere by the page; return a view type that holds only what the page shows"
	}
	want := []string{
		warn("gofunc.templ", "rc", "GoFunc", "field C.Email is"),
		warn("marked.templ", "ra", "Marked", "field A.Email is"),
		warn("method.templ", "rb", "Method", "field B.Email is"),
		warn("shown.templ", "person", "Shown", "fields Person.Email, Person.Secret are"),
		warn("whole.templ", "rd", "Whole", "field D.Email is"),
	}
	if !slices.Equal(warnings, want) {
		t.Errorf("warnings\n%s\nwant\n%s", strings.Join(warnings, "\n"), strings.Join(want, "\n"))
	}
}

// A struct passed whole counts what the callee reads (passedfields): the
// fields that kit.ItemCard and kit.Badge, of another package, read of a
// card ranged from the followed result, and kit.Row of a field of struct
// type, are read; every field of a value handed to a shard placement or to
// a component marked //templstack:server is. Card.Extra, read by no
// component, and Local.Note, read by no component of the package, warn;
// so do Card.ID and Card.Extra of the read of topCard, which only the
// fields that component and those it renders read count for.
func TestPassedReadsCountTheCallee(t *testing.T) {
	_, warnings := generateIn(t, New(), "testdata/passedfields/kit", "testdata/passedfields")
	view := func(line, resource, page, fields string) string {
		return "pages.templ:" + line + ": the resource " + resource + " is read by the view of page " + page +
			", so its whole result reaches the browser on a navigation: " + fields + " read nowhere by the page; return a view type that holds only what the page shows"
	}
	want := []string{
		"pages.templ:12:21: the resource cards is followed by the browser, so its whole result is written into the page: field Card.Extra is read nowhere in this file; return a view type that holds only what the page shows",
		view("42:10", "local", "Locals", "field Local.Note is"),
		"pages.templ:62:7: the resource top is read at pages.templ:67:10 by a component that the view of page Top renders, so its whole result reaches the browser on a navigation: fields Card.ID, Card.Extra are read nowhere by that component; return a view type that holds only what the page shows",
	}
	if !slices.Equal(warnings, want) {
		t.Errorf("warnings\n%s\nwant\n%s", strings.Join(warnings, "\n"), strings.Join(want, "\n"))
	}
}
