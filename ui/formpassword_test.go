package ui

import (
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// aud3SignIn is the input of a form whose Password no ui.Sensitive names.
type aud3SignIn struct {
	Email    string
	Password string
}

var aud3Unmarked = NewForm("uiAud3.unmarked", func(cx *Cx, in aud3SignIn) error {
	return Invalid("Password", "is wrong")
})

// fieldsPage is a page that writes the controls of form with FormField, by
// path and kind, in the order of paths.
func fieldsPage(form any, paths []string, kinds map[string]string) http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, path := range paths {
				if err := templruntime.RenderAttributes(ctx, w, w, "input", ref.FormField(ctx, form, path, kinds[path], nil)); err != nil {
					return err
				}
			}
			return nil
		})
	})
}

// aud3, finding B (promise 2): a form whose Password is NOT named in
// ui.Sensitive, written as docs/forms.md writes it, <input type="password" {
// f.Field("Password")... }/>, which templstack generate rewrites to
// ref.FormField(ctx, f, "Password", "password", nil). The server-rendered
// 422 page holds no password; while the browser renders views (development
// mode, or ui.ServerNavigation(false)) member o of the same page's table
// holds none either, in TEXTS or in INPUT.
func TestAud3OutcomeEchoesAnUnmarkedPassword(t *testing.T) {
	page := fieldsPage(aud3Unmarked, []string{"Email", "Password"}, map[string]string{"Email": "value", "Password": "password"})
	const target = "/signin?_form=uiAud3.unmarked"
	rw := submit(page, target, "Email=a%40b&Password=hunter2", false, nil)
	if body := rw.Body.String(); rw.Code != http.StatusUnprocessableEntity || !strings.Contains(body, ` name="Email" value="a@b"`) || strings.Contains(body, "hunter2") {
		t.Fatalf("the server-rendered 422 page: %d %s", rw.Code, body)
	}
	withPageData(t)
	rw = submit(page, target, "Email=a%40b&Password=hunter2", false, nil)
	if body := rw.Body.String(); rw.Code != http.StatusUnprocessableEntity || strings.Contains(body, "hunter2") || !strings.Contains(body, `"o":`) {
		t.Errorf("member o holds the password the page does not show: %s", body[strings.Index(body, `"o":`):])
	}
}

// aud3Registered is the input of forms whose Password the generated code
// registers as a password input, one created before the registration and
// one after; aud3Marked one whose Password ui.Sensitive names too.
type (
	aud3Registered struct {
		Email, Password string
		Users           []struct{ Name, Pin string }
	}
	aud3Marked struct{ Email, Password string }
)

var (
	aud3Before = NewForm("uiAud3.before", func(cx *Cx, in aud3Registered) error { return Invalid("Email", "is taken") })
	aud3Marks  = NewForm("uiAud3.marked", func(cx *Cx, in aud3Marked) error { return Invalid("Email", "is taken") }, Sensitive("Password"))
)

// A field the generated code registers as a password input
// (gen.RegisterPasswords, by the input's type) is sensitive in every form
// of that input, created before the registration or after, from start-up:
// a 422 page that renders no password input at all (the branch was not
// rendered) carries none in member o, its descriptor lists the field among
// the sensitive ones, f.Values gives it zeroed; a row's field in every row,
// which the descriptor names once, without an index.
// A field ui.Sensitive names already stays as it is.
func TestRegisteredPasswordsAreSensitive(t *testing.T) {
	beforeStart(t)
	registerPasswords(map[any][]string{
		(*aud3Registered)(nil): {"Password", "Users.0.Pin"},
		(*aud3Marked)(nil):     {"Password"},
	})
	aud3After := NewForm("uiAud3.after", func(cx *Cx, in aud3Registered) error { return Invalid("Email", "is taken") })
	freeForm(t, "uiAud3.after")
	withPageData(t)
	for _, name := range []string{"uiAud3.before", "uiAud3.after"} {
		form := aud3Before
		if name == "uiAud3.after" {
			form = aud3After
		}
		page := fieldsPage(form, []string{"Email"}, map[string]string{"Email": "value"})
		rw := submit(page, "/signup?_form="+name, "Email=a%40b&Password=hunter2&Users.0.Name=n&Users.0.Pin=pin0", false, nil)
		if body := rw.Body.String(); rw.Code != http.StatusUnprocessableEntity || strings.Contains(body, "hunter2") || strings.Contains(body, "pin0") || !strings.Contains(body, `"o":`) {
			t.Errorf("%s: %d %s", name, rw.Code, body)
		}
		if d := render.DescribeForm(name); !slices.Equal(d.Sensitive, []string{"Password", "Users.Pin"}) {
			t.Errorf("%s: the descriptor lists %v as sensitive", name, d.Sensitive)
		}
	}
	if d := render.DescribeForm("uiAud3.marked"); !slices.Equal(d.Sensitive, []string{"Password"}) {
		t.Errorf("marked: the descriptor lists %v as sensitive", d.Sensitive)
	}
	_ = aud3Marks
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "generate again") {
			t.Errorf("a registered path the input lacks: %v", r)
		}
	}()
	registerPasswords(map[any][]string{(*aud3Registered)(nil): {"Nope"}})
}

// beforeStart has the forms take registrations again, as before Assets
// ran, for the rest of the test, and forgets those of password inputs it
// makes. Tests that use it must not run in parallel.
func beforeStart(t *testing.T) {
	forms.Lock()
	started, passwords := forms.started, maps.Clone(forms.passwords)
	forms.started = false
	forms.Unlock()
	t.Cleanup(func() {
		forms.Lock()
		forms.started, forms.passwords = started, passwords
		forms.Unlock()
	})
}

// freeForm frees the name of a form the test creates once it ends, for a
// repeated run (-count=2).
func freeForm(t *testing.T, name string) {
	t.Cleanup(func() {
		forms.Lock()
		delete(forms.byName, name)
		forms.Unlock()
	})
}

// Once Assets ran, a registration of password inputs panics, naming the
// rule: it would change the fields of forms that requests read.
func TestRegisterPasswordsAfterStart(t *testing.T) {
	beforeStart(t)
	Assets()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "gen.RegisterPasswords after ui.Assets") {
			t.Errorf("a registration after start-up: %v", r)
		}
	}()
	registerPasswords(map[any][]string{(*aud3Registered)(nil): {"Password"}})
}

// A type declared inside a function is not the package-level type of the
// same name, whose reflection reads the same (ui.aud3Registered): the
// password inputs registered for the package-level one leave a form of
// the local one as it is, also when it lacks their fields.
func TestRegisteredPasswordsLocalType(t *testing.T) {
	beforeStart(t)
	registerPasswords(map[any][]string{(*aud3Registered)(nil): {"Password"}})
	type aud3Registered struct{ Email, Code string }
	freeForm(t, "uiAud3.local")
	NewForm("uiAud3.local", func(cx *Cx, in aud3Registered) error { return nil })
	if d := render.DescribeForm("uiAud3.local"); len(d.Sensitive) != 0 {
		t.Errorf("the local type's form lists %v as sensitive", d.Sensitive)
	}
}

// Rule "A row's password field is sensitive in every row": a 422 page that
// writes a row's field registered as a password input as text inputs, in
// two rows, gives none of the texts sent for it back, after a failure and
// after Again: not in the controls, f.Values or member o; the real form's
// descriptor names it once, without an index.
func TestRegisteredRowPasswordIsSensitive(t *testing.T) {
	type aud3Team struct {
		Email string
		Users []struct{ Name, Pin string }
	}
	beforeStart(t)
	freeForm(t, "uiAud3.rows")
	form := NewForm("uiAud3.rows", func(cx *Cx, in aud3Team) error {
		if in.Email == "again" {
			return Again(in)
		}
		return Invalid("Email", "is taken")
	})
	registerPasswords(map[any][]string{(*aud3Team)(nil): {"Users.0.Pin"}})
	page := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, path := range []string{"Email", "Users.0.Pin", "Users.1.Pin"} {
				if err := templruntime.RenderAttributes(ctx, w, w, "input", ref.FormField(ctx, form, path, "value", nil)); err != nil {
					return err
				}
			}
			_, err := fmt.Fprintf(w, "<p>%+v</p>", ref.FormValues(ctx, form, aud3Team{}).Users)
			return err
		})
	})
	withPageData(t)
	for _, email := range []string{"taken", "again"} {
		rw := submit(page, "/signup?_form=uiAud3.rows", "Email="+email+"&Users.0.Name=n&Users.0.Pin=pin0&Users.1.Name=m&Users.1.Pin=pin1", false, nil)
		body := rw.Body.String()
		if strings.Contains(body, "pin0") || strings.Contains(body, "pin1") || !strings.Contains(body, `"o":`) || !strings.Contains(body, "[{Name:n Pin:} {Name:m Pin:}]") {
			t.Errorf("%s: %d %s", email, rw.Code, body)
		}
	}
	if d := render.DescribeForm("uiAud3.rows"); !slices.Equal(d.Sensitive, []string{"Users.Pin"}) {
		t.Errorf("the descriptor lists %v as sensitive", d.Sensitive)
	}
}

// Rule "A row's password field is sensitive in every row": the browser takes
// a control named Users.Pin, without an index, as sensitive too, but it names
// no field: a submission that sends it is refused with 400 before the
// function runs, as a document and in place, and nothing of its value is in
// the answer.
func TestRowPasswordSentWithoutIndexIsRefused(t *testing.T) {
	type aud3Crew struct {
		Email string
		Users []struct{ Name, Pin string }
	}
	beforeStart(t)
	runs := 0
	freeForm(t, "uiAud3.noIndex")
	form := NewForm("uiAud3.noIndex", func(*Cx, aud3Crew) error { runs++; return nil })
	registerPasswords(map[any][]string{(*aud3Crew)(nil): {"Users.0.Pin"}})
	page := fieldsPage(form, []string{"Email"}, map[string]string{"Email": "value"})
	for _, runtime := range []bool{false, true} {
		rw := submit(page, "/signup?_form=uiAud3.noIndex", "Email=a%40b&Users.0.Name=n&Users.Pin=hunter2", runtime, nil)
		if body := rw.Body.String(); rw.Code != http.StatusBadRequest || body != "400 bad request\n" || strings.Contains(fmt.Sprint(rw.Header()), "hunter2") || runs != 0 {
			t.Errorf("runtime %v: %d %q %v, %d runs", runtime, rw.Code, body, rw.Header(), runs)
		}
	}
}
