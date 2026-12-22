package render

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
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

// fieldSegment is the rule of one segment of a field path: an exported Go
// identifier in ASCII.
var fieldSegment = regexp.MustCompile(`^[A-Z][A-Za-z0-9_]*$`)

// rowIndex is the rule of the index segment of a row's field: decimal,
// without leading zeros. Its value is compared with FormRows.
var rowIndex = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)

// ValidFieldPath reports whether path is a field path's form: up to 8
// segments joined by dots, each an exported ASCII identifier, with at most
// one row index (below FormRows) between two of them, at most 256 bytes.
// The key "" of the form-level error is not a path.
func ValidFieldPath(path string) bool {
	_, _, _, ok := SplitFieldPath(path)
	return ok
}

// SplitFieldPath splits a field path at its row index: head, the
// identifiers before it, row the index, and tail, the identifiers after
// it; without an index, head is path and row -1. ok is false for a path
// outside the grammar of ValidFieldPath.
func SplitFieldPath(path string) (head string, row int, tail string, ok bool) {
	if path == "" || len(path) > FormNameBytes {
		return "", -1, "", false
	}
	segments := strings.Split(path, ".")
	row, at := -1, -1
	for i, s := range segments {
		switch {
		case fieldSegment.MatchString(s):
		case at < 0 && i > 0 && i < len(segments)-1 && rowIndex.MatchString(s):
			n, err := strconv.Atoi(s)
			if err != nil || n >= FormRows {
				return "", -1, "", false
			}
			row, at = n, i
		default:
			return "", -1, "", false
		}
	}
	if at < 0 {
		return path, -1, "", len(segments) <= formDepth
	}
	if len(segments)-1 > formDepth {
		return "", -1, "", false
	}
	return strings.Join(segments[:at], "."), row, strings.Join(segments[at+1:], "."), true
}

// FormField is a leaf field of a form's input, or a row field: its index
// path and kind. FormFields makes them.
type FormField struct {
	index []int
	kind  reflect.Kind // String, Int, Float64, Bool, Slice, or Pointer for a file
	elem  reflect.Kind // the element's kind of a slice, Pointer for files, Struct for rows
	// pointer marks a *bool, *int or *float64 field: kind is the kind it
	// points to, and an absent or empty value leaves it nil.
	pointer bool
	// leaves are the fields of a row of a row field, by name, their index
	// paths relative to the row (formrows.go).
	leaves map[string]FormField
	// rows is the path of the row field of a row's field, else "".
	rows string
	// stored marks a stored file field: kind Struct for one StoredFile,
	// Slice of Struct for several.
	stored bool
	// sensitive marks a field never given back (SetSensitive).
	sensitive bool
}

// SetSensitive marks the fields paths of fields as sensitive (ui.Sensitive):
// Shown zeroes them, and an outcome gives back nothing of them. It returns
// an error for no path, a path that names no field (a row field and a row's
// field included), a file field, or a path given twice.
func SetSensitive(fields map[string]FormField, paths []string) error {
	if len(paths) == 0 {
		return errors.New("ui.Sensitive names no field")
	}
	for _, path := range paths {
		f, ok := fields[path]
		switch {
		case !ok || f.leaves != nil:
			return fmt.Errorf("ui.Sensitive: %q is no field of the input: name a field path such as \"Password\"; a row's field cannot be sensitive", path)
		case f.isFile() || f.stored:
			return fmt.Errorf("ui.Sensitive: %q is a file field, which is never given back", path)
		case f.sensitive:
			return fmt.Errorf("ui.Sensitive: %q is given twice", path)
		}
		f.sensitive = true
		fields[path] = f
	}
	return nil
}

// SetPassword marks the field path of fields as sensitive, as SetSensitive
// does, for a password input written for it: a leaf field, or a row's field
// named with any index, whose rows all hold it then; one sensitive already
// stays so. It returns an error for a path that names no leaf field, and
// for a file field.
func SetPassword(fields map[string]FormField, path string) error {
	f, row, ok := LookupField(fields, path)
	switch {
	case !ok:
		return fmt.Errorf("%q is no field of the input", path)
	case f.isFile() || f.stored:
		return fmt.Errorf("%q is a file field, which a password input does not send", path)
	}
	f.sensitive = true
	if row < 0 {
		fields[path] = f
		return nil
	}
	head, _, tail, _ := SplitFieldPath(path)
	fields[head].leaves[tail] = f
	return nil
}

// SensitiveFields returns the paths of the sensitive fields among fields,
// sorted, or nil: a row's field once, without its index (Users.Pin, as
// rowless writes it), which the browser matches in every row.
func SensitiveFields(fields map[string]FormField) []string {
	var paths []string
	for path, f := range fields {
		for tail, leaf := range f.leaves {
			if leaf.sensitive {
				paths = append(paths, path+"."+tail)
			}
		}
		if f.sensitive {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	return paths
}

// fieldPaths returns the paths of the fields among fields that is reports,
// sorted, or nil.
func fieldPaths(fields map[string]FormField, is func(FormField) bool) []string {
	var paths []string
	for path, f := range fields {
		if is(f) {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	return paths
}

// fileType is the type of a file field, one file; a slice of it takes
// several.
var fileType = reflect.TypeFor[*multipart.FileHeader]()

// isFile reports whether f is a file field, of one file or several.
func (f FormField) isFile() bool { return f.kind == reflect.Pointer || f.elem == reflect.Pointer }

// HasFiles reports whether fields hold a file field: the form is a
// multipart form.
func HasFiles(fields map[string]FormField) bool {
	for _, f := range fields {
		if f.isFile() {
			return true
		}
	}
	return false
}

// FileFields returns the paths of the file fields among fields, sorted:
// the fields of a multipart form whose parts carry files.
func FileFields(fields map[string]FormField) []string {
	return fieldPaths(fields, FormField.isFile)
}

// StoredFile is a file the browser uploaded straight to storage (ui.Direct):
// Ref is what the application's Begin returned, completed; Name, Type and
// Size are what the browser declared. The zero value is no file.
type StoredFile struct {
	Ref  string
	Name string
	Type string
	Size int64
}

// storedType is the type of a stored file field, one file; a slice of it
// takes several.
var storedType = reflect.TypeFor[StoredFile]()

// storedField returns the field at index of type t when t is StoredFile or
// a slice of it.
func storedField(t reflect.Type, index []int) (FormField, bool) {
	switch {
	case t == storedType:
		return FormField{index: index, kind: reflect.Struct, stored: true}, true
	case t.Kind() == reflect.Slice && t.Elem() == storedType:
		return FormField{index: index, kind: reflect.Slice, elem: reflect.Struct, stored: true}, true
	}
	return FormField{}, false
}

// StoredFields returns the paths of the stored file fields among fields,
// sorted, or nil.
func StoredFields(fields map[string]FormField) []string {
	return fieldPaths(fields, func(f FormField) bool { return f.stored })
}

// IsStored reports whether path is a stored file field among fields.
func IsStored(fields map[string]FormField, path string) bool { return fields[path].stored }

// SetStored sets the stored file field path of in, an input made by the
// decoding, to files: the first for a field of one file, zero without one;
// all of them for a slice, empty without one.
func SetStored(in reflect.Value, fields map[string]FormField, path string, files []StoredFile) {
	f := fields[path]
	field := in.FieldByIndex(f.index)
	if f.kind == reflect.Slice {
		slice := reflect.MakeSlice(field.Type(), 0, len(files))
		for _, file := range files {
			slice = reflect.Append(slice, reflect.ValueOf(file))
		}
		field.Set(slice)
		return
	}
	field.SetZero()
	if len(files) > 0 {
		field.Set(reflect.ValueOf(files[0]))
	}
}

// FormFields returns the leaf field paths of t, or an error naming the
// first field outside the field rule: t a struct; every field exported, in
// ASCII, untagged, not embedded, of type string, int, float64, bool (or a
// named type of one), *bool, *int or *float64, a slice of string, int or float64, a file
// (*multipart.FileHeader) or a slice of files, a stored file (StoredFile)
// or a slice of them, a slice of structs (rows,
// whose fields are scalars or named scalars: formrows.go), or a struct of
// these, at most 8 levels deep, a row's struct counted. A row field is an
// entry of its own, whose leaves LookupField finds.
func FormFields(t reflect.Type) (map[string]FormField, error) {
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("the input type %s is not a struct", t)
	}
	out := map[string]FormField{}
	return out, collectFields(t, "", nil, 1, out)
}

func collectFields(t reflect.Type, prefix string, index []int, depth int, out map[string]FormField) error {
	if depth > formDepth {
		return fmt.Errorf("%s nests structs deeper than %d levels", strings.TrimSuffix(prefix, "."), formDepth)
	}
	for i := range t.NumField() {
		f := t.Field(i)
		path := prefix + f.Name
		if err := checkField(f, path); err != nil {
			return err
		}
		// A leaf's name fits a body's names; a row's leaves are checked
		// with their index (collectRow).
		if (f.Type.Kind() != reflect.Struct || f.Type == storedType) && len(path) > FormNameBytes {
			return fmt.Errorf("field %s is named in %d bytes: a name is at most %d", path, len(path), FormNameBytes)
		}
		at := append(append([]int(nil), index...), i)
		// Files first: a pointer is no field otherwise.
		if f.Type == fileType {
			out[path] = FormField{index: at, kind: reflect.Pointer}
			continue
		}
		if f.Type.Kind() == reflect.Slice && f.Type.Elem() == fileType {
			out[path] = FormField{index: at, kind: reflect.Slice, elem: reflect.Pointer}
			continue
		}
		if f.Type == fileType.Elem() {
			return fmt.Errorf("field %s has type %s: a file field is a *multipart.FileHeader", path, f.Type)
		}
		if field, ok := storedField(f.Type, at); ok {
			out[path] = field
			continue
		}
		if f.Type.Kind() == reflect.Pointer && f.Type.Elem() == storedType {
			return fmt.Errorf("field %s has type *ui.StoredFile: a stored file field is a ui.StoredFile", path)
		}
		if kind, pointer, ok := scalarKind(f.Type); ok {
			out[path] = FormField{index: at, kind: kind, pointer: pointer}
			continue
		}
		switch kind := f.Type.Kind(); kind {
		case reflect.Slice:
			switch elem := f.Type.Elem().Kind(); elem {
			case reflect.String, reflect.Int, reflect.Float64:
				out[path] = FormField{index: at, kind: kind, elem: elem}
			case reflect.Struct:
				leaves, err := collectRow(f.Type.Elem(), path, depth+1)
				if err != nil {
					return err
				}
				out[path] = FormField{index: at, kind: kind, elem: elem, leaves: leaves}
			default:
				return fmt.Errorf("field %s is a slice of %s: a slice field holds string, int or float64 values, *multipart.FileHeader files, ui.StoredFile files, or rows (structs of scalars)%s", path, f.Type.Elem(), convertClause(f.Type.Elem()))
			}
		case reflect.Struct:
			if err := collectFields(f.Type, path+".", at, depth+1, out); err != nil {
				return err
			}
		default:
			return fmt.Errorf("field %s has type %s: a field is a string, int, float64, bool, a pointer to an int, float64 or bool, a slice of string, int or float64, a *multipart.FileHeader, a ui.StoredFile, a slice of either, a slice of structs (rows), or a struct of these%s", path, f.Type, convertClause(f.Type))
		}
	}
	return nil
}

// scalarKind returns the kind of a scalar field of type t: a string, an
// int, a float64 or a bool, or a pointer to an int, a float64 or a bool,
// whose kind is the one it points to (pointer); ok is false for any other.
func scalarKind(t reflect.Type) (kind reflect.Kind, pointer, ok bool) {
	switch k := t.Kind(); k {
	case reflect.String, reflect.Int, reflect.Float64, reflect.Bool:
		return k, false, true
	case reflect.Pointer:
		switch k := t.Elem().Kind(); k {
		case reflect.Int, reflect.Float64, reflect.Bool:
			return k, true, true
		}
	}
	return 0, false, false
}

// checkField returns an error naming path when the struct field f is
// embedded, not exported, not named in ASCII or tagged.
func checkField(f reflect.StructField, path string) error {
	switch {
	case f.Anonymous:
		return fmt.Errorf("field %s is embedded", path)
	case !f.IsExported():
		return fmt.Errorf("field %s is not exported", path)
	case !fieldSegment.MatchString(f.Name):
		return fmt.Errorf("field %s is not named in ASCII letters, digits and _", path)
	case f.Tag != "":
		return fmt.Errorf("field %s has a tag: a field's name is its Go name", path)
	}
	return nil
}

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
		if len(name) > FormNameBytes {
			return FormValues{}, fmt.Errorf("a field name is longer than %d bytes", FormNameBytes)
		}
		if !utf8.ValidString(name) {
			return FormValues{}, errors.New("a field name is not UTF-8")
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
