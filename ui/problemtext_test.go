package ui

import (
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"
)

// portuguese is the Portuguese text of each problem.
var portuguese = map[Problem]string{
	NotWholeNumber:    "não é um número inteiro",
	NotNumber:         "não é um número",
	NotYesNo:          "não é sim ou não",
	UploadNeedsScript: "precisa de JavaScript para enviar",
	UploadExpired:     "expirou: escolha o arquivo de novo",
	UploadFailed:      "não pôde ser enviado",
	UploadTooLarge:    "é grande demais",
	FormTooLarge:      "o envio é grande demais",
}

// worded records each call of the function of setWords: the form, the
// field and the problem.
type worded struct {
	form, field string
	p           Problem
}

// setWords sets a ProblemText function for the test, restored after it:
// Portuguese for a request with the cookie lang=pt, English otherwise ("",
// the default); the field Skip is left to the default in both. It returns
// the calls made.
func setWords(t *testing.T) *[]worded {
	t.Helper()
	calls := &[]worded{}
	ProblemText(func(cx *Cx, field string, p Problem) string {
		*calls = append(*calls, worded{FormName(cx.Request()), field, p})
		if c, err := cx.Request().Cookie("lang"); err == nil && c.Value == "pt" && !strings.HasSuffix(field, "Skip") {
			return portuguese[p]
		}
		return ""
	})
	t.Cleanup(func() { ProblemText(nil) })
	return calls
}

// inPortuguese adds the cookie lang=pt to a request.
func inPortuguese(r *http.Request) { r.AddCookie(&http.Cookie{Name: "lang", Value: "pt"}) }

// fieldErrorsOf returns the field errors of a 422 answer of the runtime.
func fieldErrorsOf(t *testing.T, code int, body string) map[string]string {
	t.Helper()
	var answer struct {
		Errors map[string]string `json:"errors"`
	}
	if code != http.StatusUnprocessableEntity || json.Unmarshal([]byte(body), &answer) != nil {
		t.Fatalf("not a 422 of field errors: %d %q", code, body)
	}
	return answer.Errors
}

// Without a function, each problem is its English text.
func TestProblemDefaults(t *testing.T) {
	for p, want := range map[Problem]string{
		NotWholeNumber: "is not a whole number", NotNumber: "is not a number", NotYesNo: "is not yes or no",
		UploadNeedsScript: "needs JavaScript to upload", UploadExpired: "expired: choose the file again", UploadFailed: "could not be uploaded",
		UploadTooLarge: "is too large", FormTooLarge: "413 request body too large",
	} {
		if p.String() != want {
			t.Errorf("%d: %q, want %q", p, p.String(), want)
		}
	}
	rw := submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", "Yes=true&Agree=maybe", true, inPortuguese)
	if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); errs["Agree"] != "is not yes or no" {
		t.Errorf("no function: %v", errs)
	}
}

// The function words the problems of values that do not decode, for the
// request: in the 422 answer of the runtime, in the page rendered again,
// for a row's field under its full path and for a *bool; "" is the default,
// an error the application wrote is never passed, and nil restores the
// defaults. It is told the form by FormName.
func TestProblemTextWordsDecoding(t *testing.T) {
	calls := setWords(t)
	rw := submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", "Yes=true&Agree=maybe", true, inPortuguese)
	if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); errs["Agree"] != portuguese[NotYesNo] {
		t.Errorf("runtime, pt: %v", errs)
	}
	rw = submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", "Yes=true&Agree=maybe", true, nil)
	if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); errs["Agree"] != "is not yes or no" {
		t.Errorf("runtime, en: %v", errs)
	}
	if want := []worded{{"uiFormServe.yesNo", "Agree", NotYesNo}, {"uiFormServe.yesNo", "Agree", NotYesNo}}; !slices.Equal(*calls, want) {
		t.Errorf("calls %v, want %v", *calls, want)
	}
	rw = submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", "Yes=maybe&Agree=true", false, inPortuguese)
	if rw.Code != http.StatusUnprocessableEntity || !strings.Contains(rw.Body.String(), "<p>"+portuguese[NotYesNo]+"|</p>") {
		t.Errorf("page, pt: %d %q", rw.Code, rw.Body)
	}
	*calls = nil
	rw = submit(rowsPage, rowsTarget, "Items.0.Key=1&Items.1.Key=2&Items.1.Description=Hose&Items.1.Quantity=abc", false, inPortuguese)
	if rw.Code != http.StatusUnprocessableEntity || !strings.Contains(rw.Body.String(), "<li>Items.1.Quantity 2 Hose 0|"+portuguese[NotWholeNumber]+"|</li>") {
		t.Errorf("row, pt: %d %q", rw.Code, rw.Body)
	}
	if want := []worded{{"uiFormRows.order", "Items.1.Quantity", NotWholeNumber}}; !slices.Equal(*calls, want) {
		t.Errorf("row calls %v, want %v", *calls, want)
	}
	rw = submit(hiddenPage(), "/h?_form=uiFormHidden.carry", "S=&N=&B=true&P=maybe&Fixed=true", true, inPortuguese)
	if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); !maps.Equal(errs, map[string]string{"P": portuguese[NotYesNo]}) {
		t.Errorf("*bool, pt: %v", errs)
	}
	*calls = nil
	rw = submit(rowsPage, rowsTarget, twoRows+"&Case=row+error", false, inPortuguese)
	if !strings.Contains(rw.Body.String(), "|must be positive|") || len(*calls) != 0 {
		t.Errorf("ui.Invalid: %q, calls %v", rw.Body, *calls)
	}
	ProblemText(nil)
	rw = submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", "Yes=true&Agree=maybe", true, inPortuguese)
	if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); errs["Agree"] != "is not yes or no" {
		t.Errorf("after nil: %v", errs)
	}
}

type skipInput struct{ N, Skip int }

var formSkip = NewForm("uiProblemText.skip", func(cx *Cx, in skipInput) error { return nil })

// "" from the function leaves that field's default.
func TestProblemTextEmptyIsDefault(t *testing.T) {
	setWords(t)
	rw := submit(pageOf(templ.NopComponent), "/p?_form=uiProblemText.skip", "N=x&Skip=x", true, inPortuguese)
	if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); !maps.Equal(errs, map[string]string{"N": portuguese[NotWholeNumber], "Skip": "is not a whole number"}) {
		t.Errorf("errors %v", errs)
	}
}

// The problems of stored file fields: a value that is no token and an
// expired token; and the text of a file that could not be uploaded, which
// the begin hook answers for the browser.
func TestProblemTextWordsUploads(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	calls := setWords(t)
	code, body := postDirectAs(url.Values{"Cover": {"photo.jpg"}}.Encode(), inPortuguese)
	if errs := fieldErrorsOf(t, code, body); errs["Cover"] != portuguese[UploadNeedsScript] {
		t.Errorf("needs script: %v", errs)
	}
	synctest.Test(t, func(t *testing.T) {
		token := storedToken("Cover", "a")
		time.Sleep(tokenLife + time.Second)
		code, body := postDirectAs(url.Values{"Cover": {token}}.Encode(), inPortuguese)
		if errs := fieldErrorsOf(t, code, body); errs["Cover"] != portuguese[UploadExpired] {
			t.Errorf("expired: %v", errs)
		}
	})
	for edit, want := range map[*func(*http.Request)]string{ptr(inPortuguese): portuguese[UploadFailed], ptr[func(*http.Request)](nil): "could not be uploaded"} {
		rw := hook("begin", `{"field":"Cover","name":"a.png","type":"image/png","size":20}`, *edit)
		var answer struct {
			Failed string `json:"failed"`
		}
		if rw.Code != http.StatusOK || json.Unmarshal(rw.Body.Bytes(), &answer) != nil || answer.Failed != want {
			t.Errorf("begin: %d %s, want failed %q", rw.Code, rw.Body, want)
		}
	}
	for _, c := range *calls {
		if c.form != "formsDirect" || c.field != "Cover" {
			t.Errorf("call %v", c)
		}
	}
}

// A file over the part limit is the field error of begin's 422, which the
// browser shows at the field: worded for the request, "" the default.
func TestProblemTextWordsTooLarge(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	calls := setWords(t)
	withBegin(t, func(*Cx, FileInfo) (Parts, error) { return Parts{Ref: "made", Size: 1}, nil })
	begin := `{"field":"Cover","name":"a.png","type":"image/png","size":20000}`
	for _, edit := range []func(*http.Request){inPortuguese, nil} {
		want := portuguese[UploadTooLarge]
		if edit == nil {
			want = "is too large"
		}
		rw := hook("begin", begin, edit, "formsDirectNoSign")
		if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); !maps.Equal(errs, map[string]string{"Cover": want}) {
			t.Errorf("begin: %v, want %q", errs, want)
		}
	}
	if want := []worded{{"formsDirectNoSign", "Cover", UploadTooLarge}, {"formsDirectNoSign", "Cover", UploadTooLarge}}; !slices.Equal(*calls, want) {
		t.Errorf("calls %v, want %v", *calls, want)
	}
}

// setPanicking sets a ProblemText function that panics, restored after
// the test.
func setPanicking(t *testing.T) {
	t.Helper()
	ProblemText(func(*Cx, string, Problem) string { panic("no words") })
	t.Cleanup(func() { ProblemText(nil) })
}

// A panic of the function is reported once per panic and leaves the
// field's English text; the submission is answered as without a function.
func TestProblemTextPanicDecoding(t *testing.T) {
	captureCallLog(t)
	told := recordFailures(t)
	setPanicking(t)
	rw := submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", "Yes=maybe&Agree=maybe", true, nil)
	if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); !maps.Equal(errs, map[string]string{"Yes": "is not yes or no", "Agree": "is not yes or no"}) {
		t.Errorf("errors %v", errs)
	}
	failure := Failure{Kind: "form", Name: "uiFormServe.yesNo", Status: http.StatusUnprocessableEntity}
	wantFailures(t, "two panics", told(), failure, failure)
	for _, f := range told() {
		if f.Panic != "no words" || f.Stack == "" {
			t.Errorf("panic %v, stack %q", f.Panic, f.Stack)
		}
	}
}

// In begin, a panic of the function leaves the answer, and the abort of
// the upload, as they are without a function.
func TestProblemTextPanicBegin(t *testing.T) {
	captureCallLog(t)
	told := recordFailures(t)
	begin := func(size int) (int, string, []string) {
		resetDirect()
		rw := hook("begin", fmt.Sprintf(`{"field":"Cover","name":"a.png","type":"image/png","size":%d}`, size), nil, "formsDirectNoSign")
		var answer struct {
			Failed string            `json:"failed"`
			Errors map[string]string `json:"errors"`
		}
		_ = json.Unmarshal(rw.Body.Bytes(), &answer)
		return rw.Code, answer.Failed + fmt.Sprint(answer.Errors), directLog.aborted
	}
	withBegin(t, func(_ *Cx, f FileInfo) (Parts, error) {
		if f.Size > 100 {
			return Parts{Ref: "made", Size: 1}, nil
		}
		return Parts{Ref: "made", URLs: []string{"https://s.example/a"}}, nil
	})
	var plain [2][3]any
	for i, size := range []int{20, 20000} {
		code, text, aborted := begin(size)
		plain[i] = [3]any{code, text, fmt.Sprint(aborted)}
	}
	setPanicking(t)
	for i, size := range []int{20, 20000} {
		code, text, aborted := begin(size)
		if got := [3]any{code, text, fmt.Sprint(aborted)}; got != plain[i] {
			t.Errorf("size %d: %v, without a function %v", size, got, plain[i])
		}
	}
	wantFailures(t, "begin", told(), Failure{Kind: "form", Name: "formsDirectNoSign", Status: http.StatusOK}, Failure{Kind: "form", Name: "formsDirectNoSign", Status: http.StatusUnprocessableEntity})
}

// postDirectAs posts body to the direct form in place, edited by edit.
func postDirectAs(body string, edit func(*http.Request)) (int, string) {
	rw := submit(directPage, "/forms/direct?_form=formsDirect", body, true, edit)
	return rw.Code, rw.Body.String()
}

func ptr[T any](v T) *T { return &v }
