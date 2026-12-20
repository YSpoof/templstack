package ref

import (
	"context"
	"reflect"
	"strconv"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
)

// BindAtRef is the generated form of BindAt: the field's state from the row
// of the first element of rows whose Key field equals key (the field's zero
// value when none has it) and the marker data-ts-model="TOKEN [SIGNAL, KEY,
// FIELD] OPTIONS". Go code outside a template, a helper that returns
// attributes for example, calls it with its ctx where a template writes
// BindAt. Like BindRef it writes the value attribute, or for a bool field
// checked, which an element that writes its own would have twice: the
// generator writes BindAtContentRef there, and a helper for such an element
// calls that itself. It panics, naming BindAt, on a signal of another
// render, a row that is not a struct or has no Key field of the key's type,
// a field the row does not have, Key as the field, a field that is no
// string, bool, int or float64, and options on a bool field.
func BindAtRef[R any, K ~int | ~string](ctx context.Context, rows rx.Signal[[]R], key K, field string, options ...rx.BindOption) templ.Attributer {
	return fieldAttrs(ctx, bindAt, rowField(rows.Get(), key, field), options, rows, key, field)
}

// BindAtContentRef is the generated form of BindAt on a textarea, a select,
// an input that writes its own value attribute and a checkbox that writes
// its own checked: the marker alone, as BindContentRef writes it.
func BindAtContentRef[R any, K ~int | ~string](ctx context.Context, rows rx.Signal[[]R], key K, field string, options ...rx.BindOption) templ.Attributer {
	return fieldContent(ctx, bindAt, rowField(rows.Get(), key, field), options, rows, key, field)
}

// fieldAttrs returns what BindRef, BindAtRef and BindFieldRef write for the
// bound value v: its state, value with v's text form or checked for a bool,
// then the marker over captures, the signal first. call names the binding
// in the panics.
func fieldAttrs(ctx context.Context, call string, v reflect.Value, options []rx.BindOption, captures ...any) templ.Attributer {
	var attrs templ.OrderedAttributes
	if checkbox(call, v, options) {
		attrs = templ.OrderedAttributes{{Key: "checked", Value: v.Bool()}, model(ctx, call, nil, captures...)}
	} else {
		attrs = templ.OrderedAttributes{{Key: "value", Value: render.FormatValue(v)}, model(ctx, call, options, captures...)}
	}
	liveAttrs(ctx, attrs, 0, nil, captures)
	return attrs
}

// fieldContent returns the marker alone, as fieldAttrs writes it, and
// records v's text form for the options of a select and the content of a
// textarea (render.Context.Bound).
func fieldContent(ctx context.Context, call string, v reflect.Value, options []rx.BindOption, captures ...any) templ.Attributer {
	checkbox(call, v, options) // panics on options for a checkbox
	attrs := templ.OrderedAttributes{model(ctx, call, options, captures...)}
	if rc := render.From(ctx); rc != nil {
		rc.Bound(render.FormatValue(v), true)
	}
	return attrs
}

// bindAt is the name of the binding in the messages.
const bindAt = "rx.BindAt"

// rowField returns the field named field of the first row whose Key equals
// key, or the field's zero value when no row has the key. It panics, as
// BindAtRef does, when R, K or field cannot make a keyed binding.
func rowField[R any, K ~int | ~string](rows []R, key K, field string) reflect.Value {
	t := reflect.TypeFor[R]()
	if t.Kind() != reflect.Struct {
		panic(bindAt + ": the rows must be structs, not " + t.String())
	}
	keyField, ok := ownField(t, "Key")
	if !ok || keyField.Type != reflect.TypeFor[K]() {
		panic(bindAt + ": " + t.String() + " needs a Key field of type " + reflect.TypeFor[K]().String() + " to be bound by key")
	}
	if field == "Key" {
		panic(bindAt + ": the Key field cannot be bound: writing it would move the binding to another row")
	}
	target := scalarField(bindAt, t, field)
	for _, row := range rows {
		if v := reflect.ValueOf(row); v.Field(keyField.Index[0]).Interface().(K) == key {
			return v.Field(target.Index[0])
		}
	}
	return reflect.Zero(target.Type)
}

// scalarField returns the field named field that the struct type t declares
// itself. It panics, in the message of call, when t has no such field or the
// field holds no string, bool, int or float64.
func scalarField(call string, t reflect.Type, field string) reflect.StructField {
	target, ok := ownField(t, field)
	if !ok {
		panic(call + ": " + t.String() + " has no field " + strconv.Quote(field))
	}
	switch target.Type.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Float64:
	default:
		panic(call + ": field " + strconv.Quote(field) + " of " + t.String() + " has type " + target.Type.String() + ", which holds no string, bool, int or float64")
	}
	return target
}

// ownField returns the exported field name of the struct type t that t
// declares itself: not an embedded field, nor one promoted from it.
func ownField(t reflect.Type, name string) (reflect.StructField, bool) {
	f, ok := t.FieldByName(name)
	return f, ok && f.IsExported() && !f.Anonymous && len(f.Index) == 1
}
