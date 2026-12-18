package render

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// passwordInput is a form's input with a password in its rows.
type passwordInput struct {
	Email    string
	Password string
	Users    []struct{ Name, Pin string }
}

// A field written as a password input is never in member o: neither the
// text sent nor the input, whether the render noted it (NotePassword, a row's
// field in every row) or the generated code marked it (SetPassword); the
// input the outcome holds stays as it was.
func TestOutcomeMemberLeavesPasswordsOut(t *testing.T) {
	withFormsInBrowser(t, true, nil)
	in := passwordInput{Email: "a@b", Password: "hunter2", Users: []struct{ Name, Pin string }{{"n0", "pin0"}, {"n1", "pin1"}}}
	sent := map[string][]string{"Email": {"a@b"}, "Password": {"hunter2"}, "Users.0.Name": {"n0"}, "Users.0.Pin": {"pin0"}, "Users.1.Name": {"n1"}, "Users.1.Pin": {"pin1"}}
	want := `<!--ts= {"o":[["f","",{"Email":["a@b"],"Users.0.Name":["n0"],"Users.1.Name":["n1"]},` +
		`{"Email":"a@b","Password":"","Users":[{"Name":"n0","Pin":""},{"Name":"n1","Pin":""}]}]]}-->`

	withOutcomeSpec[passwordInput](t)
	o := &FormOutcome{Name: "f", Input: reflect.ValueOf(in), Texts: sent}
	o.NotePassword("Password")
	o.NotePassword("Users.1.Pin")
	if got := outcomeTable(t, o); got != want {
		t.Errorf("noted:\n got %s\nwant %s", got, want)
	}
	if fields, _ := FormSpec("f"); slices.ContainsFunc([]string{"Password", "Users"}, func(p string) bool { return fields[p].sensitive }) {
		t.Error("noting changed the form's fields")
	}

	fields := withOutcomeSpec[passwordInput](t)
	for _, path := range []string{"Password", "Users.0.Pin", "Password"} {
		if err := SetPassword(fields, path); err != nil {
			t.Fatal(err)
		}
	}
	o = &FormOutcome{Name: "f", Input: reflect.ValueOf(in), Texts: sent}
	if got := outcomeTable(t, o); got != want {
		t.Errorf("registered:\n got %s\nwant %s", got, want)
	}
	o.Texts = nil // ui.Again
	if got := outcomeTable(t, o); strings.Contains(got, "hunter2") || strings.Contains(got, "pin") {
		t.Errorf("again: %s", got)
	}
	if got := SensitiveFields(fields); !slices.Equal(got, []string{"Password"}) {
		t.Errorf("sensitive: %v", got)
	}
	if in.Password != "hunter2" || in.Users[0].Pin != "pin0" || in.Users[1].Pin != "pin1" {
		t.Errorf("the outcome's input changed: %+v", in)
	}
	for _, path := range []string{"Nope", "Users", "Users.0.Nope"} {
		if SetPassword(fields, path) == nil {
			t.Errorf("SetPassword(%q) took a path that names no field", path)
		}
	}
}
