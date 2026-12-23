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
//
// URL state (rx.Query, rx.QueryFlag, a handle's Use) is cut alike, by a mark
// of its own: the browser sets it from the address after every swap
// (browser/urlState.js applyUrl). Its value is the address's, not one
// visitor's, so a page of no named visitor leaves it out too, while live
// state, live shards and live resources count whole there. Its entry counts
// as [id, TYPE, BINDING]: the binding is what the browser reads the address
// by, so layouts that differ in a key, an initial value or a word (flag,
// shared, render) are different frames.
//
// A block's body is more than its captures say: a component in it reads the
// request, a resource or a form's submitted values, and none of them counts
// once the body is cut. Live state is the author's word that the browser
// keeps the block current; URL state says nothing of the kind, so it never
// cuts a body (FollowedLive).
//
// The server's Set of a State or of live state ends the mark (NoteSet): the
// table holds the value of a signal's first capture, and a span is cut only
// while the frame counts, in the marker or the table, each other value it was
// rendered with. URL state is never Set there (rx.Signal.Set panics).

// liveResourceWord is the word of a live resource's options (ResourceOf).
const liveResourceWord = "live"

// liveMarks are the marks of live state and URL state in a render's table.
type liveMarks struct {
	// live and url hold the identities (ID.Text) of live state and of URL
	// state; forms the entry of each as the frame counts it (noteForm),
	// made at its first capture.
	live, url map[string]bool
	forms     map[string]jsontext.Value
	// set holds the signals the server Set (NoteSet).
	set map[string]bool
	// pinned holds the state a shard took as an argument, whose whole
	// entry counts.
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

// MarkURL notes that the signal of identity id is URL state that holds the
// value of the request's address. A render without a table notes nothing;
// one that names no visitor notes it too.
func (rc *Context) MarkURL(id ID) {
	if rc != nil && rc.table != nil {
		mark(&rc.table.marks.url, id.Text())
	}
}

// NoteSet notes that the server Set the signal of identity id, a State's
// too: a marker rendered from now on with it among its captures cuts
// nothing (Followed), since the value it shows may not be the one the table
// holds; and it is live state no more, whose whole entry counts. A span
// written before showed the value the browser starts from or follows, and
// stays cut.
func (rc *Context) NoteSet(id ID) {
	if rc == nil || rc.table == nil {
		return
	}
	m, key := &rc.table.marks, id.Text()
	mark(&m.set, key)
	delete(m.live, key)
}

// mark sets key in *set, made on first use.
func mark(set *map[string]bool, key string) {
	if *set == nil {
		*set = map[string]bool{}
	}
	(*set)[key] = true
}

// Followed reports whether the frame leaves out the span that a marker of
// the frame (InFrame) with captures renders: one of them is URL state or,
// on a render that names its visitor, live state or a live resource, or a
// derived value the generator rewrote whose own captures are (a derived
// value it did not rewrite holds a value of its own, which counts). The
// other captures count through the marker and the table, so live state
// beside URL state still does for no named visitor; one that does not
// (uncounted) makes it false. False without a table, or while markers carry
// no token, which keeps a cut from being forged, and inside a block whose
// body the frame leaves out already (inCutBlock): a cut there would only
// cost a scan of the page. A block may read its live resource after its
// start (a for over it): any marker of the frame is scanned.
func (rc *Context) Followed(captures []any) bool { return rc.follows(captures, true) }

// FollowedLive is Followed for the body of a block with captures: live
// state or a live resource among them, on a render that names its visitor,
// leaves it out; URL state does not.
func (rc *Context) FollowedLive(captures []any) bool { return rc.follows(captures, false) }

// follows is Followed, with url, and FollowedLive.
func (rc *Context) follows(captures []any, url bool) bool {
	return rc.cutsHere() && rc.table.marks.among(captures, rc.NamedVisitor, url) && !rc.uncounted(captures)
}

// CutsAddress reports whether the frame leaves out a value rc writes now
// that is the address of the page's request, its path and query, and nothing
// else: the action of a form without ui.Action (rx/ref FormRef). It holds
// for a page of no named visitor too, as for URL state: an address is no
// visitor's data, and the browser writes the value again for the address it
// shows (browser/formMarker.js addressForms), so none stays from another
// page. It is safe for such a value alone: one that also held a token, a
// session's or a visitor's identity, or anything else the server decides,
// would leave a frame of another visitor or of older data on screen.
func (rc *Context) CutsAddress() bool { return rc.cutsHere() }

// cutsHere reports whether a span rc writes now can be left out of the
// frame: part of it, in a render whose markers carry a token, and in no block
// whose body is left out already.
func (rc *Context) cutsHere() bool {
	return MarkerTokens && rc.InFrame() && rc.table != nil && !rc.inCutBlock()
}

// uncounted reports whether a span with captures may show what neither its
// marker nor the table holds: a signal the server Set (NoteSet), or a form
// whose outcome the page shows, whose entry holds its errors but not the
// values it gives back (ui.Form Values), as the marker captures it or
// converted, as a derived value holds it (FormCapture); or a derived value
// computed from one.
func (rc *Context) uncounted(captures []any) bool {
	return slices.ContainsFunc(captures, func(c any) bool {
		if _, _, _, inner, ok := DerivedOf(c); ok {
			return rc.uncounted(inner)
		}
		name, key, ok := FormOf(c)
		if f, converted := c.(FormCapture); converted {
			name, key, ok = f.Name, f.Key, true
		}
		if ok {
			return rc.Request != nil && FormOutcomeOf(rc.Request.Context(), name, key) != nil
		}
		id, _, ok := SignalOf(c)
		return ok && rc.table.marks.set[id.Text()]
	})
}

// among reports whether one of captures is live state, a live resource
// where the render names its visitor (named; MarkLive marked no live state
// without), or, with url, URL state, or a derived value computed from one.
func (m *liveMarks) among(captures []any, named, url bool) bool {
	for _, c := range captures {
		if _, _, ref, inner, ok := DerivedOf(c); ok {
			if ref != "" && m.among(inner, named, url) {
				return true
			}
			continue
		}
		if id, _, ok := SignalOf(c); ok && (m.live[id.Text()] || url && m.url[id.Text()]) {
			return true
		}
		if _, words, ok := ResourceOf(c); named && ok && slices.Contains(words, liveResourceWord) {
			return true
		}
	}
	return false
}

// PinLive notes that a shard takes args: the live state and URL state among
// them, and what a derived value among them is computed from, counts in the
// frame with its value, as the shard's content is the server's.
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
// state declared in a cut block's body, its form (noteForm) for live state
// and URL state no shard took, else the entry e itself.
func (m *liveMarks) frameEntry(key string, e jsontext.Value) jsontext.Value {
	switch {
	case m.cutStates[key]:
		return nil
	case (m.live[key] || m.url[key]) && !m.pinned[key] && m.forms[key] != nil:
		return m.forms[key]
	}
	return e
}

// noteForm keeps the frame's form of entry, the signal entry of key, without
// its value: [id, TYPE] of live state's [id, TYPE, value], [id, TYPE,
// BINDING] of URL state's [id, TYPE, value, BINDING]. Neither is a State's
// entry: the value of URL state's scalar types is never a list.
func (m *liveMarks) noteForm(key string, entry any) {
	e, _ := entry.([]any)
	var form []any
	switch {
	case m.live[key] && len(e) == 3:
		form = e[:2]
	case m.url[key] && len(e) == 4:
		form = []any{e[0], e[1], e[3]}
	default:
		return
	}
	if raw, err := json.Marshal(form, json.Deterministic(true)); err == nil {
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
