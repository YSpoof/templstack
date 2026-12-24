package render

import (
	"errors"
	"fmt"
	"mime/multipart"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The fields of a form's input: the paths that name them, by the field rule
// (FormFields), and what the framework notes of each. The decoding of a
// submission into them is formvalues.go's.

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
