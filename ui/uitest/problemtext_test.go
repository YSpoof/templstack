package uitest

import (
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// FormErrors returns the field errors as the application words them
// (ui.ProblemText), and the page rendered again shows them.
func TestFormErrorsWordedProblems(t *testing.T) {
	ui.ProblemText(func(cx *ui.Cx, field string, p ui.Problem) string {
		if p == ui.NotWholeNumber {
			return "não é um número inteiro"
		}
		return ""
	})
	t.Cleanup(func() { ui.ProblemText(nil) })
	c := New(t, fixture.App())
	in := url.Values{"Name": {"linus"}, "Age": {"abc"}}
	if errs := c.Submit("/signup", fixture.SignUp, in, InPlace()).FormErrors(); errs["Age"] != "não é um número inteiro" {
		t.Errorf("in place: %v", errs)
	}
	if a := c.Submit("/signup", fixture.SignUp, in); a.Status != http.StatusUnprocessableEntity || !strings.Contains(a.Clean(), "não é um número inteiro") {
		t.Errorf("page: %d\n%s", a.Status, a.Clean())
	}
}

// FormErrors returns the worded text of each problem the fixture can raise,
// not only NotWholeNumber of a plain field: NotYesNo of a bool (Dialog's
// Keep) and NotWholeNumber of a row's field under its full path
// (Items.1.Key of Order). The fixture has no float field and no *bool: those
// are tested in package ui (ui/problemtext2_test.go).
func TestFormErrorsWordedProblemsOfOtherFields(t *testing.T) {
	ui.ProblemText(func(cx *ui.Cx, field string, p ui.Problem) string {
		switch p {
		case ui.NotYesNo:
			return "não é sim ou não: " + field
		case ui.NotWholeNumber:
			return "não é um número inteiro: " + field
		}
		return ""
	})
	t.Cleanup(func() { ui.ProblemText(nil) })
	c := New(t, fixture.App())
	for _, test := range []struct {
		what string
		form any
		in   url.Values
		want map[string]string
	}{
		{"a bool", fixture.Dialog, url.Values{"Note": {"hi"}, "Keep": {"maybe"}}, map[string]string{"Keep": "não é sim ou não: Keep"}},
		{"a row's field", fixture.Order, url.Values{"Items.0.Key": {"1"}, "Items.0.Description": {"Pump"}, "Items.1.Key": {"x"}, "Items.1.Description": {"Hose"}},
			map[string]string{"Items.1.Key": "não é um número inteiro: Items.1.Key"}},
	} {
		if errs := c.Submit("/signup", test.form, test.in, InPlace()).FormErrors(); !maps.Equal(errs, test.want) {
			t.Errorf("%s: %v, want %v", test.what, errs, test.want)
		}
	}
}
