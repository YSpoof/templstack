package ref

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/yspoof/templstack/internal/render"
)

// captureTypes holds, by expression table key, the type descriptor of each
// capture of each expression, as the translator wrote it: the same
// descriptors the browser reads from the table.
var captureTypes struct {
	sync.RWMutex
	byKey map[string][][]string
}

// RegisterCaptures records the capture types of the expressions of the
// table key, in table order. Generated code calls it from init, beside the
// registration of the table's JavaScript. The forms of this package check
// their captures against it, so that Go code that calls them by hand
// cannot, for example, put a string where the expression calls a
// procedure: the browser would call the procedure that string names. Two
// registrations of one key must agree.
func RegisterCaptures(key string, types [][]string) {
	captureTypes.Lock()
	defer captureTypes.Unlock()
	if old, ok := captureTypes.byKey[key]; ok {
		if !reflect.DeepEqual(old, types) {
			panic(fmt.Sprintf("ref.RegisterCaptures: key %q registered twice with different types", key))
		}
		return
	}
	if captureTypes.byKey == nil {
		captureTypes.byKey = map[string][][]string{}
	}
	captureTypes.byKey[key] = types
}

// scriptServed returns an error when the render of ctx may not write a
// marker of the expression ref, whose table the handler serving it does
// not serve (render.ScriptServed).
func scriptServed(ctx context.Context, ref string) error {
	key, _, _ := strings.Cut(ref, ".")
	return render.ScriptServed(ctx, key)
}

// checkCaptures checks the captures of the expression ref against the
// types its table registered: a procedure where the expression calls one, a
// shard or a form where it reads one's state, a resource where it reads
// one, a signal or derived value holding the
// declared type where it reads one, and a plain value of the declared type
// elsewhere. An expression of a table that registered no types, or that has
// no such entry, is not checked: the browser does not run an expression it
// does not know.
func checkCaptures(ref string, captures []any) error {
	key, index, _ := strings.Cut(ref, ".")
	i, err := strconv.Atoi(index)
	if err != nil {
		return nil // validRef was checked before
	}
	captureTypes.RLock()
	table, ok := captureTypes.byKey[key]
	captureTypes.RUnlock()
	if !ok || i >= len(table) {
		return nil
	}
	types := table[i]
	if len(types) != len(captures) {
		return fmt.Errorf("the expression takes %d captures, got %d", len(types), len(captures))
	}
	for pos, c := range captures {
		if got := captureType(c); got != types[pos] {
			return fmt.Errorf("capture %d is %s where the expression takes %s", pos, describe(got), describe(types[pos]))
		}
	}
	return nil
}

// captureType returns the descriptor of capture c as the translator would
// write it, or a description when c is no value of the vocabulary.
func captureType(c any) string {
	if _, ok := render.ProcOf(c); ok {
		return "p"
	}
	if _, ok := render.RefOf(c); ok {
		return "r"
	}
	if _, ok := render.ShardOf(c); ok {
		return "h"
	}
	if _, _, ok := render.ResourceOf(c); ok {
		return "q"
	}
	if _, _, ok := render.FormOf(c); ok {
		return "F"
	}
	if _, ok := c.(*string); ok {
		return "?t" // an optional string, nil or not
	}
	value, signal := c, ""
	if _, v, _, _, ok := render.DerivedOf(c); ok {
		value, signal = v, "s"
	} else if _, v, ok := render.SignalOf(c); ok {
		value, signal = v, "s"
	}
	if value == nil {
		return "nil"
	}
	d, err := render.Descriptor(reflect.TypeOf(value))
	if err != nil {
		return fmt.Sprintf("%T", c)
	}
	return signal + d
}

// describe says what a descriptor means, for messages.
func describe(d string) string {
	switch {
	case d == "nil" || strings.ContainsAny(d, "*. "):
		return "a " + d // not a descriptor: a Go type outside the vocabulary
	case d == "p":
		return "a procedure"
	case d == "r":
		return "an element reference"
	case d == "h":
		return "a shard"
	case d == "F":
		return "a form"
	case d == "q":
		return "a resource"
	case d == "?t":
		return "an optional string"
	case strings.HasPrefix(d, "s"):
		return "a signal of type " + d[1:]
	}
	return "a value of type " + d
}
