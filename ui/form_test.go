package ui

import (
	"errors"
	"fmt"
	"mime/multipart"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

type signupInput struct {
	Email   string
	Age     int
	Address struct{ City string }
}

var formSignup = NewForm("uiFormTest.signup", func(cx *Cx, in signupInput) error { return nil })

func TestNewFormRefuses(t *testing.T) {
	ok := func(cx *Cx, in signupInput) error { return nil }
	for _, test := range []struct {
		what  string
		f     func()
		wants []string
	}{
		{"name used twice", func() { NewForm("uiFormTest.signup", ok) }, []string{`form "uiFormTest.signup" is created twice`}},
		{"bad name", func() { NewForm("bad name", ok) }, []string{`form name "bad name" is invalid`}},
		{"nil function", func() { NewForm[signupInput]("uiFormTest.nil", nil) }, []string{`form "uiFormTest.nil" has a nil function`}},
		// Rows are fields (add-form-rows): rows in a row are not.
		{"rows in a row", func() {
			NewForm("uiFormTest.items", func(*Cx, struct {
				Items []struct{ Parts []struct{ Name string } }
			}) error {
				return nil
			})
		}, []string{`form "uiFormTest.items"`, "field Items.Parts has type []struct"}},
		{"tagged field", func() {
			NewForm("uiFormTest.tagged", func(*Cx, struct {
				Email string `form:"email"`
			}) error {
				return nil
			})
		}, []string{`form "uiFormTest.tagged"`, "field Email has a tag"}},
		{"not a struct", func() { NewForm("uiFormTest.text", func(*Cx, string) error { return nil }) }, []string{`form "uiFormTest.text"`, "not a struct"}},
	} {
		mustPanic(t, test.what, test.f, test.wants...)
	}
	if lookupForm("uiFormTest.tagged") != nil || lookupForm("uiFormTest.signup") == nil {
		t.Error("a refused form was registered, or the declared one was not")
	}
}

type avatarInput struct {
	Name   string
	Avatar *multipart.FileHeader
}

var (
	formAvatar    = NewForm("uiFormTest.avatar", func(cx *Cx, in avatarInput) error { return nil })
	formAvatarBig = NewForm("uiFormTest.avatarBig", func(cx *Cx, in avatarInput) error { return nil }, UploadLimit(64<<20))
)

// Requirement "Upload limit of a form": the start-up panics, and the limit
// each form holds.
func TestUploadLimit(t *testing.T) {
	ok := func(cx *Cx, in avatarInput) error { return nil }
	for _, test := range []struct {
		what string
		f    func()
		want string
	}{
		{"limit on a text form", func() {
			NewForm("signup", func(cx *Cx, in signupInput) error { return nil }, UploadLimit(1<<20))
		}, `form "signup": ui.UploadLimit is given, and the input has no file field`},
		{"zero", func() { NewForm("uiFormTest.zero", ok, UploadLimit(0)) }, `form "uiFormTest.zero": ui.UploadLimit(0) is not positive`},
		{"negative", func() { NewForm("uiFormTest.negative", ok, UploadLimit(-1)) }, `form "uiFormTest.negative": ui.UploadLimit(-1) is not positive`},
		{"twice", func() { NewForm("uiFormTest.twice", ok, UploadLimit(1), UploadLimit(2)) }, `form "uiFormTest.twice": ui.UploadLimit is given 2 times`},
	} {
		mustPanic(t, test.what, test.f, test.want)
	}
	for name, want := range map[string]int64{"uiFormTest.signup": 0, "uiFormTest.avatar": render.FormUploadBytes, "uiFormTest.avatarBig": 64 << 20} {
		if got := lookupForm(name).limit; got != want {
			t.Errorf("%s: limit %d, want %d", name, got, want)
		}
		if limit, multipart := render.FormUpload(name); limit != want || multipart != (want > 0) {
			t.Errorf("%s: FormUpload %d %v", name, limit, multipart)
		}
	}
	if _, multipart := render.FormUpload("uiFormTest.none"); multipart {
		t.Error("an unknown form is multipart")
	}
}

func TestFormOnTheServer(t *testing.T) {
	if formSignup.Pending() || formSignup.Failed() != "" {
		t.Error("Pending or Failed on the server")
	}
	formSignup.Reset() // scenario "Reset on the server": nothing happens, no panic
	// Scenario "On the server" of "Upload progress"; Cancel does nothing.
	if formAvatar.Progress() != 0 || formAvatar.Sent() != 0 || formAvatar.Total() != 0 {
		t.Error("upload progress on the server")
	}
	formAvatar.Cancel()
	formAvatarBig.Cancel()
	for method, f := range map[string]func(){
		"Attrs":  func() { formSignup.Attrs() },
		"Error":  func() { formSignup.Error("Email") },
		"Values": func() { formSignup.Values(signupInput{}) },
	} {
		mustPanic(t, method, f, "form uiFormTest.signup: "+method+" is rewritten by templstack generate")
	}
	if name, _, ok := render.FormOf(formSignup); !ok || name != "uiFormTest.signup" {
		t.Errorf("FormOf: %q %v", name, ok)
	}
	if _, _, ok := render.FormOf(callNone); ok {
		t.Error("a procedure is a form")
	}
}

func TestFieldErrors(t *testing.T) {
	f := lookupForm("uiFormTest.signup")
	for _, test := range []struct {
		err  error
		want map[string]string // nil: not only Invalid errors
	}{
		{Invalid("Email", "is taken"), map[string]string{"Email": "is taken"}},
		{Invalid("", "try again"), map[string]string{"": "try again"}},
		{errors.Join(Invalid("Email", "first"), Invalid("Address.City", "unknown"), Invalid("Email", "second")),
			map[string]string{"Email": "first", "Address.City": "unknown"}},
		{errors.Join(errors.Join(Invalid("Age", "too young")), nil), map[string]string{"Age": "too young"}},
		{errors.New("db down"), nil},
		{errors.Join(Invalid("Email", "x"), errors.New("db down")), nil},
		{fmt.Errorf("wrapped: %w", Invalid("Email", "x")), nil},
		{Invalid("Emial", "x"), nil},
		{Invalid("Address", "x"), nil}, // a struct is no field
	} {
		got, _, ok := fieldErrors(test.err, f)
		if ok != (test.want != nil) || ok && fmt.Sprint(got) != fmt.Sprint(test.want) {
			t.Errorf("%v: %v %v, want %v", test.err, got, ok, test.want)
		}
	}
}
