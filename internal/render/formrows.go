package render

import (
	"fmt"
	"reflect"
)

// Rows (forms): a slice of structs in a form's input, whose fields are
// named with the row's index, Items.0.Description. A row field is one
// entry of the field table, its leaves in a table of their own, so no
// entry is reached through a slice: LookupField is the only way from a
// name to a row's field, and it checks the grammar first.

// collectRow returns the leaves of the row struct t of the row field
// rows, at depth: scalars, named scalars and pointers to them only
// (scalarKind), each named so that its
// name with the index 999 fits FormNameBytes.
func collectRow(t reflect.Type, rows string, depth int) (map[string]FormField, error) {
	switch {
	case depth > formDepth:
		return nil, fmt.Errorf("%s nests structs deeper than %d levels", rows, formDepth)
	case t == fileType.Elem():
		return nil, fmt.Errorf("field %s has type []%s: a file field is a *multipart.FileHeader, and rows hold no files", rows, t)
	case t.NumField() == 0:
		return nil, fmt.Errorf("field %s is a slice of a struct without fields: a row has a field at least", rows)
	}
	leaves := map[string]FormField{}
	for i := range t.NumField() {
		f := t.Field(i)
		path := rows + "." + f.Name
		if err := checkField(f, path); err != nil {
			return nil, err
		}
		kind, pointer, ok := scalarKind(f.Type)
		if !ok {
			return nil, fmt.Errorf("field %s has type %s: a row's field is a string, int, float64 or bool, a pointer to an int, float64 or bool, or a named type of one; a row holds no struct, slice or file%s", path, f.Type, convertClause(f.Type))
		}
		if n := len(rows) + len(".999.") + len(f.Name); n > FormNameBytes {
			return nil, fmt.Errorf("field %s is named in %d bytes in row 999: a name is at most %d", path, n, FormNameBytes)
		}
		leaves[f.Name] = FormField{index: []int{i}, kind: kind, pointer: pointer, rows: rows}
	}
	return leaves, nil
}

// LookupField returns the leaf field of fields that name, a body name or
// an error key, names, and the row of a row's field (-1 for any other
// field). A name outside the grammar of ValidFieldPath is not found before
// any lookup; a name without an index finds a field that is no row field;
// one with an index finds a leaf of the row field before the index.
func LookupField(fields map[string]FormField, name string) (f FormField, row int, ok bool) {
	head, row, tail, ok := SplitFieldPath(name)
	if !ok {
		return FormField{}, -1, false
	}
	if row < 0 {
		f, ok = fields[name]
		return f, -1, ok && f.leaves == nil
	}
	rows, ok := fields[head]
	if !ok || rows.leaves == nil {
		return FormField{}, -1, false
	}
	f, ok = rows.leaves[tail]
	if !ok {
		return FormField{}, -1, false
	}
	return f, row, true
}

// rowCount is the rule of the row indexes of a submission: the rows of a
// row field whose names carry indexes. They run from 0 without a gap, so
// the slice holds one row per distinct index sent, each named in the body:
// no row is made up, and the rows are bounded by the names sent.
func rowCount(indexes map[int]bool) (int, error) {
	highest := -1
	for i := range indexes {
		highest = max(highest, i)
	}
	if highest+1 != len(indexes) {
		return 0, fmt.Errorf("%d rows are sent and the highest index is %d: the indexes do not run from 0 without a gap", len(indexes), highest)
	}
	return len(indexes), nil
}

// fieldValue returns the value of the leaf field f in the input in, of
// row row for a row's field, whose row slice is made (decodePairs).
func fieldValue(in reflect.Value, fields map[string]FormField, f FormField, row int) reflect.Value {
	if row < 0 {
		return in.FieldByIndex(f.index)
	}
	return in.FieldByIndex(fields[f.rows].index).Index(row).FieldByIndex(f.index)
}
