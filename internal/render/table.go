package render

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"strings"
)

// The signal table of a page or shard answer (add-signal-table): each signal,
// derived value and form that the render's markers capture is written once,
// in one comment the render places at its end,
//
//	<!--ts= TOKEN {"s":[ENTRY,...],"f":[[NAME,ERRORS],...],"m":[MODULE,...],"r":[RESULT,...],"l":[[NAME,GEN],...],"v":[FILE,PAYLOAD,[RESULT,...]],"d":[DESCRIPTOR,...],"u":[[FORM,FIELD,TEXT],...],"o":[OUTCOME],"k":[[ID,TYPE,SITE,KEYS],...]}-->
//
// (m names the code modules whose expressions the markers use, which the
// browser loads before it binds them: UseCode), and its markers refer to
// them: a signal or derived value as [id], a form
// by its name, an instance of a form with a key as [NAME, KEY], whose entry
// is [NAME, KEY, ERRORS]. The member r holds the results of the render's
// consumer reads of resources (resourceresult.go); l, the generation of each
// live resource among them (liveGenEntries); v, in development mode
// only, the page view the page region recorded and the region's reads, for
// the browser's development check (RecordView); d, the descriptors of the
// forms a render in the browser writes (formdesc.go); u, the application's
// words for a file of a direct form that could not be uploaded
// (formuploadtexts.go); o, the failed
// submission a 422 page shows (formoutcome.go); k, on a render that has a
// render key, every State of the page region (keepMember). A signal entry is
// [id, TYPE, value] (with the binding of URL state, a snapshot or a storage
// signal as a fourth member), a derived entry [id, "=", REF,
// PAYLOAD] whose payload refers to the entries it captures. Each entry holds
// the value of the render's first capture, in order of first capture; after
// them come the signals State created in a shard scope that no marker
// captured, with the value they hold when the table is written, as a shard
// request sends them back (HoldState). Only renders that own the end of
// their output (ui.Page and a shard's render again) keep a table; every
// other render writes captures inline, as Payload documents.

// table is the signal table a render records.
type table struct {
	// paused counts the renders into nothing (a discarded fallback) under
	// way: their captures are written inline and not recorded.
	paused int
	// seen holds the identities (ID.Text) of the signals and derived values
	// recorded, forms the instances (name and key) of the forms. Two
	// signals of one identity (a forged shard request can name one twice)
	// share the first's entry, as they are one signal in the browser: a
	// table that declared an identity twice would be refused whole.
	seen  map[string]bool
	forms map[[2]string]int // the index of the instance's entry
	// formsOutside marks the form entries captured at least once in the
	// frame (InFrame): the layouts' forms, which FrameTable holds.
	formsOutside []bool
	// signals and formEntries are the entries, encoded, in order of first
	// capture; a derived value's slot is reserved before its payload is
	// written, so it precedes what it captures.
	signals     []jsontext.Value
	formEntries []jsontext.Value
	// keys are the identities (ID.Text) of signals, entry by entry;
	// framed holds those captured at least once outside every opaque span
	// (Context.Opaque), which FrameTable may hold.
	keys   []string
	framed map[string]bool
	// marks are the marks of live state and URL state (live.go).
	marks liveMarks
	// held are the signals of shard scopes HoldState noted, written at the
	// table's end unless a marker captured them; heldOnly counts the
	// entries written so, the last of signals.
	held     []any
	heldOnly int
	// err is the first entry the table's end could not write (TableError).
	err error
	// code holds the names of the code modules the render's markers use
	// (UseCode), sorted.
	code []string
	// view is the page view the page region recorded (RecordView), nil
	// for none.
	view *viewRecord
	// usedForms are the names of the forms UseForm noted, sorted
	// (formdesc.go); directForms those UseDirectForm noted
	// (formuploadtexts.go).
	usedForms, directForms []string
	// outcomeForms are the names of the forms UseOutcome noted, sorted.
	outcomeForms []string
	// states are the States created in the page region, in render order;
	// seeds the site and the keys of each classified one, by identity text
	// (SeedKeys); renderKey says that the render has a render key
	// (HoldRenderKey). They make member k (keepMember).
	states    []regionState
	seeds     map[string]seed
	renderKey bool
}

// UseCode records that a marker of the render uses a table of the code
// module name: the table names it (member m), and the browser loads it
// before it binds. A render without a table, or a paused one, records
// nothing.
func (rc *Context) UseCode(name string) {
	if t := rc.recording(); t != nil {
		noteSorted(&t.code, name)
	}
}

// noteSorted inserts name in *names, sorted, unless they hold it.
func noteSorted(names *[]string, name string) {
	if i, found := slices.BinarySearch(*names, name); !found {
		*names = slices.Insert(*names, i, name)
	}
}

// Code returns the names of the code modules the render's markers used,
// sorted, or nil.
func (rc *Context) Code() []string {
	if rc == nil || rc.table == nil {
		return nil
	}
	return rc.table.code
}

// KeepTable makes rc a render that writes its captures as references to
// its signal table, which SignalTable returns. Only the page render and a
// shard's render again call it: they own the end of their output.
func (rc *Context) KeepTable() {
	rc.table = &table{seen: map[string]bool{}, forms: map[[2]string]int{}, framed: map[string]bool{}}
}

// PauseTable makes the captures of rc written until resume is called inline
// and unrecorded, for output that is thrown away: a table entry no marker
// refers to would still reach the browser.
func (rc *Context) PauseTable() (resume func()) {
	if rc == nil || rc.table == nil {
		return func() {}
	}
	rc.table.paused++
	return func() { rc.table.paused-- }
}

// HoldState notes signal c, of identity id, which State just created, for
// the render's table: a signal of a shard scope that no marker captures is
// written at the table's end, so the browser holds it and a shard request
// sends it back; one of the page region is listed in member k
// (keepMember) with typ, the type State declares it of. A page signal, a
// render without a table and a paused one note nothing.
func (rc *Context) HoldState(id ID, c any, typ reflect.Type) {
	if id.InShard() {
		rc.Hold(c)
	}
	if t := rc.recording(); t != nil && id.Instance == RegionInstance {
		t.states = append(t.states, regionState{id, c, typ, rc.varying > 0})
	}
}

// regionState is a State of the page region, for member k: its identity,
// its signal, the type it is declared of, and whether it was made while an
// if, a for or a switch of a template ran (Vary).
type regionState struct {
	id      ID
	c       any
	typ     reflect.Type
	varying bool
}

// seed is what the generator says of a State's call: its site, "HASH:N",
// the place of the call in the program, and the keys of URL state its
// seed reads.
type seed struct {
	site string
	keys []string
}

// SeedKeys records that the State of identity id was declared at site and
// that its seed reads the keys of URL state keys, none for a constant seed
// (rx/ref SeedKeys).
func (rc *Context) SeedKeys(id ID, site string, keys []string) {
	if t := rc.recording(); t != nil {
		if t.seeds == nil {
			t.seeds = map[string]seed{}
		}
		t.seeds[id.Text()] = seed{site, append([]string{}, keys...)}
	}
}

// HoldRenderKey is Hold for URL state that is a render key (rx/ref
// RenderKey): the render then lists the page region's States in member k.
func (rc *Context) HoldRenderKey(c any) {
	if t := rc.recording(); t != nil {
		t.renderKey = true
	}
	rc.Hold(c)
}

// keepMember returns the entries of member k: on a render that has a
// render key, [ID, TYPE, SITE, KEYS] for each State of the page region, in
// render order, SITE its call's place (SeedKeys; "" for one the generator
// did not classify), KEYS the keys its seed reads ([] for a constant seed) or null for
// a seed the generator did not classify or a State made in a body of an
// if, a for or a switch case (Vary): only one declared at the same place,
// reached the same way, once, is the same State on another render. A navigation that changes a render
// key keeps their values by this list (browser/regionState.js). A State of
// a type no entry can carry is listed with the type "?", which the browser
// never keeps: the view lists it too. nil otherwise.
func (t *table) keepMember() []jsontext.Value {
	if !t.renderKey {
		return nil
	}
	var entries []jsontext.Value
	for _, st := range t.states {
		if BindingOf(st.c) != nil {
			continue // URL state, a snapshot, a storage signal: not a State's
		}
		d := "?"
		if st.typ != nil {
			if text, err := Descriptor(st.typ); err == nil {
				d = text
			}
		}
		sd, known := t.seeds[st.id.Text()]
		entry := []any{st.id.Wire(), d, sd.site, sd.keys}
		if !known || st.varying {
			entry[3] = nil
		}
		raw, err := json.Marshal(entry, json.Deterministic(true))
		if err == nil {
			entries = append(entries, raw)
		}
	}
	return entries
}

// Hold notes signal c for the render's table whatever its scope: written
// at the table's end, with its binding, unless a marker captured it. A
// render key of URL state no marker reads (rx/ref RenderKey) reaches the
// browser so. A render without a table and a paused one note nothing.
func (rc *Context) Hold(c any) {
	if t := rc.recording(); t != nil {
		t.held = append(t.held, c)
	}
}

// writeHeld records the held signals no marker captured, with their values
// now and their bindings. Their types travel: NextState refused any other
// in a shard, Query takes scalars; text that is not valid UTF-8 fails the
// table (TableError).
func (t *table) writeHeld() {
	before := len(t.signals)
	for _, c := range t.held {
		if id, value, ok := SignalOf(c); ok {
			_, err := t.recordSignal(id, func() (any, error) { return writer{}.bound(c, id, value) }, false)
			t.fail(err)
		}
	}
	t.heldOnly += len(t.signals) - before
	t.held = nil
}

// fail keeps err, unless nil, as the table's error when it is the first.
func (t *table) fail(err error) {
	if t.err == nil {
		t.err = err
	}
}

// TableError returns the first failure of writing what no marker holds in
// the table, a held signal's value, or nil: a render that sends its table
// fails with it, once the table was written (SignalTable, ShownTable).
func (rc *Context) TableError() error {
	if rc == nil || rc.table == nil {
		return nil
	}
	return rc.table.err
}

// recording returns the table the payloads of rc record into, or nil.
func (rc *Context) recording() *table {
	if rc == nil || rc.table == nil || rc.table.paused > 0 {
		return nil
	}
	return rc.table
}

// SignalTable returns the comment of the render's signal table, escaped
// with CommentEscaper, with the render's token while MarkerTokens is on;
// "" when the render keeps no table or recorded nothing.
func (rc *Context) SignalTable() string {
	if rc == nil || rc.table == nil {
		return ""
	}
	rc.table.writeHeld()
	return rc.tableComment(rc.table.signals)
}

// ShownTable returns SignalTable without the entries of shard state no
// marker captured: what decides whether an answer changed (the digest of a
// shard answer), since such state changes nothing the page shows.
func (rc *Context) ShownTable() string {
	if rc == nil || rc.table == nil {
		return ""
	}
	rc.table.writeHeld()
	return rc.tableComment(rc.table.signals[:len(rc.table.signals)-rc.table.heldOnly])
}

// FrameTable returns the entries of the render's table that belong to the
// layouts around the page region, one per line: the signals and derived
// values whose identity lies outside the region's scope (RegionInstance)
// that a marker outside every opaque span (Opaque) captured, the forms
// captured in the frame (InFrame), and the results of the consumer reads
// of resources made in the frame. It is part of the frame digest
// (ui.PageRegion): what the layouts' markers start from. The shard state no
// marker captured is left out, as ShownTable leaves it out; so is the state
// only a layout's live shard's content captures, which it declares or got
// as an argument, whose capture in the shard's start comment counts. Live
// state and URL state count without their value, and the state declared in
// a block body rendered from live state not at all (live.go).
func (rc *Context) FrameTable() string {
	if rc == nil || rc.table == nil {
		return ""
	}
	t := rc.table
	var b strings.Builder
	for i, e := range t.signals[:len(t.signals)-t.heldOnly] {
		if t.framed[t.keys[i]] && !bytes.HasPrefix(e, []byte(`["0:`)) && !bytes.HasPrefix(e, []byte(`["0.`)) {
			if e = t.marks.frameEntry(t.keys[i], e); e != nil {
				b.Write(e)
				b.WriteByte('\n')
			}
		}
	}
	for i, e := range t.formEntries {
		if t.formsOutside[i] {
			b.Write(e)
			b.WriteByte('\n')
		}
	}
	for _, e := range rc.resourceEntries(true) {
		b.Write(e)
		b.WriteByte('\n')
	}
	return b.String()
}

// tableComment writes the table comment of signals, the render's forms and
// the code modules it used, the results of its consumer reads of resources
// and the generations of the live ones (liveGenEntries), in development
// mode its page view (viewMember), the descriptors of its forms (formMember),
// the words of its direct forms (uploadMember) and the failed submission it
// shows (outcomeMember), and the page
// region's States on a render that has a render key (keepMember).
func (rc *Context) tableComment(signals []jsontext.Value) string {
	forms, resources, live, view, descriptors, uploads, outcome, keep := rc.table.formEntries, rc.resourceEntries(false), rc.liveGenEntries(), rc.viewMember(), rc.formMember(), rc.uploadMember(), rc.outcomeMember(), rc.table.keepMember()
	var code []jsontext.Value
	for _, name := range rc.table.code {
		code = append(code, jsontext.Value(`"`+name+`"`)) // code-HEX.js: nothing to escape
	}
	if len(signals)+len(forms)+len(code)+len(resources)+len(view)+len(descriptors)+len(uploads)+len(outcome)+len(keep) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("<!--ts= ")
	if MarkerTokens {
		b.WriteString(rc.Token() + " ")
	}
	b.WriteString("{")
	sep := ""
	writeMember(&b, &sep, "s", signals)
	writeMember(&b, &sep, "f", forms)
	writeMember(&b, &sep, "m", code)
	writeMember(&b, &sep, "r", resources)
	writeMember(&b, &sep, "l", live)
	writeMember(&b, &sep, "v", view)
	writeMember(&b, &sep, "d", descriptors)
	writeMember(&b, &sep, "u", uploads)
	writeMember(&b, &sep, "o", outcome)
	writeMember(&b, &sep, "k", keep)
	b.WriteString("}-->")
	return b.String()
}

// viewRecord is a page view RecordView recorded: its key and the payload of
// its captures.
type viewRecord struct{ key, payload string }

// RecordView records, for a page render that keeps a table, the page view
// key with captures, its parameters and handles: the generated page calls
// it in development mode (ref.PageView). Only the first record made in the
// page region's own scope counts; one outside the region, in a shard, in a
// render without a table or a paused one records nothing. A capture
// Payload cannot write fails it. Only the view of the render's route
// (RouteView) is recorded: a page the region calls as a component records
// its own key, which is not the route's.
func RecordView(ctx context.Context, key string, captures []any) error {
	rc := From(ctx)
	t := rc.recording()
	if t == nil || t.view != nil || key != rc.RouteView || rc.regionDepth == 0 || rc.scopeIn(ctx).instance != RegionInstance {
		return nil
	}
	payload, err := Payload(captures)
	if err != nil {
		return fmt.Errorf("page view %s: %w", key, err)
	}
	t.view = &viewRecord{key: key, payload: payload}
	return nil
}

// viewMember returns the entries of member v, in development mode for a
// recorded view of a registered key: FILE, the view's module (ViewFile);
// PAYLOAD, its captures
// as written inline; and the array of every read the page region made with
// a value, consumer or not, [NAME, ARGS, TYPE, VALUE] as member r writes
// one, in the order of the render's first reads. nil otherwise, and, with a
// warning, when one of them cannot travel (ErrNotUTF8): a page shows a
// result the browser does not follow whatever text it holds, in development
// too.
func (rc *Context) viewMember() []jsontext.Value {
	if !Dev || rc.table.view == nil {
		return nil
	}
	// A key of no registered view has no module: the browser would refuse
	// the whole table.
	name := ViewFile(rc.table.view.key)
	if name == "" {
		return nil
	}
	file, _ := jsontext.AppendQuote(nil, name) // view-HEX.js: valid UTF-8
	reads := jsontext.Value{'['}
	for _, read := range rc.resources.reads {
		if read.Stop != nil || !read.region {
			continue
		}
		if len(reads) > 1 {
			reads = append(reads, ',')
		}
		entry, err := resourceEntry(read)
		if err != nil {
			slog.Warn("ui: the browser's development check of the page's view is left out: the result of a resource the page reads cannot travel, so a navigation renders the page on the server", "resource", read.Name, "error", err)
			return nil
		}
		reads = append(reads, entry...)
	}
	return []jsontext.Value{file, jsontext.Value(rc.table.view.payload), append(reads, ']')}
}

// writeMember writes "name":[entries], escaped, after *sep, for entries
// that are not empty; *sep is "," from then on.
func writeMember(b *strings.Builder, sep *string, name string, entries []jsontext.Value) {
	if len(entries) == 0 {
		return
	}
	b.WriteString(*sep + `"` + name + `":[`)
	*sep = ","
	for i, e := range entries {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(CommentEscaper.Replace(string(e)))
	}
	b.WriteString("]")
}

// reference returns the [id] a marker holds for a signal or derived value
// of identity id.
func reference(id ID) []any { return []any{id.Wire()} }

// recordSignal records the entry of a signal at its first capture, encoded
// then, and returns the reference. entry is called only for the first.
// framed says that the capture is outside every opaque span.
func (t *table) recordSignal(id ID, entry func() (any, error), framed bool) (any, error) {
	key := id.Text()
	t.framed[key] = t.framed[key] || framed
	if t.seen[key] {
		return reference(id), nil
	}
	value, err := entry()
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		return nil, err
	}
	t.seen[key] = true
	t.signals = append(t.signals, raw)
	t.keys = append(t.keys, key)
	t.marks.noteForm(key, value)
	return reference(id), nil
}

// recordDerived records the entry of a derived value with a reference at
// its first capture: its slot is taken first, then its payload is written,
// which records what it captures after it. framed is recordSignal's.
func (t *table) recordDerived(id ID, payload func() (any, error), framed bool) (any, error) {
	key := id.Text()
	t.framed[key] = t.framed[key] || framed
	if t.seen[key] {
		return reference(id), nil
	}
	t.seen[key] = true
	slot := len(t.signals)
	t.signals = append(t.signals, nil)
	t.keys = append(t.keys, key)
	value, err := payload()
	var raw []byte
	if err == nil {
		raw, err = json.Marshal(value, json.Deterministic(true))
	}
	if err != nil {
		// A component may swallow the error and render on: the table keeps
		// no empty slot, and a later capture tries again.
		delete(t.seen, key)
		t.signals = append(t.signals[:slot], t.signals[slot+1:]...)
		t.keys = append(t.keys[:slot], t.keys[slot+1:]...)
		return nil, err
	}
	t.signals[slot] = raw
	return reference(id), nil
}

// recordForm records the entry of a form instance at its first capture,
// [NAME, ERRORS] or [NAME, KEY, ERRORS], and returns its reference: the
// name, or [NAME, KEY].
// outside says that the capture is outside the page region.
func (t *table) recordForm(f FormCapture, outside bool) (any, error) {
	instance := [2]string{f.Name, f.Key}
	i, known := t.forms[instance]
	if !known {
		raw, err := json.Marshal(f.entry(), json.Deterministic(true)) // the errors in order
		if err != nil {
			return nil, err
		}
		i = len(t.formEntries)
		t.forms[instance] = i
		t.formEntries = append(t.formEntries, raw)
		t.formsOutside = append(t.formsOutside, false)
	}
	t.formsOutside[i] = t.formsOutside[i] || outside
	if f.Key == "" {
		return f.Name, nil
	}
	return []any{f.Name, f.Key}, nil
}

// entry returns the entry of a form instance: [NAME, ERRORS], or
// [NAME, KEY, ERRORS] for one with a key.
func (f FormCapture) entry() []any {
	if f.Key == "" {
		return []any{f.Name, f.Errors}
	}
	return []any{f.Name, f.Key, f.Errors}
}
