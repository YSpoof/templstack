package coherence

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"

	"github.com/yspoof/templstack/internal/coherence/cases"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// boundaries are the input values of design decision 8, by wire type.
var boundaries = map[string][]value{
	"int": intValues(math.MinInt64, math.MinInt64+1, -1<<53-1, -2, -1, 0, 1, 2, 3, 1<<53, 1<<53+1, math.MaxInt64-1, math.MaxInt64),
	"float": floatValues(math.NaN(), math.Inf(1), math.Inf(-1), 0, math.Copysign(0, -1), 1, -1, 0.1, 0.5, 1.5, -1.5, 1<<53, 1e21, math.SmallestNonzeroFloat64, math.MaxFloat64,
		// Where the text form switches between plain digits and an exponent.
		999999999999999900000.0, 1e-6, 9.999999999999999e-7, 1e-7, -1e21,
		123456789012345680000.0, 0.30000000000000004, 4.35, 0.000001234, 100),
	"string": stringValues("", "a", "b", "ab", "é", "", "😀", "a\x00", "héllo😀",
		// For the mapped string calls and parsing: Go's white space at both
		// ends, U+FEFF, which is no white space for Go, a replacement
		// pattern of JavaScript, an empty last field and decimal input.
		"\u0085a\u3000", "\ufeffa ", "$&", "a,b,", "1.234,56", "-0,50", "1e3", ".5", "-0.25", " 1.5 "),
	"bool":  {{"bool", "false"}, {"bool", "true"}},
	"event": eventValues([]string{"", "a", "héllo😀"}, []string{"", "Enter"}),
}

// eventInput is the state of a rx.Event as it travels to the driver.
type eventInput struct {
	Value   string
	Checked bool
	Key     string
}

func eventValues(texts, keys []string) []value {
	var out []value
	for _, text := range texts {
		for _, checked := range []bool{false, true} {
			for _, key := range keys {
				data, err := json.Marshal(eventInput{text, checked, key})
				if err != nil {
					panic(err)
				}
				out = append(out, value{"event", string(data)})
			}
		}
	}
	return out
}

func eventOf(text string) (reflect.Value, error) {
	var in eventInput
	if err := json.Unmarshal([]byte(text), &in); err != nil {
		return reflect.Value{}, err
	}
	return reflect.ValueOf(render.NewEvent(in.Value, in.Checked, in.Key)), nil
}

var eventType = reflect.TypeFor[rx.Event]()

func intValues(list ...int) []value {
	var out []value
	for _, n := range list {
		out = append(out, value{"int", strconv.Itoa(n)})
	}
	return out
}

func floatValues(list ...float64) []value {
	var out []value
	for _, f := range list {
		out = append(out, floatValue(f))
	}
	return out
}

func stringValues(list ...string) []value {
	var out []value
	for _, s := range list {
		out = append(out, value{"string", s})
	}
	return out
}

// baseOf is the wire type of a value type, or "" for any other type. Only
// int and float64 are accepted among the numeric kinds, as in the spec, and
// only structs whose fields are all exported values.
func baseOf(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Slice:
		if baseOf(t.Elem()) != "" {
			return "slice"
		}
	case reflect.Struct:
		for i := range t.NumField() {
			if f := t.Field(i); !f.IsExported() || f.Anonymous || baseOf(f.Type) == "" {
				return ""
			}
		}
		return "struct"
	case reflect.Int:
		return "int"
	case reflect.Float64:
		return "float"
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "bool"
	}
	return ""
}

// rx.State is generic, and reflect cannot instantiate a generic function
// with a type known only at run time, so each signal type the spec allows
// gets its constructor here.
var signalMakers = map[reflect.Type]func(reflect.Value) reflect.Value{
	reflect.TypeFor[rx.Signal[int]]():     makeSignal[int],
	reflect.TypeFor[rx.Signal[float64]](): makeSignal[float64],
	reflect.TypeFor[rx.Signal[string]]():  makeSignal[string],
	reflect.TypeFor[rx.Signal[bool]]():    makeSignal[bool],
	// The composite signal types the cases use.
	reflect.TypeFor[rx.Signal[cases.Person]]():  makeSignal[cases.Person],
	reflect.TypeFor[rx.Signal[[]int]]():         makeSignal[[]int],
	reflect.TypeFor[rx.Signal[[]cases.Point]](): makeSignal[[]cases.Point],
	reflect.TypeFor[rx.Signal[[]cases.Toast]](): makeSignal[[]cases.Toast],
}

// derivedMakers does the same for rx.Derived.
var derivedMakers = map[reflect.Type]func(reflect.Value) reflect.Value{
	reflect.TypeFor[rx.Computed[int]]():          makeDerived[int],
	reflect.TypeFor[rx.Computed[cases.Person]](): makeDerived[cases.Person],
}

func makeDerived[T any](value reflect.Value) reflect.Value {
	return reflect.ValueOf(rx.Derived(ui.NewContext(context.Background()), value.Interface().(T)))
}

func makeSignal[T any](initial reflect.Value) reflect.Value {
	return reflect.ValueOf(rx.State(ui.NewContext(context.Background()), initial.Interface().(T)))
}

// param is one parameter of a case. Elem is the value type: the parameter's
// own type, or T for an rx.Signal[T] or an rx.Computed[T].
type param struct {
	Name    string
	Type    reflect.Type
	Elem    reflect.Type
	Base    string
	Signal  bool
	Derived bool
}

// shape is what the harness needs to know about a case's function type.
type shape struct {
	Params []param
	// Result is "value", "none", or "func" for a func() that both sides call
	// once before signals are read.
	Result string
	// Shared marks a case of the map Shared (sharedShapeOf): its first
	// Outer parameters are the case literal's, the others the returned
	// handler's.
	Shared bool
	Outer  int
}

// shapeOf checks a case's function type against the vocabulary of the spec.
// names are the parameter names from the source.
func shapeOf(t reflect.Type, names []string) (shape, error) {
	if t.Kind() != reflect.Func || t.IsVariadic() {
		return shape{}, fmt.Errorf("case is %s, not a non-variadic function", t)
	}
	params, err := paramsOf(t, names)
	if err != nil {
		return shape{}, err
	}
	s := shape{Params: params}
	switch {
	case t.NumOut() == 0:
		s.Result = "none"
	case t.NumOut() > 1:
		return shape{}, fmt.Errorf("case has %d results", t.NumOut())
	case t.Out(0) == reflect.TypeFor[func()]():
		s.Result = "func"
	case baseOf(t.Out(0)) != "":
		s.Result = "value"
	default:
		return shape{}, fmt.Errorf("case has unsupported result type %s", t.Out(0))
	}
	return s, nil
}

// paramsOf checks the parameters of function type t, named names.
func paramsOf(t reflect.Type, names []string) ([]param, error) {
	if t.NumIn() != len(names) {
		return nil, fmt.Errorf("source has %d parameters, compiled function %d", len(names), t.NumIn())
	}
	var params []param
	for i := range t.NumIn() {
		p := param{Name: names[i], Type: t.In(i), Elem: t.In(i)}
		_, p.Signal = signalMakers[p.Type]
		_, p.Derived = derivedMakers[p.Type]
		if p.Signal || p.Derived {
			get, _ := p.Type.MethodByName("Get")
			p.Elem = get.Type.Out(0)
		}
		p.Base = baseOf(p.Elem)
		if p.Type == eventType {
			p.Base = "event"
		}
		if p.Base == "" {
			return nil, fmt.Errorf("parameter %s has unsupported type %s", p.Name, p.Type)
		}
		params = append(params, p)
	}
	return params, nil
}

// sharedShapeOf is the shape of a case of the map Shared: a function that
// returns the handler under test. names are the case literal's parameters,
// inner the handler's. The inputs cover both; the result is the handler's.
func sharedShapeOf(t reflect.Type, names, inner []string) (shape, error) {
	if t.Kind() != reflect.Func || t.IsVariadic() || t.NumOut() != 1 || t.Out(0).Kind() != reflect.Func {
		return shape{}, fmt.Errorf("shared case is %s, not a function that returns a function", t)
	}
	outer, err := paramsOf(t, names)
	if err != nil {
		return shape{}, err
	}
	handler, err := shapeOf(t.Out(0), inner)
	if err != nil {
		return shape{}, fmt.Errorf("returned handler: %w", err)
	}
	handler.Params = append(outer, handler.Params...)
	handler.Shared, handler.Outer = true, len(outer)
	return handler, nil
}

// inputs is the cross product of the boundary values of every parameter.
func inputs(params []param) [][]value {
	rows := [][]value{nil}
	for _, p := range params {
		var next [][]value
		for _, row := range rows {
			for _, v := range boundaryValues(p.Elem, p.Base) {
				next = append(next, append(slices.Clone(row), v))
			}
		}
		rows = next
	}
	return rows
}
