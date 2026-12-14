package coherence

import (
	"fmt"
	"reflect"

	"github.com/yspoof/templstack/rx"
)

// runGo calls a compiled case with one row of inputs. An error means the
// harness itself failed; a panic of the case is part of the outcome.
func runGo(fn reflect.Value, s shape, row []value) (outcome, error) {
	args := make([]reflect.Value, len(s.Params))
	var signals []reflect.Value
	for i, p := range s.Params {
		v, err := goValue(row[i], p.Elem)
		if err != nil {
			return outcome{}, fmt.Errorf("parameter %s: %w", p.Name, err)
		}
		if p.Derived {
			v = derivedMakers[p.Type](v)
		}
		if p.Signal {
			v = signalMakers[p.Type](v)
			signals = append(signals, v)
		}
		args[i] = v
	}

	out := outcome{Kind: "none"}
	var results []reflect.Value
	var message string
	var panicked bool
	if s.Shared {
		// The case literal makes the handler, which gets the rest.
		results, message, panicked = call(fn, args[:s.Outer])
		if !panicked {
			results, message, panicked = call(results[0], args[s.Outer:])
		}
	} else {
		results, message, panicked = call(fn, args)
	}
	if !panicked && s.Result == "func" {
		_, message, panicked = call(results[0], nil)
	}
	switch {
	case panicked:
		out = outcome{Kind: "panic", Message: message}
	case s.Result == "value":
		v, err := wireValue(results[0])
		if err != nil {
			return outcome{}, err
		}
		out = outcome{Kind: "value", Value: v, Text: textOf(results[0])}
	}

	for _, sig := range signals {
		v, err := wireValue(sig.MethodByName("Get").Call(nil)[0])
		if err != nil {
			return outcome{}, err
		}
		out.Signals = append(out.Signals, v)
	}
	return out, nil
}

// call recovers a panic and keeps its message, which for a runtime error is
// the text JavaScript must reproduce.
func call(fn reflect.Value, args []reflect.Value) (results []reflect.Value, message string, panicked bool) {
	defer func() {
		if r := recover(); r != nil {
			message, panicked = fmt.Sprint(r), true
		}
	}()
	return fn.Call(args), "", false
}

// textOf calls rx.Format through the value's kind, because reflect cannot
// instantiate the generic function for a type known only at run time.
func textOf(rv reflect.Value) string {
	switch rv.Kind() {
	case reflect.Int:
		return rx.Format(int(rv.Int()))
	case reflect.Float64:
		return rx.Format(rv.Float())
	case reflect.String:
		return rx.Format(rv.String())
	case reflect.Bool:
		return rx.Format(rv.Bool())
	}
	return ""
}
