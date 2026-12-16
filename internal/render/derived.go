package render

import "fmt"

// DerivedOf reports whether c is a derived value, with its identity and
// value, and for one whose expression the page references the reference and
// the captures of that expression; ref is empty otherwise. Package rx sets
// it, as SignalOf. A derived value is not a signal to SignalOf: the payload
// writer asks derived first.
var DerivedOf = func(c any) (id ID, value any, ref string, captures []any, ok bool) { return ID{}, nil, "", nil, false }

// derived returns the payload entry of a derived value c, or ok false when
// c is none. w.seen holds the keys (ID.Key) of the derived values already
// written in full in the same payload, one map per payload at every depth,
// so a chain of derived values that use one another stays linear in size:
//
//   - the first occurrence: [id, "=", REF, PAYLOAD], where PAYLOAD holds the
//     captures of expression REF;
//   - every later occurrence: [id, "="];
//   - a derived value without a reference, which `templstack generate` did not
//     rewrite: the signal entry [id, TYPE, value], which the browser keeps
//     constant.
//
// In a render that keeps a signal table the entry goes to the table, once
// per render, and the payload holds [id].
func (w writer) derived(c any) (entry any, ok bool, err error) {
	id, value, ref, captures, ok := DerivedOf(c)
	if !ok {
		return nil, false, nil
	}
	if t := w.rc.recording(); t != nil {
		if ref == "" {
			entry, err := t.recordSignal(id, func() (any, error) { return w.signal("derived value", id, value) }, w.rc.opaque == 0)
			return entry, true, err
		}
		entry, err := t.recordDerived(id, func() (any, error) { return w.full(id, ref, captures) }, w.rc.opaque == 0)
		return entry, true, err
	}
	switch {
	case ref == "":
		entry, err := w.signal("derived value", id, value)
		return entry, true, err
	case w.seen[id.Key]:
		return []any{id.Wire(), "="}, true, nil
	}
	w.seen[id.Key] = true
	entry, err = w.full(id, ref, captures)
	return entry, true, err
}

// full returns the entry [id, "=", REF, PAYLOAD] of a derived value.
func (w writer) full(id ID, ref string, captures []any) (any, error) {
	entries := make([]any, len(captures))
	for i, c := range captures {
		entry, err := w.entry(c)
		if err != nil {
			return nil, fmt.Errorf("derived value %s, capture %d: %w", id, i, err)
		}
		entries[i] = entry
	}
	return []any{id.Wire(), "=", ref, entries}, nil
}
