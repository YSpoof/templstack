package render

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The decoding of form submissions: a URL-encoded body into a struct, by
// the field rule (FormFields) and the decoding rules of the forms
// capability. Pinned with the browser in browser/testdata/forms.json.

const (
	// FormBodyBytes bounds a submission's body, and the text values of a
	// multipart one together.
	FormBodyBytes = 1 << 20
	// FormUploadBytes bounds the body of a multipart submission unless the
	// form sets its own limit (ui.UploadLimit).
	FormUploadBytes = 8 << 20
	// FormPairs bounds the name-value pairs of a submission.
	FormPairs = 1000
	// FormNameBytes bounds a field name.
	FormNameBytes = 256
	// FormFileNameBytes bounds an uploaded file's name, as the standard
	// library hands it over (multipart.FileHeader.Filename).
	FormFileNameBytes = 255
	// FormRows bounds the rows of a row field: indexes run from 0 to 999.
	FormRows = 1000
	// formDepth bounds the nesting of structs in a form's input.
	formDepth = 8
)

// Problem is why a value the visitor sent did not become its field's
// value: a field error the framework writes, which package ui words
// (ui.Problem, of the same values). Its String is the English text.
type Problem int

const (
	// Values the visitor sent that do not parse.
	NotWholeNumber Problem = iota + 1
	NotNumber
	NotYesNo
	// Stored file fields (UploadFailed set by the browser,
	// browser/testdata/direct.json; UploadTooLarge answered by begin).
	UploadNeedsScript
	UploadExpired
	UploadFailed
	UploadTooLarge
	// The whole submission, over its form's limits (ErrFormTooLarge): the
	// text of package ui's 413, not a field error.
	FormTooLarge
)

// String returns the English text of p.
func (p Problem) String() string {
	switch p {
	case NotWholeNumber:
		return "is not a whole number"
	case NotNumber:
		return "is not a number"
	case NotYesNo:
		return "is not yes or no"
	case UploadNeedsScript:
		return "needs JavaScript to upload"
	case UploadExpired:
		return "expired: choose the file again"
	case UploadFailed:
		return "could not be uploaded"
	case UploadTooLarge:
		return "is too large"
	case FormTooLarge:
		return "413 request body too large"
	}
	return fmt.Sprintf("Problem(%d)", int(p))
}

// ErrFormTooLarge is the error of a body or a pair count over the limits:
// 413.
var ErrFormTooLarge = errors.New("the submission is too large")

// FormValues is a decoded submission: the input, and the problems of
// values that did not parse, by field path. Stored holds the values of each stored file
// field by path, as sent, the empty ones dropped: package ui opens them
// (SetStored), the field is zero until then.
type FormValues struct {
	Input    reflect.Value
	Problems map[string]Problem
	Stored   map[string][]string
	// Texts are the values sent, by name, of the fields that are no files,
	// as sent: what a control shows again (FormOutcome.FieldText).
	Texts map[string][]string
	// Shards is the value of the pair ShardsPair, nil without it; Resources
	// the value of ResourcesPair.
	Shards, Resources []string
}

// ShardsPair is the pair of a submission in place that carries the shard
// instances a form declared with ui.Refreshes may render, and
// ResourcesPair the one that carries the resource sets it may read
// (add-single-flight). Neither names a field, since a field's name starts
// with a capital letter.
const (
	ShardsPair    = "_shards"
	ResourcesPair = "_resources"
)

// DecodeForm reads a URL-encoded body into a new value of t, whose leaf
// fields are fields (FormFields). A body over FormBodyBytes or with more
// than FormPairs pairs is ErrFormTooLarge; a malformed body, a name over
// FormNameBytes, invalid UTF-8, a name that is no field, a scalar given
// twice, or row indexes of a row field that do not run from 0 without a
// gap is another error. A value of a scalar field that does not parse, a
// number or a bool other than on, true and false, is a field error, not an
// error.
func DecodeForm(body io.Reader, t reflect.Type, fields map[string]FormField) (FormValues, error) {
	raw, err := io.ReadAll(io.LimitReader(body, FormBodyBytes+1))
	if err != nil {
		return FormValues{}, err
	}
	if len(raw) > FormBodyBytes {
		return FormValues{}, ErrFormTooLarge
	}
	text := string(raw)
	if strings.Count(text, "&")+1 > FormPairs {
		return FormValues{}, ErrFormTooLarge
	}
	values, err := url.ParseQuery(text)
	if err != nil {
		return FormValues{}, errors.New("the body is not URL-encoded")
	}
	return decodePairs(values, t, fields)
}

// decodePairs decodes the text values of a submission, by name, into a new
// value of t, by the rules of DecodeForm, ShardsPair and ResourcesPair
// taken out. A file field takes only the empty
// value, of a file input left empty, and stays without a file. The names
// are looked up first, then the row slices are made (rowCount), then the
// values set.
func decodePairs(values url.Values, t reflect.Type, fields map[string]FormField) (FormValues, error) {
	out := FormValues{Input: reflect.New(t).Elem(), Problems: map[string]Problem{}, Stored: map[string][]string{}, Texts: map[string][]string{}}
	type named struct {
		name string
		f    FormField
		row  int
		list []string
	}
	found := make([]named, 0, len(values))
	indexes := map[string]map[int]bool{} // of each row field, by its path
	for name, list := range values {
		if err := checkName(name); err != nil {
			return FormValues{}, err
		}
		if name == ShardsPair || name == ResourcesPair {
			if len(list) > 1 {
				return FormValues{}, fmt.Errorf("%s is given %d times", name, len(list))
			}
			if name == ShardsPair {
				out.Shards = list
			} else {
				out.Resources = list
			}
			continue
		}
		f, row, ok := LookupField(fields, name)
		if !ok {
			return FormValues{}, fmt.Errorf("%q names no field", name)
		}
		for _, v := range list {
			if !utf8.ValidString(v) {
				return FormValues{}, fmt.Errorf("the value of %s is not UTF-8", name)
			}
		}
		if f.kind != reflect.Slice && len(list) > 1 {
			return FormValues{}, fmt.Errorf("%s is given %d times", name, len(list))
		}
		if f.isFile() {
			if slices.ContainsFunc(list, func(v string) bool { return v != "" }) {
				return FormValues{}, fmt.Errorf("%s is a file field and is given text", name)
			}
			continue
		}
		if f.stored {
			for _, v := range list {
				if v != "" {
					out.Stored[name] = append(out.Stored[name], v)
				}
			}
			continue
		}
		if row >= 0 {
			if indexes[f.rows] == nil {
				indexes[f.rows] = map[int]bool{}
			}
			indexes[f.rows][row] = true
		}
		found = append(found, named{name, f, row, list})
		out.Texts[name] = list
	}
	for path, seen := range indexes {
		n, err := rowCount(seen)
		if err != nil {
			return FormValues{}, fmt.Errorf("%s: %w", path, err)
		}
		field := out.Input.FieldByIndex(fields[path].index)
		field.Set(reflect.MakeSlice(field.Type(), n, n))
	}
	for _, p := range found {
		setField(fieldValue(out.Input, fields, p.f, p.row), p.f, p.list, p.name, out.Problems)
	}
	// An absent slice is empty, not nil.
	for _, f := range fields {
		if field := out.Input.FieldByIndex(f.index); f.kind == reflect.Slice && field.IsNil() {
			field.Set(reflect.MakeSlice(field.Type(), 0, 0))
		}
	}
	return out, nil
}

// checkName returns the error of a name of a submission, a text value's or
// a file's, that is over FormNameBytes or not UTF-8.
func checkName(name string) error {
	switch {
	case len(name) > FormNameBytes:
		return fmt.Errorf("a field name is longer than %d bytes", FormNameBytes)
	case !utf8.ValidString(name):
		return errors.New("a field name is not UTF-8")
	}
	return nil
}

// setField sets field to the values of its name.
func setField(field reflect.Value, f FormField, list []string, name string, errs map[string]Problem) {
	switch {
	case f.pointer:
		setPointer(field, f.kind, list[0], name, errs)
	case f.kind != reflect.Slice:
		setScalar(field, f.kind, list[0], name, errs)
	default:
		slice := reflect.MakeSlice(field.Type(), len(list), len(list))
		for i, v := range list {
			setScalar(slice.Index(i), f.elem, v, name, errs)
		}
		field.Set(slice)
	}
}

// setPointer sets field, a pointer field, to a new value that text sets by
// the rule of kind, the kind it points to. An empty text, spaces trimmed
// for a number, leaves it nil, and so does one that does not parse, which
// records the field's error.
func setPointer(field reflect.Value, kind reflect.Kind, text, name string, errs map[string]Problem) {
	if text == "" || kind != reflect.Bool && strings.Trim(text, " \t\n\f\r") == "" {
		return
	}
	v := reflect.New(field.Type().Elem())
	if setScalar(v.Elem(), kind, text, name, errs); errs[name] == 0 {
		field.Set(v)
	}
}

// htmlFloat is an HTML valid floating-point number.
var htmlFloat = regexp.MustCompile(`^-?([0-9]+(\.[0-9]+)?|\.[0-9]+)([eE][-+]?[0-9]+)?$`)

// wholeText is an optional minus and decimal digits.
var wholeText = regexp.MustCompile(`^-?[0-9]+$`)

// setScalar sets v from text by the rule of its kind. A number that does
// not parse, or does not fit v, and a bool other than on, true and false
// record the field's first error.
func setScalar(v reflect.Value, kind reflect.Kind, text, name string, errs map[string]Problem) {
	fieldError := func(p Problem) {
		if _, ok := errs[name]; !ok {
			errs[name] = p
		}
	}
	switch kind {
	case reflect.String:
		v.SetString(text)
	case reflect.Bool:
		switch text {
		case "on", "true":
			v.SetBool(true)
		case "false":
		default:
			fieldError(NotYesNo)
		}
	case reflect.Int:
		text = strings.Trim(text, " \t\n\f\r")
		if text == "" {
			return
		}
		n, err := strconv.ParseInt(text, 10, 64)
		if !wholeText.MatchString(text) || err != nil || v.OverflowInt(n) {
			fieldError(NotWholeNumber)
			return
		}
		v.SetInt(n)
	case reflect.Float64:
		text = strings.Trim(text, " \t\n\f\r")
		if text == "" {
			return
		}
		f, err := strconv.ParseFloat(text, 64)
		if !htmlFloat.MatchString(text) || err != nil || v.OverflowFloat(f) {
			fieldError(NotNumber)
			return
		}
		v.SetFloat(f)
	}
}
