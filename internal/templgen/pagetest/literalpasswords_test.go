package pagetest

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// The text posted for a control the page writes as a password input is
// nowhere in the document's 422, with the default setup, however the input is
// written: by hand with a constant name, a row's by f.Name through a
// component, in a block that is closed, with a name known at run time only
// (none of the form's values travel then, and the server's HTML shows them
// all the same), or in HTML no template writes. An input whose type a
// function gives, never password, withholds nothing.
func TestLiteralPasswordsWithheld(t *testing.T) {
	for _, c := range []struct {
		name, body string
		page       templ.Component
		sensitive  []string
		travels    bool // the other values, in member o
	}{
		{"pagetest.literal", "Pin=hunter2&Hidden=hunter2&Users.0.Name=ann&Users.0.Pin=hunter2&Users.1.Name=bob&Users.1.Pin=hunter2", literalPage(), []string{"Hidden", "Pin", "Users.Pin"}, true},
		{"pagetest.loose", "Pin=hunter2", loosePage(), nil, false},
		{"pagetest.typed", "Since=1990-02-03", typedPage(), nil, true},
		{"pagetest.raw", "Pin=hunter2&Spare=hunter2", rawPage(), nil, true},
	} {
		page := ui.Page(func(*http.Request) templ.Component { return c.page })
		r := httptest.NewRequest(http.MethodPost, "/p?_form="+c.name, strings.NewReader("Email=a%40b&"+c.body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		rw := httptest.NewRecorder()
		page.ServeHTTP(rw, r)
		body := rw.Body.String()
		if rw.Code != http.StatusUnprocessableEntity || strings.Contains(body, "hunter2") {
			t.Errorf("%s: %d, the password in %s", c.name, rw.Code, body)
		}
		if c.name != "pagetest.literal" && !strings.Contains(body, "a@bis taken") {
			t.Errorf("%s: the server's HTML lacks what was typed: %s", c.name, body)
		}
		if strings.Contains(body, `"o":[["`+c.name+`","",{"Email":["a@b"]`) != c.travels || strings.Contains(body, `"o":`) != c.travels {
			t.Errorf("%s: the other values travel: want %v in %s", c.name, c.travels, body)
		}
		if d := render.DescribeForm(c.name); !slices.Equal(d.Sensitive, c.sensitive) {
			t.Errorf("%s: the descriptor lists %v as sensitive, want %v", c.name, d.Sensitive, c.sensitive)
		}
	}
}
