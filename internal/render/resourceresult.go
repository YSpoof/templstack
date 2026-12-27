package render

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"unicode/utf8"
)

// Resources (add-resources): a template reads a resource, a server function
// of package ui, with its Get, which runs the function once per render for
// the same arguments (the memo here). A read is public only when it is a
// consumer read: one made with a context of WithConsumer, which the
// generator writes for a read of a reactive expression or block, whose
// value the browser follows. The render's table then holds, in member r,
// every consumer read, once, in the order of the reads:
//
//	<!--ts= TOKEN {"s":[...],"r":[[NAME, ARGS, TYPE, VALUE],...]}-->
//
// ARGS is the encoded argument array (EncodeArgs), TYPE and VALUE the
// result as TypedResult writes it. Any other read ({{ }} outside a block, a
// static block, a component argument, Go code) embeds nothing, whatever
// other reads of the same resource the page makes. A payload that captures
// a resource writes its name and options only.

// ResourceOf reports whether c is a resource, its name and the words of its
// options ("debounce=MS"), which package ui sets when it is initialized.
var ResourceOf = func(c any) (name string, words []string, ok bool) { return "", nil, false }

// ViewFile returns the name of the module of the page view key in the
// runtime directory, "" for none, which package ui sets when it is
// initialized: the file of member v of a development render's table
// (RecordView).
var ViewFile = func(key string) string { return "" }

// ResourceRead is one read of a resource in a render: its name, its
// arguments as EncodeArgs writes them, and its outcome: Value, what the
// function returned, or Stop, what the read panicked with to stop the
// render, nil for none. Typed is Value as TypedResult writes it, when the
// caller has it already (a read a view navigation ran, ui/viewnav.go):
// the table entry is written with it, not from Value again.
type ResourceRead struct {
	Name  string
	Args  jsontext.Value
	Value any
	Stop  any
	Typed jsontext.Value
	// consumed marks a read a consumer made while the table recorded
	// (ConsumeResource); outside, one made in the frame (InFrame) at least
	// once: a layout's, outside its live shards (FrameTable); region, one
	// the page region made at least once (KeepResource, LookupResource),
	// which member v carries.
	consumed, outside, region bool
}

// consumerKey is the key of a context that WithConsumer marked.
type consumerKey struct{}

// WithConsumer returns ctx marked as the context of a consumer read: a
// resource read with it is carried in the render's table.
func WithConsumer(ctx context.Context) context.Context {
	return context.WithValue(ctx, consumerKey{}, true)
}

// Consumer reports whether ctx is marked by WithConsumer.
func Consumer(ctx context.Context) bool {
	marked, _ := ctx.Value(consumerKey{}).(bool)
	return marked
}

// resourceMemo holds the reads of a render, in order of the first read of
// each name and arguments; at indexes them by key, entries holds the table
// entry of a read once written. A render runs in one goroutine: no lock.
type resourceMemo struct {
	reads   []ResourceRead
	at      map[string]int
	entries []jsontext.Value
	gens    map[string]uint64 // the generation of each live resource (KeepLiveGen)
}

// resourceKey is the memo key of a read of name with args: names hold no
// newline (namePattern of package ui).
func resourceKey(name string, args jsontext.Value) string { return name + "\n" + string(args) }

// EncodeArgs returns args encoded as a JSON array of encoded values, the
// memo key's arguments and the ARGS of a table entry: what the browser sends
// for the same values. It returns Descriptor's error for a value outside the
// vocabulary, and ErrNotUTF8 for text that is not UTF-8 (validText). Every
// key of the render's memo and of the endpoint is one of these, so two keys
// are equal only for arguments that are equal as the wire carries them.
func EncodeArgs(args []any) (jsontext.Value, error) {
	out := jsontext.Value{'['}
	for i, a := range args {
		if a == nil {
			return nil, errNull
		}
		v := reflect.ValueOf(a)
		if _, err := Descriptor(v.Type()); err != nil {
			return nil, err
		}
		if !validText(v) {
			return nil, fmt.Errorf("argument %d: %w", i+1, ErrNotUTF8)
		}
		if i > 0 {
			out = append(out, ',')
		}
		out = appendEncoded(out, v)
	}
	return append(out, ']'), nil
}

// ErrNotUTF8 is the error of EncodeArgs for an argument that holds text
// that is not UTF-8: it would encode as U+FFFD, so two arguments would share
// one key and the browser would read another argument than the function
// ran with; the endpoint refuses such text too.
var ErrNotUTF8 = errors.New("an argument holds text that is not UTF-8")

// validText reports whether every string in v, whose type Descriptor
// accepted, is UTF-8: v itself, a string of a named type too; what an
// optional value points to; a slice's elements; and a struct's fields that
// travel. A field that never travels (leftOut: a file, a stored file) is no
// part of the arguments, so its text, a file's name as the visitor sent it,
// is not read. No other kind holds text: Descriptor refuses an interface, a
// map, an array, a slice of bytes and a pointer to anything but a scalar.
func validText(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return utf8.ValidString(v.String())
	case reflect.Pointer:
		return v.IsNil() || validText(v.Elem())
	case reflect.Slice:
		for i := range v.Len() {
			if !validText(v.Index(i)) {
				return false
			}
		}
	case reflect.Struct:
		t := v.Type()
		for i := range v.NumField() {
			if !leftOut(t.Field(i).Type) && !validText(v.Field(i)) {
				return false
			}
		}
	}
	return true
}

// LookupResource returns the read of resource name with args in the render,
// and whether there is one; a read made again in the page region (InRegion)
// is noted as one of the region's.
func (rc *Context) LookupResource(name string, args jsontext.Value) (ResourceRead, bool) {
	i, ok := rc.resources.at[resourceKey(name, args)]
	if !ok {
		return ResourceRead{}, false
	}
	read := &rc.resources.reads[i]
	read.region = read.region || rc.regionDepth > 0
	return *read, true
}

// KeepResource records read, the first of its name and arguments in the
// render, noted as the page region's when made in it (InRegion); a later
// one of the same key is ignored.
func (rc *Context) KeepResource(read ResourceRead) {
	m := &rc.resources
	key := resourceKey(read.Name, read.Args)
	if _, ok := m.at[key]; ok {
		return
	}
	read.region = rc.regionDepth > 0
	if m.at == nil {
		m.at = map[string]int{}
	}
	m.at[key] = len(m.reads)
	m.reads = append(m.reads, read)
}

// ConsumeResource marks the read of resource name with args as a consumer
// read, to be carried in the render's table; outside a recording table (a
// render without one, a discarded fallback) it marks nothing.
func (rc *Context) ConsumeResource(name string, args jsontext.Value) {
	if i, ok := rc.resources.at[resourceKey(name, args)]; ok && rc.recording() != nil {
		read := &rc.resources.reads[i]
		read.consumed = true
		read.outside = read.outside || rc.InFrame()
	}
}

// KeepLiveGen records gen, the generation of the live resource name for the
// render's audience, which package ui reads before the render's first run
// of any set of name; a later one of the same name is ignored: the table
// never holds a generation newer than a result of the name.
func (rc *Context) KeepLiveGen(name string, gen uint64) {
	m := &rc.resources
	if _, ok := m.gens[name]; ok {
		return
	}
	if m.gens == nil {
		m.gens = map[string]uint64{}
	}
	m.gens[name] = gen
}

// LiveGen returns the generation of the live resource name the render
// holds, and whether it holds one.
func (rc *Context) LiveGen(name string) (uint64, bool) {
	gen, ok := rc.resources.gens[name]
	return gen, ok
}

// liveGenEntries returns the entries of member l, [NAME, GEN] of each live
// resource that has a generation and a consumer read that did not stop, in
// order of the first such read.
func (rc *Context) liveGenEntries() []jsontext.Value {
	m := &rc.resources
	var out []jsontext.Value
	written := map[string]bool{}
	for _, read := range m.reads {
		gen, live := m.gens[read.Name]
		if !live || read.Stop != nil || !read.consumed || written[read.Name] {
			continue
		}
		written[read.Name] = true
		entry, _ := jsontext.AppendQuote(jsontext.Value{'['}, read.Name) // names are ASCII
		out = append(out, append(strconv.AppendUint(append(entry, ','), gen, 10), ']'))
	}
	return out
}

// resourceWire is the payload entry of a captured resource: its name, or
// [NAME, WORD...] with the words of its options.
func resourceWire(name string, words []string) any {
	if len(words) == 0 {
		return name
	}
	entry := []any{name}
	for _, w := range words {
		entry = append(entry, w)
	}
	return entry
}

// resourceEntries returns the table entries of the consumer reads, in
// order, each written once; with layouts, only those made in the frame
// (FrameTable), a live resource's as [NAME, ARGS] on a render that names
// its visitor: the browser keeps its value current (live.go).
func (rc *Context) resourceEntries(layouts bool) []jsontext.Value {
	m := &rc.resources
	var out []jsontext.Value
	for i, read := range m.reads {
		if read.Stop != nil || !read.consumed || layouts && !read.outside {
			continue
		}
		if _, live := m.gens[read.Name]; layouts && live && rc.NamedVisitor {
			entry, _ := jsontext.AppendQuote(jsontext.Value{'['}, read.Name) // names are ASCII
			out = append(out, append(append(append(entry, ','), read.Args...), ']'))
			continue
		}
		for len(m.entries) <= i {
			m.entries = append(m.entries, nil)
		}
		if m.entries[i] == nil {
			m.entries[i] = resourceEntry(read)
		}
		out = append(out, m.entries[i])
	}
	return out
}

// resourceEntry writes [NAME, ARGS, TYPE, VALUE] of read, from read.Typed
// when set. Its value's type passed Descriptor when the resource was
// declared.
func resourceEntry(read ResourceRead) jsontext.Value {
	out, _ := jsontext.AppendQuote(jsontext.Value{'['}, read.Name) // names are ASCII
	out = append(append(append(out, ','), read.Args...), ',')
	if read.Typed != nil {
		return append(out, read.Typed[1:]...) // TYPE,VALUE]
	}
	return append(appendTyped(out, reflect.ValueOf(read.Value)), ']')
}

// TypedResult returns [TYPE, VALUE] of v, a resource's result, as the
// resource endpoint answers it: the same bytes as the end of its table
// entry. v's type passed Descriptor when the resource was declared.
func TypedResult(v reflect.Value) jsontext.Value {
	return append(appendTyped(jsontext.Value{'['}, v), ']')
}

// appendTyped appends TYPE,VALUE of v to dst.
func appendTyped(dst []byte, v reflect.Value) []byte {
	d, value, _ := encodeTyped(v)
	dst, _ = jsontext.AppendQuote(dst, d)
	return append(append(dst, ','), value...)
}

// TableResult returns the TYPE and VALUE that the signal table of html with
// token holds for resource name with args (as EncodeArgs writes them), and
// whether it holds one; a table the browser's reader refuses holds none.
func TableResult(html, token, name string, args jsontext.Value) (typ string, value jsontext.Value, ok bool) {
	tbl, found := lastTable(html, token)
	if !found {
		return "", nil, false
	}
	// The table holds the arguments as the server wrote them, escaped.
	escaped := CommentEscaper.Replace(string(args))
	for _, e := range tbl.resources {
		if e.name == name && string(e.args) == escaped {
			return e.typ, e.value, true
		}
	}
	return "", nil, false
}
