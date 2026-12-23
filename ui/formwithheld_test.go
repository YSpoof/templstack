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

// withheldInput is the input of a form whose values the generated code
// withholds, plainInput of one it does not.
type (
	withheldInput struct{ Email, Pin string }
	plainInput    struct{ Email, Pin, Note string }
)

var (
	formWithheldValues = NewForm("uiWithheld.values", func(*Cx, withheldInput) error { return Invalid("Email", "is taken") })
	formPlainValues    = NewForm("uiWithheld.plain", func(*Cx, plainInput) error { return Invalid("Email", "is taken") })
)

// The page of a failed submission of a form whose input type the generated
// code withholds (gen.WithholdValues) carries no member o, also while the
// browser renders views; the answer in place does, without the controls the
// runtime names, which may be any password the generator could not read.
func TestWithheldValues(t *testing.T) {
	beforeStart(t)
	withholdValues((*withheldInput)(nil))
	withPageData(t)
	page := emptyPage()
	const body = "Email=a%40b&Pin=hunter2"
	if got := submit(page, "/p?_form=uiWithheld.values", body, false, nil); got.Code != http.StatusUnprocessableEntity || strings.Contains(got.Body.String(), `"o":`) || strings.Contains(got.Body.String(), "hunter2") {
		t.Errorf("the page: %d %s", got.Code, got.Body)
	}
	if got := submit(page, "/p?_form=uiWithheld.plain", body, false, nil).Body.String(); !strings.Contains(got, `"o":`) {
		t.Errorf("another form's page: %s", got)
	}
	asked := submit(page, "/p?_form=uiWithheld.values", body, true, func(r *http.Request) { r.Header.Set(valuesHeader, "1 Pin") }).Body.String()
	if !strings.Contains(asked, `"o":[["uiWithheld.values","",{"Email":["a@b"]},{"Email":"a@b","Pin":""}]]`) {
		t.Errorf("in place: %s", asked)
	}
	mustPanic(t, "no pointer", func() { withholdValues(withheldInput{}) }, "gen.WithholdValues")
}

// A field a page shows with Field and holds a password input of by hand is
// withheld from member o all the same, without a panic: the page's render
// is over (render.Context.WithholdPasswords).
func TestPasswordFoundAfterField(t *testing.T) {
	withPageData(t)
	page := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			ref.FormField(ctx, formPlainValues, "Pin", "value", "")
			_, err := io.WriteString(w, `<input type=password name='Pin'><input name=Note><input type="password" name="Nope"><!--<input type=password name=Email>-->`)
			return err
		})
	})
	got := submit(page, "/p?_form=uiWithheld.plain", "Email=a%40b&Pin=hunter2&Note=n", false, nil).Body.String()
	if !strings.Contains(got, `"o":[["uiWithheld.plain","",{"Email":["a@b"],"Note":["n"]},{"Email":"a@b","Pin":"","Note":"n"}]]`) {
		t.Errorf("%s", got)
	}
}

// codeInput and otherCodeInput are the inputs of two forms of one page that
// share a field name.
type (
	codeInput      struct{ Email, Code string }
	otherCodeInput struct{ Code, Extra string }
)

var (
	formCodeSecret = NewForm("uiWithheld.secret", func(*Cx, codeInput) error { return Invalid("Email", "is taken") })
	formCodeShown  = NewForm("uiWithheld.shown", func(*Cx, otherCodeInput) error { return Invalid("Code", "is taken") })
)

// codesPage holds a form with a password input Code and one with a text
// input of that name.
func codesPage() http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for form, input := range map[any]string{formCodeSecret: `<input type="password" name="Code">`, formCodeShown: `<input name="Code">`} {
				if _, err := io.WriteString(w, "<form"); err != nil {
					return err
				}
				if err := templruntime.RenderAttributes(ctx, w, w, "form", ref.FormRef(ctx, form)); err != nil {
					return err
				}
				if _, err := io.WriteString(w, ">"+input+"</form>"); err != nil {
					return err
				}
			}
			return nil
		})
	})
}

// A password input withholds its field from the values of its own form: a
// text control of the same name in another form of the page gives its value
// back.
func TestPasswordInputOfAnotherForm(t *testing.T) {
	withPageData(t)
	if got := submit(codesPage(), "/p?_form=uiWithheld.shown", "Code=abc", false, nil).Body.String(); !strings.Contains(got, `"o":[["uiWithheld.shown","",{"Code":["abc"]},{"Code":"abc","Extra":""}]]`) {
		t.Errorf("the text control's form: %s", got)
	}
	if got := submit(codesPage(), "/p?_form=uiWithheld.secret", "Email=a%40b&Code=hunter2", false, nil).Body.String(); !strings.Contains(got, `"o":[["uiWithheld.secret","",{"Email":["a@b"]}`) || strings.Contains(got, "hunter2") {
		t.Errorf("the password's form: %s", got)
	}
}

// Development logs, once per form, the fields whose text a 422 page's
// member o holds though the page renders no control for them; production
// never does.
func TestUnshownFieldsLogged(t *testing.T) {
	withPageData(t)
	log := captureCallLog(t)
	post := func(body string) {
		if rw := submit(codesPage(), "/p?_form=uiWithheld.shown", body, false, func(r *http.Request) { r.Host = "localhost" }); rw.Code != http.StatusUnprocessableEntity {
			t.Fatalf("%d %s", rw.Code, rw.Body)
		}
	}
	const notice = "the submitted value of Extra travels to the browser though the page renders no control for it: if it is a secret, name it in ui.Sensitive"
	post("Code=abc&Extra=x")
	if log.Len() > 0 {
		t.Errorf("in production: %s", log)
	}
	t.Cleanup(render.SwitchDev(true))
	post("Code=abc&Extra=")
	if strings.Contains(log.String(), "travels") {
		t.Errorf("an empty value: %s", log)
	}
	post("Code=abc&Extra=x")
	post("Code=abc&Extra=y")
	if got := log.String(); strings.Count(got, notice) != 1 || !strings.Contains(got, "form=uiWithheld.shown") || strings.Contains(got, "abc") {
		t.Errorf("in development: %s", got)
	}
}
