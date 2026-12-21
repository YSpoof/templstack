package ui

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

type signInInput struct {
	Email    string
	Password string
	Again    bool
}

var formSignIn = NewForm("uiFormField.signIn", func(cx *Cx, in signInInput) error {
	if in.Again {
		return Again(in)
	}
	return Invalid("Password", "is wrong")
}, Sensitive("Password"))

// signInPage writes the values and the fields' attributes of formSignIn.
func signInPage() http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			v := ref.FormValues(ctx, formSignIn, signInInput{Email: "initial", Password: "initial"})
			if _, err := io.WriteString(w, "<p>"+v.Email+"|"+v.Password+"</p>"); err != nil {
				return err
			}
			for _, path := range []string{"Email", "Password"} {
				if err := templruntime.RenderAttributes(ctx, w, w, "input", ref.FormField(ctx, formSignIn, path, "value", "")); err != nil {
					return err
				}
			}
			return nil
		})
	})
}

func TestSensitiveNotGivenBack(t *testing.T) {
	page := signInPage()
	const target = "/signin?_form=uiFormField.signIn"
	for _, body := range []string{"Email=a%40b&Password=hunter2", "Email=a%40b&Password=hunter2&Again=on"} {
		rw := submit(page, target, body, false, nil)
		got := rw.Body.String()
		if rw.Code != http.StatusUnprocessableEntity || !strings.Contains(got, "<p>a@b|</p>") || !strings.Contains(got, ` name="Email" value="a@b"`) || strings.Contains(got, "hunter2") {
			t.Errorf("%s: %d %q", body, rw.Code, got)
		}
		rw = submit(page, target, body, true, nil)
		if strings.Contains(rw.Body.String(), "hunter2") || strings.Contains(rw.Body.String(), "a@b") {
			t.Errorf("%s in place: %d %q", body, rw.Code, rw.Body)
		}
	}
}

// The rule of the paths is render's (TestSetSensitive): here the panic
// names the form, the options are checked together, and a refused form is
// not registered.
func TestSensitiveRefuses(t *testing.T) {
	ok := func(*Cx, signInInput) error { return nil }
	mustPanic(t, "unknown", func() { NewForm("uiFormField.bad", ok, Sensitive("Pasword")) }, `form "uiFormField.bad": ui.Sensitive: "Pasword" is no field`)
	mustPanic(t, "twice", func() { NewForm("uiFormField.bad", ok, Sensitive("Password"), Sensitive("Password")) }, `"Password" is given twice`)
	if lookupForm("uiFormField.bad") != nil {
		t.Error("a refused form was registered")
	}
}

// The id's rule is render's (TestFormErrorID): here ErrorFor passes the
// instance's key, and panics for a path that is no field.
func TestErrorFor(t *testing.T) {
	if got := formSignIn.At("a b").ErrorFor("Email"); got["id"] != render.FormErrorID("uiFormField.signIn", "a b", "Email") || got["aria-live"] != "polite" || len(got) != 2 {
		t.Errorf("ErrorFor: %v", got)
	}
	mustPanic(t, "no field", func() { formSignIn.ErrorFor("Emial") }, `form "uiFormField.signIn": ErrorFor: "Emial" is no field of the input`)
	mustPanic(t, "unrewritten Field", func() { formSignIn.Field("Email") }, "ref.FormField(ctx, f, path, kind, own, hints...)")
	mustPanic(t, "unrewritten Field with hints", func() { formSignIn.Field("Email", DescribedBy("emailHint")) }, "ref.FormField(ctx, f, path, kind, own, hints...)")
}
