package ui

import (
	"net/http"
	"sync/atomic"

	"github.com/yspoof/templstack/internal/render"
)

// Problem is why a form's input did not become its field's value: the
// field error the framework writes before the form's function, which then
// does not run. ProblemText words it for the visitor.
type Problem int

const (
	NotWholeNumber    Problem = iota + 1 // an int field's value is no whole number, or does not fit
	NotNumber                            // a float64 field's value is no number
	NotYesNo                             // a bool field's value is not on, true or false
	UploadNeedsScript                    // a stored file field got no stored token, as without JavaScript
	UploadExpired                        // a stored file field's token expired
	UploadFailed                         // the browser could not upload a stored file field's file, or begin does not take its name
	UploadTooLarge                       // a stored file field's file would take more parts than the limit
)

// String returns the English text of p, the field error when the
// application words none.
func (p Problem) String() string { return render.Problem(p).String() }

// problemText is the function ProblemText set, nil for the defaults.
var problemText atomic.Pointer[func(*Cx, string, Problem) string]

// ProblemText sets the function that words a problem for the visitor: the
// field error of field, a path such as "Age" or "Items.0.Qty", in the
// request of cx, the one the form's function would get. The form is
// ui.FormName(cx.Request()). "" from fn leaves that field's English text
// (Problem.String), and ProblemText(nil) restores the defaults. Call it at
// start-up, before the handler serves; it is one function for the whole
// application. A field error the application writes (Invalid) never
// reaches fn. fn only words: cx is there to read the request (its
// language, its viewer), and what fn does through it to answer (Fail,
// Redirect, Emit, Stay) is ignored; a panic in fn is logged as the form's
// failure (OnError) and that field keeps its English text. For example:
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
	if fn := problemText.Load(); fn != nil {
		text, err := callProblemText(*fn, cx, field, p)
		if err != nil {
			r, name := cx.Request(), FormName(cx.Request())
			logFailure(r, Failure{Kind: formEndpoint.key, Name: name, Status: status, Err: err}, "ui: ProblemText failed", formEndpoint.key, name, "field", field, "error", err)
		}
		if text != "" {
			return text
		}
	}
	return p.String()
}

// callProblemText returns fn's text for the problem p of field, a panic
// as its error.
func callProblemText(fn func(*Cx, string, Problem) string, cx *Cx, field string, p render.Problem) (text string, err error) {
	defer recoverPanic(&err)
	return fn(cx, field, Problem(p)), nil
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
