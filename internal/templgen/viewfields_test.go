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
