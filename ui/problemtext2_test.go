package ui

import (
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// answeringCalls are the calls of a Cx that answer a submission, each worded to
// do nothing but call: Fail, Redirect, Emit and Stay, all of which a form's
// Cx accepts (Stay panics outside a form's function; the Cx of ProblemText
// is the form's).
var answeringCalls = map[string]func(cx *Cx){
	"Fail":     func(cx *Cx) { cx.Fail(http.StatusForbidden) },
	"Redirect": func(cx *Cx) { cx.Redirect("/elsewhere") },
	"Emit":     func(cx *Cx) { cx.Emit("app:worded", "detail") },
	"Stay":     func(cx *Cx) { cx.Stay(KeepValues) },
}

// What ProblemText's function does through its Cx to answer (Fail,
// Redirect, Emit, Stay) is ignored: alone or all together the answer is
// still the 422 with the worded text, in place and as a document, with no
// Location, event, stay or refresh header, no failure told, and the form's
// function not run.
func TestProblemTextAnsweringCallsAreIgnored(t *testing.T) {
	captureCallLog(t)
	told := recordFailures(t)
	t.Cleanup(func() { ProblemText(nil) })
	all := func(cx *Cx) {
		for _, name := range []string{"Fail", "Redirect", "Emit", "Stay"} {
			answeringCalls[name](cx)
		}
	}
	cases := map[string]func(cx *Cx){"all": all}
	maps.Copy(cases, answeringCalls)
	for name, call := range cases {
		ProblemText(func(cx *Cx, field string, p Problem) string {
			call(cx)
			return "dito"
		})
		runs := formRuns.Load()
		rw := submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", "Yes=true&Agree=maybe", true, nil)
		if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); !maps.Equal(errs, map[string]string{"Agree": "dito"}) {
			t.Errorf("%s, in place: %v", name, errs)
		}
		rw = submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", "Yes=maybe&Agree=true", false, nil)
		if rw.Code != http.StatusUnprocessableEntity || !strings.Contains(rw.Body.String(), "<p>dito|</p>") {
			t.Errorf("%s, document: %d %q", name, rw.Code, rw.Body)
		}
		// The in place answer is checked again for its headers, the
		// document's above.
		for _, runtime := range []bool{true, false} {
			rw = submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", "Yes=maybe&Agree=true", runtime, nil)
			for _, h := range []string{"Location", emitHeader, stayHeader, refreshHeader} {
				if v := rw.Header().Get(h); v != "" {
					t.Errorf("%s, runtime %v: header %s = %q", name, runtime, h, v)
				}
			}
		}
		if got := formRuns.Load(); got != runs {
			t.Errorf("%s: the form's function ran %d times", name, got-runs)
		}
	}
	wantFailures(t, "answeringCalls calls", told())
}

type floatInput struct {
	Price float64
	Count *int
}

var formFloat = NewForm("uiProblemText2.float", func(cx *Cx, in floatInput) error { return nil })

// NotNumber of a float field, which the uitest fixture has none of, and
// NotWholeNumber of a *int, are worded in the 422 answer in place.
func TestProblemTextWordsNumbers(t *testing.T) {
	setWords(t)
	rw := submit(pageOf(templ.NopComponent), "/p?_form=uiProblemText2.float", "Price=x&Count=y", true, inPortuguese)
	want := map[string]string{"Price": portuguese[NotNumber], "Count": portuguese[NotWholeNumber]}
	if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); !maps.Equal(errs, want) {
		t.Errorf("errors %v, want %v", errs, want)
	}
}
