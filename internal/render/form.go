package render

import (
	"context"
	"net/url"
	"reflect"
	"strings"
)

// Forms in renders: the outcome of a failed submission, which the page
// rendered again for it shows, and the capture of a form in a payload.

// FormOf reports whether c is a form, and its name. Package ui sets it.
var FormOf = func(c any) (name string, ok bool) { return "", false }

// FormUpload returns the upload limit of the form name, and whether it is
// a multipart form: its input has a file field. Package ui sets it.
var FormUpload = func(name string) (limit int64, multipart bool) { return 0, false }

// FormPlaced returns an error when the form name may not stand in the
// render of ctx: its package's middleware did not run for the request.
// Package ui sets it.
var FormPlaced = func(ctx context.Context, name string) error { return nil }

// FormOutcome is a failed submission of the form Name: its decoded input
// and its errors by field path, "" for the form-level error.
type FormOutcome struct {
	Name   string
	Input  reflect.Value
	Errors map[string]string
}

type formOutcomeKey struct{}

// WithFormOutcome returns ctx carrying the outcome o of the submission the
// render shows.
func WithFormOutcome(ctx context.Context, o *FormOutcome) context.Context {
	return context.WithValue(ctx, formOutcomeKey{}, o)
}

// FormOutcomeOf returns the outcome in ctx of the form name, or nil when
// the render shows no failed submission of it.
func FormOutcomeOf(ctx context.Context, name string) *FormOutcome {
	o, _ := ctx.Value(formOutcomeKey{}).(*FormOutcome)
	if o == nil || o.Name != name {
		return nil
	}
	return o
}

// HasFormOutcome reports whether ctx carries the outcome of a failed
// submission.
func HasFormOutcome(ctx context.Context) bool {
	o, _ := ctx.Value(formOutcomeKey{}).(*FormOutcome)
	return o != nil
}

// FormCapture is the payload entry of a form captured by an expression:
// [NAME, ERRORS], the errors of the submission the render shows.
type FormCapture struct {
	Name   string
	Errors map[string]string
}

// FormAction returns the action of the form name on the page of the URL r:
// r's path and query with _form set to name, an existing _form replaced.
// For no URL, a URL below AssetsPath (a shard rendered again) or a path
// that would name another host, it is "?_form=NAME": the runtime posts to
// the document's URL.
func FormAction(r *url.URL, name string) string {
	set := "_form=" + url.QueryEscape(name)
	// A path that starts with // or /\ would name another host: a mux
	// cleans it, a handler without one may not.
	path := ""
	if r != nil {
		path = r.EscapedPath()
	}
	if r == nil || strings.HasPrefix(r.Path, AssetsPath) || strings.HasPrefix(path, "//") || strings.HasPrefix(path, `/\`) {
		return "?" + set
	}
	return path + "?" + strings.Join(append(WithoutFormQuery(r.RawQuery), set), "&")
}

// WithoutFormQuery returns the pairs of the raw query without its _form
// parameters and its empty pairs, as written.
func WithoutFormQuery(raw string) []string {
	var kept []string
	for pair := range strings.SplitSeq(raw, "&") {
		key, _, _ := strings.Cut(pair, "=")
		if k, err := url.QueryUnescape(key); pair == "" || err == nil && k == "_form" {
			continue
		}
		kept = append(kept, pair)
	}
	return kept
}
