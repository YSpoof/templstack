package main

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/ui/uitest"
)

// valid is a submission that passes; tests change one field at a time.
func valid() url.Values {
	return url.Values{"Name": {"linus"}, "Email": {"linus@example.com"}, "Address.City": {"Lisbon"},
		"Bio": {"I write kernels."}, "Plan": {"pro"}, "Terms": {"on"}}
}

// empty is a submission where every field fails.
var empty = url.Values{"Name": {""}, "Email": {""}, "Address.City": {""}, "Bio": {""}, "Plan": {""}}

// contains reports each of want that the answer, without what the
// framework owns, lacks.
func contains(t *testing.T, what string, answer *uitest.Answer, status int, want ...string) {
	t.Helper()
	page := answer.Clean()
	for _, w := range want {
		if answer.Status != status || !strings.Contains(page, w) {
			t.Errorf("%s: %d, no %s in\n%s", what, answer.Status, w, page)
		}
	}
}

// TestPage: every control starts without an error; aria-describedby names
// the error element, which is there, hidden.
func TestPage(t *testing.T) {
	contains(t, "page", uitest.New(t, Handler()).Get("/"), 200,
		`<input id="Name" name="Name" value="" class="input" aria-invalid="false" aria-describedby="Name-error">`,
		`<span id="Name-error" class="error" hidden></span>`,
		`<input id="Email" name="Email" value="" class="input" aria-invalid="false" aria-describedby="Email-error">`,
		`<input id="signup-city" name="Address.City" value="" class="input" aria-invalid="false" aria-describedby="signup-city-error">`,
		`<textarea id="Bio" name="Bio" class="input" aria-invalid="false" aria-describedby="Bio-error">`+"\n"+`</textarea>`,
		`<select id="Plan" name="Plan" class="input" aria-invalid="false" aria-describedby="Plan-error"><option value="" selected>Choose…</option>`,
		`<input type="checkbox" id="Terms" name="Terms" class="checkbox" aria-invalid="false" aria-describedby="Terms-error">`,
		`<span id="Terms-error" class="error" hidden></span>`,
	)
}

// TestWelcome: the welcome comes from the URL's query, which the page reads
// as URL state, as the browser does.
func TestWelcome(t *testing.T) {
	c := uitest.New(t, Handler())
	contains(t, "welcome", c.Get("/?welcome=linus"), 200, `Welcome, linus!`)
	if page := c.Get("/").Clean(); strings.Contains(page, "Welcome") {
		t.Errorf("a welcome without the query:\n%s", page)
	}
}

// TestWithoutJavaScript: success is a redirect; a failure is the page again
// with 422, the error state and text on each control that failed, and the
// submitted values in place, the selected option and the checked box too.
func TestWithoutJavaScript(t *testing.T) {
	c := uitest.New(t, Handler())
	if answer := c.Submit("/", signUp, valid()); answer.Status != http.StatusSeeOther || answer.Redirect() != "/?welcome=linus" {
		t.Errorf("success: %d %v", answer.Status, answer.Header)
	}
	contains(t, "every field fails", c.Submit("/", signUp, empty), 422,
		`<input id="Name" name="Name" value="" class="input input-error" aria-invalid="true" aria-describedby="Name-error">`,
		`<span id="Name-error" class="error">is required</span>`,
		`<input id="Email" name="Email" value="" class="input input-error" aria-invalid="true" aria-describedby="Email-error">`,
		`<span id="Email-error" class="error">needs an @</span>`,
		`<input id="signup-city" name="Address.City" value="" class="input input-error" aria-invalid="true" aria-describedby="signup-city-error">`,
		`<span id="signup-city-error" class="error">is required</span>`,
		`<textarea id="Bio" name="Bio" class="input input-error" aria-invalid="true" aria-describedby="Bio-error">`+"\n"+`</textarea>`,
		`<span id="Bio-error" class="error">needs at least 10 characters</span>`,
		`<select id="Plan" name="Plan" class="input input-error" aria-invalid="true" aria-describedby="Plan-error"><option value="" selected>Choose…</option>`,
		`<span id="Plan-error" class="error">choose a plan</span>`,
		`<input type="checkbox" id="Terms" name="Terms" class="checkbox input-error" aria-invalid="true" aria-describedby="Terms-error">`,
		`<span id="Terms-error" class="error">must be accepted</span>`,
	)
	values := valid()
	values.Set("Email", "nope")
	contains(t, "the email fails", c.Submit("/", signUp, values), 422,
		`<input id="Name" name="Name" value="linus" class="input" aria-invalid="false" aria-describedby="Name-error">`,
		`<input id="Email" name="Email" value="nope" class="input input-error" aria-invalid="true" aria-describedby="Email-error">`,
		`<span id="Email-error" class="error">needs an @</span>`,
		`<input id="signup-city" name="Address.City" value="Lisbon" class="input" aria-invalid="false" aria-describedby="signup-city-error">`,
		`<textarea id="Bio" name="Bio" class="input" aria-invalid="false" aria-describedby="Bio-error">`+"\n"+`I write kernels.</textarea>`,
		`<option value="pro" selected>pro</option>`,
		`<input type="checkbox" id="Terms" name="Terms" checked class="checkbox" aria-invalid="false" aria-describedby="Terms-error">`,
		`<span id="Terms-error" class="error" hidden></span>`,
	)
}

// TestInPlace: with JavaScript, a failure is the errors alone, which the
// page's expressions read.
func TestInPlace(t *testing.T) {
	want := `{"errors":{"Address.City":"is required","Bio":"needs at least 10 characters","Email":"needs an @","Name":"is required","Plan":"choose a plan","Terms":"must be accepted"}}`
	if answer := uitest.New(t, Handler()).Submit("/", signUp, empty, uitest.InPlace()); answer.Status != 422 || answer.Body != want {
		t.Errorf("failure: %d %q", answer.Status, answer.Body)
	}
}

// TestReactive: the error state is no static string. Each expression of the
// components reads the form's errors in the browser, and each control's
// markers capture the form, with the errors it starts from, and the field's
// name: OptionsField's from the form and the field path o.Name. The textarea
// is bound with the marker alone, no value attribute.
func TestReactive(t *testing.T) {
	c := uitest.New(t, Handler())
	exprs := c.Get("/_templstack/exprs.js").Body
	for _, want := range []string{
		`(f, name) => (f.error(name) !== "")`,
		`(f, name) => (f.error(name) === "")`,
		`(f, name) => f.error(name)`,
		`(f, name) => $.cond((f.error(name) !== ""), "true", "false")`,
		`(f, o_Name) => (f.error(o_Name) !== "")`,
		`(f, o_Name) => $.cond((f.error(o_Name) !== ""), "true", "false")`,
	} {
		if !strings.Contains(exprs, want) {
			t.Errorf("exprs.js lacks %s:\n%s", want, exprs)
		}
	}
	page := c.Submit("/", signUp, empty).Body
	signUp := rendertest.Form("fieldcomponent.signUp", map[string]string{
		"Address.City": "is required", "Bio": "needs at least 10 characters", "Email": "needs an @",
		"Name": "is required", "Plan": "choose a plan", "Terms": "must be accepted",
	})
	welcome := rendertest.Signal("0:2", "t", "", []string{"q", "welcome", ""})
	if table := rendertest.Table(rendertest.Placeholder, welcome, rendertest.Signal("0:0", "t", ""), rendertest.Signal("0:1", "t", ""), signUp); !strings.Contains(rendertest.MaskTokens(page), table) {
		t.Errorf("the page's signal table is not %s:\n%s", table, page)
	}
	form := `[` + signUp.Attr() + `,&#34;`
	for _, name := range []string{"Name", "Email", "Address.City", "Bio", "Plan", "Terms"} {
		for _, kind := range []string{" c input-error ", " b aria-invalid ", " b hidden "} {
			if want := kind + form + name + `&#34;]"`; !strings.Contains(page, want) {
				t.Errorf("%s: no marker%s", name, want)
			}
		}
	}
	if !regexp.MustCompile(`<textarea id="Bio" name="Bio" data-ts-model="[^"]*"`).MatchString(page) {
		t.Errorf("the textarea is not bound with the marker alone:\n%s", page)
	}
}

// stylesLink finds the link to the built stylesheet.
var stylesLink = regexp.MustCompile(`<link rel="stylesheet" href="(/_templstack/styles-[0-9a-f]{24}\.css)">`)

// TestStyles: the page has no inline style, which style-src 'self' refuses;
// it links the stylesheet built from styles/app.css, which holds the
// example's rules.
func TestStyles(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/").Body
	link := stylesLink.FindStringSubmatch(page)
	if link == nil || strings.Contains(page, "<style") {
		t.Fatalf("no stylesheet link, or an inline style, in\n%s", page)
	}
	if css := c.Get(link[1]).Body; !strings.Contains(css, ".input-error{border-color:red}") {
		t.Errorf("%s lacks the error rule:\n%s", link[1], css)
	}
}

// TestIDs: a control's id, its label's for and its error element's id come
// from the id parameter when one is given, else from the field's name.
func TestIDs(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/").Clean()
	for _, want := range []string{`<label for="signup-city">City</label>`, `<span id="signup-city-error"`, `<label for="Name">Name</label>`, `<span id="Name-error"`} {
		if !strings.Contains(page, want) {
			t.Errorf("no %s in\n%s", want, page)
		}
	}
}

// TestLongNameRefused: the name goes into the redirect's destination, which
// has a length limit: a name that would not fit is a field error, never a
// refused redirect (a 500).
func TestLongNameRefused(t *testing.T) {
	for _, n := range []int{41, 5000} {
		v := valid()
		v.Set("Name", strings.Repeat("a", n))
		answer := uitest.New(t, Handler()).Submit("/", signUp, v, uitest.InPlace())
		if answer.Status != http.StatusUnprocessableEntity || answer.FormErrors()["Name"] == "" {
			t.Errorf("a name of %d bytes: %d %v", n, answer.Status, answer.FormErrors())
		}
	}
}
