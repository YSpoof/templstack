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

// A password input that a method component writes is registered as any
// other (methods.templ), on a plain receiver and on a generic one: a 422
// whose page does not render the input's branch carries no password in the
// page's data (member o), and the form's descriptor lists the field as
// sensitive. The rule goes by input type: pinForm and codeForm share
// PinInput, so each lists both fields, Pin that only pinPanel writes as a
// password input and Code that only pinBox does.
func TestMethodPasswordsRegistered(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	for _, c := range []struct {
		name, field string
		view        templ.Component
	}{
		{"pagetest.pin", "Pin", pinPanel{}.Form()},
		{"pagetest.code", "Code", pinBox[bool]{}.Form()},
	} {
		page := ui.Page(func(*http.Request) templ.Component { return c.view })
		r := httptest.NewRequest(http.MethodPost, "/pin?_form="+c.name, strings.NewReader("Email=a%40b&"+c.field+"=hunter2"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		rw := httptest.NewRecorder()
		page.ServeHTTP(rw, r)
		if body := rw.Body.String(); rw.Code != http.StatusUnprocessableEntity || strings.Contains(body, "hunter2") || !strings.Contains(body, `"o":`) {
			t.Errorf("%s: %d %s", c.name, rw.Code, body)
		}
		if d := render.DescribeForm(c.name); !slices.Equal(d.Sensitive, []string{"Code", "Pin"}) {
			t.Errorf("%s: the descriptor lists %v as sensitive", c.name, d.Sensitive)
		}
	}
}
