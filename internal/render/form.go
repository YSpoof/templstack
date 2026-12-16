package render

import (
	"context"
	"net/url"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Forms in renders: the outcome of a failed submission, which the page
// rendered again for it shows, and the capture of a form in a payload.

// FormOf reports whether c is a form instance, and its name and key, ""
// for the form itself (ui.Form.At). Package ui sets it.
var FormOf = func(c any) (name, key string, ok bool) { return "", "", false }

// FormKeyBytes is the longest key of a form instance, in bytes.
const FormKeyBytes = 128

// ValidFormKey reports whether key can be the key of a form instance: 1 to
// FormKeyBytes bytes of valid UTF-8 without control characters.
func ValidFormKey(key string) bool {
	return key != "" && len(key) <= FormKeyBytes && utf8.ValidString(key) && !strings.ContainsFunc(key, unicode.IsControl)
}

// FormUpload returns the upload limit of the form name, and whether it is
// a multipart form: its input has a file field. Package ui sets it.
var FormUpload = func(name string) (limit int64, multipart bool) { return 0, false }

// FormDirect returns the paths of the stored file fields of the form name,
// sorted, when it uploads them straight to storage (ui.Direct), else nil.
// Package ui sets it.
var FormDirect = func(name string) []string { return nil }

// FormPlaced returns an error when the form name may not stand in the
// render of ctx: its package's middleware did not run for the request.
// Package ui sets it.
var FormPlaced = func(ctx context.Context, name string) error { return nil }

// FormOutcome is a failed submission of the instance Key of the form Name
// ("" for the form itself): its decoded input and its errors by field path,
// "" for the form-level error.
type FormOutcome struct {
	Name, Key string
	Input     reflect.Value
	Errors    map[string]string
}

type formOutcomeKey struct{}

// WithFormOutcome returns ctx carrying the outcome o of the submission the
// render shows.
func WithFormOutcome(ctx context.Context, o *FormOutcome) context.Context {
	return context.WithValue(ctx, formOutcomeKey{}, o)
}

// FormOutcomeOf returns the outcome in ctx of the instance key of the form
// name, or nil when the render shows no failed submission of it.
func FormOutcomeOf(ctx context.Context, name, key string) *FormOutcome {
	o, _ := ctx.Value(formOutcomeKey{}).(*FormOutcome)
	if o == nil || o.Name != name || o.Key != key {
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
// [NAME, ERRORS], or [NAME, KEY, ERRORS] for an instance with a key, the
// errors of the submission the render shows.
type FormCapture struct {
	Name, Key string
	Errors    map[string]string
}

// FormAction returns the action of the instance key of the form name on the
// page of the URL r: r's path and query with _form set to name and, for a
// key, _key to key, an existing _form and _key removed. For no URL, a URL
// below AssetsPath (a shard rendered again) or a path that would name
// another host, it is "?_form=NAME" (and "&_key=KEY"): the runtime posts to
// the document's URL.
func FormAction(r *url.URL, name, key string) string {
	set := "_form=" + url.QueryEscape(name)
	if key != "" {
		set += "&_key=" + url.QueryEscape(key)
	}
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
// and _key parameters and its empty pairs, as written.
func WithoutFormQuery(raw string) []string {
	var kept []string
	for pair := range strings.SplitSeq(raw, "&") {
		key, _, _ := strings.Cut(pair, "=")
		if k, err := url.QueryUnescape(key); pair == "" || err == nil && (k == "_form" || k == "_key") {
			continue
		}
		kept = append(kept, pair)
	}
	return kept
}
