package rx

import (
	"reflect"

	"github.com/yspoof/templstack/internal/render"
)

// The hooks that let package ui take signals as shard arguments: read a
// shard parameter's type, and rebuild the signal a shard request sends.
func init() {
	render.SignalType = func(t reflect.Type) (reflect.Type, bool) {
		s, ok := zero(t).(shardSignal)
		if !ok {
			return nil, false
		}
		return s.valueType(), true
	}
	render.DerivedType = func(t reflect.Type) bool {
		_, ok := zero(t).(derivedCapture)
		return ok
	}
	render.MakeSignal = func(t reflect.Type, rc *render.Context, id render.ID, value reflect.Value) reflect.Value {
		return reflect.ValueOf(zero(t).(shardSignal).remake(rc, id, value.Interface()))
	}
	render.OwnerOf = func(c any) *render.Context {
		if o, ok := c.(owned); ok {
			return o.owner()
		}
		return nil
	}
}

// zero returns the zero value of t, nil for an interface type. Only its
// type matters: the methods below do not read the value.
func zero(t reflect.Type) any { return reflect.Zero(t).Interface() }

// shardSignal is implemented by every Signal[T].
type shardSignal interface {
	valueType() reflect.Type
	remake(rc *render.Context, id render.ID, value any) any
}

// valueType returns T.
func (Signal[T]) valueType() reflect.Type { return reflect.TypeFor[T]() }

// remake returns a new Signal[T] of the render rc with identity id, holding
// value, which has type T.
func (Signal[T]) remake(rc *render.Context, id render.ID, value any) any {
	return Signal[T]{state: &signalState[T]{id: id, rc: rc, value: value.(T)}}
}
