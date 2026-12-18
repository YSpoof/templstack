package templgen

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A struct handed whole to a callee the generator cannot read counts every
// field as read, the author handing the value over: no unread-fields
// warning. testdata/passedwhole/page hands the result of a resource to a
// Go function of another package, to a component value and to a component
// of a package that does not generate (broken: its call's own builder
// reports that, the warning of unread fields stays out); its control hands
// it to nobody and warns of the field it never reads.
func TestPassedWholeToUnreadableCallees(t *testing.T) {
	_, warnings, err := NewRun().Package("testdata/passedwhole/page")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range warnings {
		w.File = filepath.Base(w.File)
		got = append(got, w.Error())
	}
	want := []string{
		"page.templ:16:7: the resource control is followed by the browser, so its whole result is written into the page: field Control.Body is read nowhere in this file; return a view type that holds only what the page shows",
	}
	if !slices.Equal(got, want) {
		t.Errorf("warnings\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The same for a component of another module: the application's page hands
// widgets.Item whole to widgets.Card, which the generator cannot read, and
// warns of what its own Local never has read.
func TestPassedWholeToAnotherModule(t *testing.T) {
	app, err := filepath.Abs("testdata/passedmod/app")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(app) // the go command resolves the other module from the application's root
	_, warnings, err := NewRun().Package(filepath.Join(app, "page"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range warnings {
		w.File = filepath.Base(w.File)
		got = append(got, w.Error())
	}
	want := []string{
		"page.templ:26:7: the resource local is followed by the browser, so its whole result is written into the page: field Local.Body is read nowhere in this file; return a view type that holds only what the page shows",
	}
	if !slices.Equal(got, want) {
		t.Errorf("warnings\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
