package pagetest

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// renderSignIn renders SignInForm for a failed submission of signIn whose
// input is in and whose errors are errs.
func renderSignIn(t *testing.T, in SignIn, errs map[string]string) string {
	t.Helper()
	ctx := render.WithFormOutcome(ui.NewContext(context.Background()), &render.FormOutcome{Name: "pagetest.signIn", Input: reflect.ValueOf(in), Errors: errs})
	var b strings.Builder
	if err := SignInForm().Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// A password input never gets a value from Field, also on a form without
// ui.Sensitive: the 422 page holds no password.
func TestPasswordNotWrittenBack(t *testing.T) {
	page := renderSignIn(t, SignIn{Email: "ann", Password: "hunter2"}, map[string]string{"Email": "is no address"})
	if strings.Contains(page, "hunter2") || !strings.Contains(page, `value="ann"`) {
		t.Errorf("%s", page)
	}
}

// A hidden input gets no aria attributes; an error element announces its
// text politely, unless it has a role or aria-live of its own.
func TestFieldAccessibility(t *testing.T) {
	page := renderSignIn(t, SignIn{Email: "ann"}, map[string]string{"Email": "is no address"})
	for _, want := range []string{
		`<input type="hidden" name="Email" value="ann">`,
		`<input type="hidden" value="kept" name="Email">`,
		`<span role="alert" id="ts:pagetest.signIn:Email"></span>`,
		`<span aria-live="polite" id="ts:pagetest.signIn:Password"></span>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("no %s in\n%s", want, page)
		}
	}
}
