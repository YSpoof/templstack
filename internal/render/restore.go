package render

import (
	"encoding/json/jsontext"
	"fmt"
	"reflect"
)

// Sent is the value a shard request sent for a signal of the shard's scope:
// the descriptor of its type and its encoded value. Package ui checks that
// Value decodes as a value of the type Type describes before the render.
type Sent struct {
	Type  string
	Value jsontext.Value
	err   error // why Value did not decode when a signal asked for it
}

// Restore makes signals of shard scopes that the render creates start from
// the values in sent, keyed by identity text ("2:0"), where the types agree.
func (rc *Context) Restore(sent map[string]Sent) { rc.sent = sent }

// Restored returns the sent value for the signal id of type t, and false
// when there is none for it: id lies outside every shard, nothing was sent
// for it, or it was sent with another type, which a new version of the
// component may have chosen, so the signal starts from its initial value.
// A value that does not decode, which ValidValue should have refused
// before the render, leaves the signal at its initial value and is
// recorded: RestoreError reports it, and the request fails with 400.
func (rc *Context) Restored(id ID, t reflect.Type) (reflect.Value, bool) {
	key := id.Text()
	s, ok := rc.sent[key]
	if !ok || id.Instance == "" {
		return reflect.Value{}, false
	}
	if d, err := Descriptor(t); err != nil || d != s.Type {
		return reflect.Value{}, false
	}
	v, err := DecodeValue(s.Value, t)
	if err != nil {
		s.err = fmt.Errorf("signal %s: %w", key, err)
		rc.sent[key] = s
		return reflect.Value{}, false
	}
	return v, true
}

// RestoreError returns the failure Restored recorded for the smallest key
// in byte order, the same whatever the map's order, or nil.
func (rc *Context) RestoreError() error {
	var first error
	var firstKey string
	for key, s := range rc.sent {
		if s.err != nil && (first == nil || key < firstKey) {
			first, firstKey = s.err, key
		}
	}
	return first
}
