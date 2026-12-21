package uitest

import (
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
