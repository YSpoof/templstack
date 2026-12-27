package ui

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/render"
)

// Problem is why a form's input did not become its field's value: the
// field error the framework writes before the form's function, which then
// does not run; or, FormTooLarge, why the whole submission was refused.
// ProblemText words it for the visitor.
type Problem int

const (
	NotWholeNumber    Problem = iota + 1 // an int field's value is no whole number, or does not fit
	NotNumber                            // a float64 field's value is no number
	NotYesNo                             // a bool field's value is not on, true or false
	UploadNeedsScript                    // a stored file field got no stored token, as without JavaScript
	UploadExpired                        // a stored file field's token expired
	UploadFailed                         // the browser could not upload a stored file field's file, or begin does not take its name
	UploadTooLarge                       // a stored file field's file would take more parts than the limit
	FormTooLarge                         // the submission's body or field count is over its form's limits: the plain text of the 413, for the field ""
)

// String returns the English text of p, the field error when the
// application words none.
func (p Problem) String() string { return render.Problem(p).String() }

// problemText is the function ProblemText set, nil for the defaults.
var problemText atomic.Pointer[func(*Cx, string, Problem) string]

// ProblemText sets the function that words a problem for the visitor: the
// field error of field, a path such as "Age" or "Items.0.Qty", in the
// request of cx, the one the form's function would get; for FormTooLarge,
// a problem of the whole form, field is "" and the text is the body of
// the 413, written as plain text, never HTML. The form is
// ui.FormName(cx.Request()). "" from fn leaves that field's English text
// (Problem.String), and ProblemText(nil) restores the defaults. Call it at
// start-up, before the handler serves; it is one function for the whole
// application. A field error the application writes (Invalid) never
// reaches fn. fn only words: cx is there to read the request (its
// language, its viewer), and what fn does through it to answer (Fail,
// Redirect, Emit, Stay) is ignored; a panic in fn, or a text of it that is
// not valid UTF-8, is logged as the form's failure (OnError) and that field
// keeps its English text. For UploadFailed
// fn also runs while a page that places a direct form renders, with the
// page's request (a GET, or another form's post) whose FormName is the form
// worded and whose FormKey is "": word from the request's language and
// viewer, never from posted values; a panic there is the worded form's
// failure, of status 0. For example:
//
//	ui.ProblemText(func(cx *ui.Cx, field string, p ui.Problem) string {
//		if lang(cx.Request()) == "pt" && p == ui.NotWholeNumber {
//			return "não é um número inteiro"
//		}
//		return ""
//	})
func ProblemText(fn func(cx *Cx, field string, p Problem) string) {
	if fn == nil {
		problemText.Store(nil)
		return
	}
	problemText.Store(&fn)
}

// wordProblem returns the field error of the problem p of field for the
// request of cx, whose answer has status. A panic of the function is
// reported as a form's failure and leaves the English text.
func wordProblem(cx *Cx, field string, p render.Problem, status int) string {
	return wordFormProblem(cx, FormName(cx.Request()), field, p, status)
}

// wordFormProblem is wordProblem for a field of the form name.
func wordFormProblem(cx *Cx, name, field string, p render.Problem, status int) string {
	if fn := problemText.Load(); fn != nil {
		text, err := callProblemText(*fn, cx, field, p)
		if err != nil {
			logFailure(cx.Request(), Failure{Kind: formEndpoint.key, Name: name, Status: status, Err: err}, "ui: ProblemText failed", formEndpoint.key, name, "field", field, "error", err)
		}
		if text != "" {
			return text
		}
	}
	return p.String()
}

// callProblemText returns fn's text for the problem p of field; a panic, or
// a text that is not valid UTF-8, is its error.
func callProblemText(fn func(*Cx, string, Problem) string, cx *Cx, field string, p render.Problem) (text string, err error) {
	defer recoverPanic(&err)
	if text = fn(cx, field, Problem(p)); !utf8.ValidString(text) {
		return "", fmt.Errorf("ui: the text of ProblemText %w", render.ErrNotUTF8)
	}
	return text, nil
}

// wordProblems returns the field errors of problems, by field, for the
// request of cx, answered 422.
func wordProblems(cx *Cx, problems map[string]render.Problem) map[string]string {
	errs := make(map[string]string, len(problems))
	for field, p := range problems {
		errs[field] = wordProblem(cx, field, p, http.StatusUnprocessableEntity)
	}
	return errs
}

// uploadTexts returns the text of UploadFailed of each stored file field of
// the direct form name for the page's request r, where it differs from the
// default (render.FormUploadTexts): nil without ProblemText, without r, or
// for another form. ProblemText gets a copy of r whose FormName is name.
func uploadTexts(r *http.Request, name string) map[string]string {
	f := lookupForm(name)
	if r == nil || f == nil || f.direct == nil || problemText.Load() == nil {
		return nil
	}
	r = namingForm(r, name)
	cx := &Cx{ctx: r.Context(), request: r}
	var texts map[string]string
	for _, field := range render.StoredFields(f.fields) {
		// Status 0: no answer carries these words (Failure.Status).
		if text := wordFormProblem(cx, name, field, render.UploadFailed, 0); text != render.UploadFailed.String() {
			if texts == nil {
				texts = map[string]string{}
			}
			texts[field] = text
		}
	}
	return texts
}

func init() { render.FormUploadTexts = uploadTexts }
