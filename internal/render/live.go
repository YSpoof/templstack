package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strings"
)

// Live state (rx.LiveState) is state that something on the page keeps
// current in the browser: a restarting stream, a server event, a timer. In
// a layout that stays on screen the browser's value is newer than a new
// render's, so the frame digest (frame.go) leaves out its value where the
// browser follows it: its table entry counts as [id, TYPE], and the span a
// marker renders from it (a reactive text, an attribute's value, a class
// toggle, a style property, a binding's value or checked, a block's body)
// counts by its marker alone. Each such span is a function of the
// marker's expression and its captures alone, which the browser computes
// the same way; the expression's reference and every other capture stay
// in the digest, through the marker and the table. Where the value is
// rendered otherwise (a shard's argument, plain Go), it counts.
//
// A live resource (ui.Live) is kept current alike, by its generation: a
// marker that captures it counts by its marker alone, and a read of it in
// the frame counts by its name and arguments (resourceEntries).

// liveResourceWord is the word of a live resource's options (ResourceOf).
const liveResourceWord = "live"

// liveMarks are the marks of live state in a render's table.
type liveMarks struct {
	// live holds the identities (ID.Text) of live state; forms the entry
	// of each as the frame counts it, [id, TYPE], made at its first
	// capture.
	live  map[string]bool
	forms map[string]jsontext.Value
	// pinned holds the live state a shard took as an argument, whose
	// whole entry counts.
	pinned map[string]bool
	// cutStates holds the state declared in the body of a block whose
	// body the frame does not count (OpenBlock).
	cutStates map[string]bool
}

// MarkLive notes that the signal of identity id is live state. A render
// without a table notes nothing, and so does one that names no visitor
// (Cutting): its frame counts the value; nor is state declared inside a
// shard marked, whose content is the server's: there it is State.
func (rc *Context) MarkLive(id ID) {
	if rc == nil || rc.table == nil || !rc.NamedVisitor || id.InShard() {
		return
	}
	mark(&rc.table.marks.live, id.Text())
}

// mark sets key in *set, made on first use.
func mark(set *map[string]bool, key string) {
	if *set == nil {
		*set = map[string]bool{}
	}
	(*set)[key] = true
}

// Live reports whether a marker of the frame (Cutting) with captures
// renders a span from live state: one of them is live state or a live
// resource, or a derived value the generator rewrote whose own captures
// are (a derived value it did not rewrite holds a value of its own, which
// counts). False without a table, or while markers carry no token, which
// keeps a cut from being forged, and inside a block whose body the frame
// leaves out already (inCutBlock): a cut there would only cost a scan of
// the page. A block may read its live resource after its start (a for
// over it): any marker of the frame is scanned.
func (rc *Context) Live(captures []any) bool {
	if !MarkerTokens || !rc.Cutting() || rc.table == nil || rc.inCutBlock() {
		return false
	}
	return rc.table.marks.liveAmong(captures)
}

func (m *liveMarks) liveAmong(captures []any) bool {
	for _, c := range captures {
		if _, _, ref, inner, ok := DerivedOf(c); ok {
			if ref != "" && m.liveAmong(inner) {
				return true
			}
			continue
		}
		if id, _, ok := SignalOf(c); ok && m.live[id.Text()] {
			return true
		}
		if _, words, ok := ResourceOf(c); ok && slices.Contains(words, liveResourceWord) {
			return true
		}
	}
	return false
}

// PinLive notes that a shard takes args: the live state among them, and
// the live state a derived value among them is computed from, counts in
// the frame with its value, as the shard's content is the server's.
func (rc *Context) PinLive(args []any) {
	if rc == nil || rc.table == nil {
		return
	}
	var pin func(captures []any)
	pin = func(captures []any) {
		for _, c := range captures {
			if _, _, _, inner, ok := DerivedOf(c); ok {
				pin(inner)
			} else if id, _, ok := SignalOf(c); ok {
				mark(&rc.table.marks.pinned, id.Text())
			}
		}
	}
	pin(args)
}

// frameEntry returns the entry of key as FrameTable counts it: nothing for
// state declared in a cut block's body, [id, TYPE] for live state no shard
// took, else the entry e itself.
func (m *liveMarks) frameEntry(key string, e jsontext.Value) jsontext.Value {
	switch {
	case m.cutStates[key]:
		return nil
	case m.live[key] && !m.pinned[key] && m.forms[key] != nil:
		return m.forms[key]
	}
	return e
}

// noteForm keeps the frame's form of entry, the signal entry of key, when
// key is live state: [id, TYPE] of [id, TYPE, value].
func (m *liveMarks) noteForm(key string, entry any) {
	e, ok := entry.([]any)
	if !m.live[key] || !ok || len(e) != 3 {
		return
	}
	if raw, err := json.Marshal(e[:2], json.Deterministic(true)); err == nil {
		if m.forms == nil {
			m.forms = map[string]jsontext.Value{}
		}
		m.forms[key] = raw
	}
}

// ExactSpan returns the cut of part, the start of full, where the page
// holds full (Spans): full holds a marker with the render's token right
// after part, so part is what the render wrote there. The digest takes
// with in place of part. A part that is empty cuts nothing.
func ExactSpan(full, part, with string) Cut {
	if part == "" || !strings.HasPrefix(full, part) {
		return Cut{}
	}
	return Cut{mark: full, part: len(part), with: with}
}
