package ui

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

// The forms of these tests, with names unique in the package's tests.
var (
	_ = NewForm("uiFailureTest.formPanic", func(*Cx, struct{ Secret string }) error { panic("boom") })
	_ = NewForm("uiFailureTest.formError", func(*Cx, struct{}) error { return errors.New("db down") })
	_ = NewForm("uiFailureTest.formField", func(*Cx, struct{}) error { return Invalid("Emial", "x") })
	_ = NewForm("uiFailureTest.formStatus", func(cx *Cx, _ struct{}) error { cx.Fail(http.StatusOK); return nil })
	_ = NewForm("uiFailureTest.formEmpty", func(cx *Cx, _ struct{}) error { cx.Redirect(""); return nil })
	_ = NewForm("uiFailureTest.formInvalid", func(*Cx, struct{}) error { return Invalid("", "no") })
	_ = NewForm("uiFailureTest.formChosen", func(cx *Cx, _ struct{}) error { cx.Fail(http.StatusForbidden); return nil })
)

// A form's failures reach the error hook once, with kind form and the
// form's name; a 422, a chosen status and a refused submission are not
// told.
func TestFormFailuresTold(t *testing.T) {
	captureCallLog(t)
	page := editPage(false)
	for name, body := range map[string]string{
		"uiFailureTest.formPanic":  "Secret=hidden",
		"uiFailureTest.formError":  "",
		"uiFailureTest.formField":  "",
		"uiFailureTest.formStatus": "",
		"uiFailureTest.formEmpty":  "",
	} {
		for _, runtime := range []bool{false, true} {
			got := recordFailuresAgain(t)
			rw := submit(page, "/edit?_form="+name, body, runtime, nil)
			wantFailures(t, name, got(), Failure{Kind: "form", Name: name, Status: 500})
			if rw.Code != 500 || strings.Contains(rw.Body.String(), "boom") {
				t.Errorf("%s: %d %q", name, rw.Code, rw.Body)
			}
			if f := got(); len(f) == 1 && (f[0].Err == nil || strings.Contains(f[0].Err.Error(), "hidden")) {
				t.Errorf("%s: %v", name, f[0].Err)
			}
		}
	}
	for what, c := range map[string]struct {
		target, body string
		status       int
	}{
		"field errors":  {"/edit?_form=uiFailureTest.formInvalid", "", 422},
		"chosen status": {"/edit?_form=uiFailureTest.formChosen", "", 403},
		"refused":       {"/edit?_form=uiFailureTest.formInvalid", "Nope=1", 400},
		"unknown form":  {"/edit?_form=uiFailureTest.nothing", "", 404},
	} {
		got := recordFailuresAgain(t)
		if rw := submit(page, c.target, c.body, false, nil); rw.Code != c.status {
			t.Errorf("%s: %d, want %d", what, rw.Code, c.status)
		}
		wantFailures(t, what, got())
	}
}
