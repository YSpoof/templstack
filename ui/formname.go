package ui

import (
	"context"
	"net/http"
)

// FormName returns the name of the form a request addresses: the first
// _form of the query of a POST, a form submission's or a direct upload
// hook's (_upload); "" for every other request, a GET and a POST without
// _form included. A page data request carries no _form; one that is sent
// with it gets the name, while the framework serves it as a data request
// and runs no form: a gate then refuses more than it must, never less. An
// upload hook without _form
// names no form: the framework answers it before any middleware, and
// FormName returns "". A gate that admits a page by its path, such as a
// sign-in page, asks it to admit only that page's forms there: a form is
// submitted to any page whose chain covers its package (docs/forms.md,
// "Where a form posts"), so
//
//	if name := ui.FormName(r); name != "" && !slices.Contains(public[r.URL.Path], name) {
//		// refuse
//	}
//
// It reads the method and the query alone, never the body, as the
// framework does: it tells what the request asks for, which any client can
// send, and the framework then answers 404 for a name that is no form
// served there. While a page renders the words of a direct form for
// ProblemText, the request given to it names that form.
func FormName(r *http.Request) string {
	if name, ok := r.Context().Value(wordedFormKey{}).(string); ok {
		return name
	}
	if r.Method != http.MethodPost {
		return ""
	}
	return r.URL.Query().Get(formQuery)
}

// wordedFormKey is the key of the context of the request a page hands
// ProblemText while it words a direct form's fields (uploadTexts): its
// value, the form's name, is what FormName returns.
type wordedFormKey struct{}

// namingForm returns a shallow copy of r whose context names the form name
// for FormName.
func namingForm(r *http.Request, name string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), wordedFormKey{}, name))
}
