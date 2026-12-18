package render

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"reflect"
	"unicode/utf8"
)

// The decoding of a multipart submission (form-uploads): its text values
// by the rules of a URL-encoded one, its files into the file fields.

// formMemory is the file content ReadForm keeps in memory; the rest is
// stored in temporary files until the cleanup.
const formMemory = 1 << 20

// DecodeMultipart reads the multipart body with boundary into a new value
// of t, whose leaf fields are fields (FormFields): a part with a file name
// is a file, any other a text value. More than FormPairs parts, or text
// values over FormBodyBytes together, is ErrFormTooLarge; the errors of
// DecodeForm, a file for a field that is no file field, a second file for
// a one-file field, and a file name over FormFileNameBytes are other
// errors. The body's own limit is the
// caller's: its reader's error is returned wrapped. cleanup removes what
// the decoding stored; it is nil with an error, which leaves nothing
// stored.
func DecodeMultipart(body io.Reader, boundary string, t reflect.Type, fields map[string]FormField) (values FormValues, cleanup func(), err error) {
	form, err := multipart.NewReader(body, boundary).ReadForm(formMemory)
	if err != nil {
		if errors.Is(err, multipart.ErrMessageTooLarge) {
			return FormValues{}, nil, ErrFormTooLarge
		}
		return FormValues{}, nil, fmt.Errorf("the body is not multipart: %w", err)
	}
	values, err = DecodeMultipartForm(form, t, fields)
	if err != nil {
		_ = form.RemoveAll() // nothing to do about a file that stays
		return FormValues{}, nil, err
	}
	return values, func() { _ = form.RemoveAll() }, nil
}

// DecodeMultipartForm decodes the parsed parts of form, by the rules and
// limits of DecodeMultipart; it removes nothing.
func DecodeMultipartForm(form *multipart.Form, t reflect.Type, fields map[string]FormField) (FormValues, error) {
	parts, text := 0, 0
	for _, list := range form.Value {
		parts += len(list)
		for _, v := range list {
			text += len(v)
		}
	}
	for _, list := range form.File {
		parts += len(list)
	}
	if parts > FormPairs || text > FormBodyBytes {
		return FormValues{}, ErrFormTooLarge
	}
	out, err := decodePairs(form.Value, t, fields)
	if err != nil {
		return FormValues{}, err
	}
	for name, files := range form.File {
		if len(name) > FormNameBytes {
			return FormValues{}, fmt.Errorf("a field name is longer than %d bytes", FormNameBytes)
		}
		if !utf8.ValidString(name) {
			return FormValues{}, errors.New("a field name is not UTF-8")
		}
		for _, f := range files {
			if len(f.Filename) > FormFileNameBytes {
				return FormValues{}, fmt.Errorf("a file name of %s is longer than %d bytes", name, FormFileNameBytes)
			}
		}
		f, _, ok := LookupField(fields, name)
		if !ok || !f.isFile() {
			return FormValues{}, fmt.Errorf("%q names no file field", name)
		}
		field := out.Input.FieldByIndex(f.index)
		if f.kind == reflect.Slice {
			field.Set(reflect.AppendSlice(field, reflect.ValueOf(files)))
			continue
		}
		if len(files) > 1 {
			return FormValues{}, fmt.Errorf("%s takes one file and is given %d", name, len(files))
		}
		field.Set(reflect.ValueOf(files[0]))
	}
	return out, nil
}

// Shown returns a copy of the input in, a struct of a form's input, as a
// page shows it again: its file fields, stored ones included, and its
// sensitive fields cleared, a row's in every row: nil or zero, and empty
// slices. The files are
// removed once the submission is answered; a sensitive field is never
// given back.
func Shown(in reflect.Value, fields map[string]FormField) reflect.Value {
	out := reflect.New(in.Type()).Elem()
	out.Set(in)
	for _, f := range fields {
		if f.leaves != nil {
			shownRows(out.FieldByIndex(f.index), f.leaves)
			continue
		}
		if !f.isFile() && !f.stored && !f.sensitive {
			continue
		}
		field := out.FieldByIndex(f.index)
		if f.kind == reflect.Slice {
			field.Set(reflect.MakeSlice(field.Type(), 0, 0))
			continue
		}
		field.SetZero()
	}
	return out
}

// shownRows zeroes, in a copy of rows, the slice of a row field, the
// sensitive fields among leaves in every row (SetPassword), and leaves the
// slice alone when none is.
func shownRows(rows reflect.Value, leaves map[string]FormField) {
	var sensitive []FormField
	for _, leaf := range leaves {
		if leaf.sensitive {
			sensitive = append(sensitive, leaf)
		}
	}
	if len(sensitive) == 0 || rows.Len() == 0 {
		return
	}
	rows.Set(reflect.AppendSlice(reflect.MakeSlice(rows.Type(), 0, rows.Len()), rows))
	for i := range rows.Len() {
		for _, leaf := range sensitive {
			rows.Index(i).FieldByIndex(leaf.index).SetZero()
		}
	}
}
