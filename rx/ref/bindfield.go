package ref

import (
	"context"
	"reflect"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// BindFieldRef is the generated form of BindField: the state of the field
// named field of the struct s holds, and the marker data-ts-model="TOKEN
// [SIGNAL, [FIELD]] OPTIONS". Go code outside a template calls it with its
// ctx where a template writes BindField, and BindFieldContentRef on the
// elements where Bind's form is BindContentRef. It panics, naming
// BindField, on a signal of another render, a value that is not a struct, a
// field the struct does not declare itself, a field that is no string,
// bool, int or float64, and options on a bool field.
func BindFieldRef[T any](ctx context.Context, s rx.Signal[T], field string, options ...rx.BindOption) templ.Attributer {
	return fieldAttrs(ctx, bindField, structField(s.Get(), field), options, s, []string{field})
}

// BindFieldContentRef is the generated form of BindField where Bind's is
// BindContentRef: the marker alone.
func BindFieldContentRef[T any](ctx context.Context, s rx.Signal[T], field string, options ...rx.BindOption) templ.Attributer {
	return fieldContent(ctx, bindField, structField(s.Get(), field), options, s, []string{field})
}

// bindField is the name of the binding in the messages.
const bindField = "rx.BindField"

// structField returns the field named field of the struct value. It panics,
// as BindFieldRef does, when value is no struct or field cannot be bound.
func structField[T any](value T, field string) reflect.Value {
	t := reflect.TypeFor[T]()
	if t.Kind() != reflect.Struct {
		panic(bindField + ": the signal must hold a struct, not " + t.String())
	}
	return reflect.ValueOf(value).Field(scalarField(bindField, t, field).Index[0])
}
