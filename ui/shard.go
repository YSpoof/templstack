package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"sync"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// Shard0 is a shard without arguments: a component the server can render
// again.
type Shard0 struct {
	name string
	fn   func() templ.Component
}

// Shard1 is a shard with one argument.
type Shard1[A any] struct {
	name string
	fn   func(a A) templ.Component
}

// Shard2 is a shard with two arguments.
type Shard2[A, B any] struct {
	name string
	fn   func(a A, b B) templ.Component
}

// Shard3 is a shard with three arguments.
type Shard3[A, B, C any] struct {
	name string
	fn   func(a A, b B, c C) templ.Component
}

// NewShard0 creates the shard name from fn. Names are unique in a program; a
// second shard with the same name panics. Declare shards as package-level
// variables, so they exist before the first request.
//
// An argument is a signal of package rx holding a value of the reactive
// vocabulary (bool, int, float64, string, named types of those, and structs
// and slices built from them), or such a value itself, except a slice: the
// browser reads an array among a shard's arguments as a signal, so pass a
// slice in a signal or in a struct. A derived value cannot be an argument.
// Anything else panics here. The shard is rendered again whenever a signal
// among its arguments changes in the browser. Arguments and signal values
// then arrive from the browser and are user input: fn has to validate them.
//
// options say when the browser asks and how long it waits: Debounce,
// Every, Live, TimeLimit. Each kind at most once; a second panics.
func NewShard0(name string, fn func() templ.Component, options ...ShardOption) Shard0 {
	registerShard(name, fn, options)
	return Shard0{name: name, fn: fn}
}

// NewShard1 creates the shard name from fn. See NewShard0.
func NewShard1[A any](name string, fn func(a A) templ.Component, options ...ShardOption) Shard1[A] {
	registerShard(name, fn, options)
	return Shard1[A]{name: name, fn: fn}
}

// NewShard2 creates the shard name from fn. See NewShard0.
func NewShard2[A, B any](name string, fn func(a A, b B) templ.Component, options ...ShardOption) Shard2[A, B] {
	registerShard(name, fn, options)
	return Shard2[A, B]{name: name, fn: fn}
}

// NewShard3 creates the shard name from fn. See NewShard0.
func NewShard3[A, B, C any](name string, fn func(a A, b B, c C) templ.Component, options ...ShardOption) Shard3[A, B, C] {
	registerShard(name, fn, options)
	return Shard3[A, B, C]{name: name, fn: fn}
}

// Component places the shard: it renders the shard's component here.
func (s Shard0) Component() templ.Component {
	return placeShard(s.name, nil, s.fn)
}

// Component places the shard. See Shard0.Component.
func (s Shard1[A]) Component(a A) templ.Component {
	return placeShard(s.name, []any{a}, func() templ.Component { return s.fn(a) })
}

// Component places the shard. See Shard0.Component.
func (s Shard2[A, B]) Component(a A, b B) templ.Component {
	return placeShard(s.name, []any{a, b}, func() templ.Component { return s.fn(a, b) })
}

// Component places the shard. See Shard0.Component.
func (s Shard3[A, B, C]) Component(a A, b B, c C) templ.Component {
	return placeShard(s.name, []any{a, b, c}, func() templ.Component { return s.fn(a, b, c) })
}

// shard is a registered shard.
type shard struct {
	fn reflect.Value
	// params describe the arguments, read once here so that each request
	// decodes its arguments without inspecting fn again.
	params []shardParam
	// words are the options' marker words, written in every start comment.
	words []string
	// limit is the browser's time limit of a request in milliseconds
	// (TimeLimit), -1 for none, 0 for the default; words carry it.
	limit int64
	// live marks a shard made with Live; polled one made with Every.
	live, polled bool
	// audience is the Audience function of a live shard, nil for none.
	audience func(ctx context.Context) string
}

// shardParam describes one argument of a shard's function.
type shardParam struct {
	typ        reflect.Type // the parameter's type
	signal     bool         // typ is a signal holding a value of type value
	value      reflect.Type // the type of what travels: typ, or the signal's value
	descriptor string       // value's type descriptor
}

// shards is the program-wide table of shards, filled from package
// initialization and read by the shard endpoint.
var shards struct {
	sync.RWMutex
	byName map[string]*shard
}

// registerShard records fn under name for the shard endpoint, with the
// marker words of its options.
func registerShard(name string, fn any, options []ShardOption) {
	v := namedFunc("shard", name, fn)
	words, live, audience, limit := optionWords(name, options)
	params := make([]shardParam, v.Type().NumIn())
	for i := range params {
		params[i] = shardParamOf(name, i+1, v.Type().In(i))
	}
	shards.Lock()
	defer shards.Unlock()
	if _, ok := shards.byName[name]; ok {
		// Two shards with one name would make one page render the other's
		// content.
		panic(fmt.Sprintf("ui: shard %q is created twice; shard names are unique in a program", name))
	}
	if shards.byName == nil {
		shards.byName = map[string]*shard{}
	}
	polled := slices.ContainsFunc(options, func(o ShardOption) bool { w, _ := o.(shardWord); return w.word == "every" })
	shards.byName[name] = &shard{fn: v, params: params, words: words, limit: limit, live: live, polled: polled, audience: audience}
	attribute(shardEndpoint.key, name)
}

// shardParamOf describes argument n of shard name, of type t, and panics
// when t cannot be a shard argument, so the mistake shows when the program
// starts rather than at the first request.
func shardParamOf(name string, n int, t reflect.Type) shardParam {
	if render.DerivedType(t) {
		panic(fmt.Sprintf("ui: shard %q: argument %d has type %s, a derived value, which cannot be a shard argument; pass the signals it is derived from", name, n, t))
	}
	if value, ok := render.SignalType(t); ok {
		d, err := render.Descriptor(value)
		if err != nil {
			panic(fmt.Sprintf("ui: shard %q: argument %d has type %s, a signal holding a value that cannot travel between browser and server: %v", name, n, t, err))
		}
		return shardParam{typ: t, signal: true, value: value, descriptor: d}
	}
	if t.Kind() == reflect.Slice {
		panic(fmt.Sprintf("ui: shard %q: argument %d has type %s, a slice; the browser reads an array among a shard's arguments as a signal, so pass the slice in a signal or in a struct", name, n, t))
	}
	d, err := render.Descriptor(t)
	if err != nil {
		panic(fmt.Sprintf("ui: shard %q: argument %d has type %s, which cannot travel between browser and server: %v", name, n, t, err))
	}
	return shardParam{typ: t, value: t, descriptor: d}
}

// lookupShard returns the shard name, or nil when there is none.
func lookupShard(name string) *shard {
	shards.RLock()
	defer shards.RUnlock()
	return shards.byName[name]
}

// placeShard returns the component that places shard name: the comments
// that open and close the shard, with its instance and args as the payload,
// and between them content, the shard's component for args, rendered in the
// shard's own scope, where signals get identities of the instance.
func placeShard(name string, args []any, content func() templ.Component) templ.Component {
	return placeShardAs(name, args, content, nil)
}

// placeShardAs is placeShard, deferred when later is not nil: in a page
// render the start comment carries later's word and the fallback stands in
// place of the content, whose function is not called (see sharddefer.go).
func placeShardAs(name string, args []any, content func() templ.Component, later *deferral) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if name == "" {
			return errors.New("ui: a zero ui.Shard was placed: an options field or a variable left unset; assign it with ui.Shard0 to ui.Shard3 first")
		}
		if render.PlainText(ctx) {
			// The browser would show the shard's comments as text, and
			// could never replace the content.
			return fmt.Errorf("ui: shard %q is placed inside <textarea> or <title>, whose content the browser shows as text; place it outside", name)
		}
		if err := checkPlacement(ctx, name); err != nil {
			return err
		}
		inner, instance, err := render.EnterShard(ctx, name)
		if err != nil {
			return fmt.Errorf("ui: shard %q: %w", name, err)
		}
		payload, err := shardPayload(ctx, args)
		if err == nil {
			err = storageArguments(args, later != nil)
		}
		if err != nil {
			return fmt.Errorf("ui: shard %q: %w", name, err)
		}
		words, err := placedWords(ctx, name)
		if err != nil {
			return fmt.Errorf("ui: shard %q: %w", name, err)
		}
		if later != nil && !render.From(ctx).ShardRender {
			return later.place(ctx, w, name, instance, words, payload)
		}
		if later != nil {
			// A render again places the shard as Component does, after its
			// fallback, rendered into nothing.
			if err := later.skip(ctx); err != nil {
				return err
			}
		}
		defer render.From(ctx).HoldArguments(name, args)()
		c := content()
		if c == nil {
			return fmt.Errorf("ui: shard %q: the function returned no component", name)
		}
		return writeShard(ctx, w, name, instance, words, payload, func() error { return c.Render(inner, w) })
	})
}

// writeShard writes the comments of a shard placed in the render of ctx
// around what body writes. A live shard of the layouts (outside the page
// region) of a page that names its visitor (render.Context.Cutting) is
// opaque to the frame digest (render.Context.Opaque): its start comment
// counts without its live=GEN word, the last of words (placedWords), and
// its end comment; what body writes and captures does not count. Its content
// is by contract what its own request renders, which the live connection,
// and the generation a page swap compares (browser/region.js), keep
// current.
func writeShard(ctx context.Context, w io.Writer, name, instance string, words []string, payload string, body func() error) error {
	start, end := render.ShardComments(ctx, name, instance, words, payload)
	rc := render.From(ctx)
	if sh := lookupShard(name); sh != nil && sh.live && rc.Cutting() {
		keep, _ := render.ShardComments(ctx, name, instance, words[:len(words)-1], payload) // placedWords: the live word last
		rc.NoteCut(render.MarkedSpan(start, keep, "<!--ts# "+render.Marker(ctx, ""), end))
		inner := body
		body = func() error { return rc.Opaque(inner) }
	}
	if _, err := io.WriteString(w, start); err != nil {
		return err
	}
	if err := body(); err != nil {
		return err
	}
	_, err := io.WriteString(w, end)
	return err
}

// shardPayload writes the arguments of a shard placed in the render of ctx:
// a signal as [id, TYPE, value], or as [id] in a page or shard answer with
// a signal table (render.Context.Payload), any other value encoded. A signal of
// another render would carry an identity that means another signal here.
func shardPayload(ctx context.Context, args []any) (string, error) {
	rc := render.From(ctx)
	for i, a := range args {
		if owner := render.OwnerOf(a); owner != nil && owner != rc {
			return "", fmt.Errorf("argument %d is a signal created by another render; create it in the template", i+1)
		}
	}
	rc.PinLive(args) // the server renders the content from their values
	return rc.Payload(args)
}

// storageArguments refuses a storage signal (rx.LocalStorage,
// rx.SessionStorage, rx.Memory) among a shard's args unless the shard is
// deferred: the server renders its initial value, and only the browser's
// request carries the stored one. One declared inside a shard is refused too: in
// that shard's render again Defer renders like Component. A signal rebuilt
// from a request has no binding and carries the browser's value.
func storageArguments(args []any, deferred bool) error {
	for i, a := range args {
		binding := render.BindingOf(a)
		if len(binding) == 0 || (binding[0] != "l" && binding[0] != "t" && binding[0] != "m") {
			continue
		}
		if !deferred {
			return fmt.Errorf("argument %d is a LocalStorage, SessionStorage or Memory signal, whose value only the browser knows; place the shard with Defer or Lazy", i+1)
		}
		if id, _, _ := render.SignalOf(a); id.InShard() {
			return fmt.Errorf("argument %d is a storage signal declared inside a shard; declare it outside every shard and pass it in", i+1)
		}
	}
	return nil
}

// Pending reports whether the shard is being rendered again: true in the
// browser while a request of any of its instances on the page is queued or
// under way, until the answer for the latest values is shown. On the server
// it is always false. Read it in a reactive expression, as a procedure's.
func (s Shard0) Pending() bool { return false }

// Failed returns why the last request of the shard on the page failed:
// "status N", "network", "malformed response", "timeout" (TimeLimit), or
// "too large" for a request the browser did not send; the empty string
// after a success. On the server it is always empty.
func (s Shard0) Failed() string { return "" }

// Pending reports whether the shard is being rendered again. See
// Shard0.Pending.
func (s Shard1[A]) Pending() bool { return false }

// Failed returns why the last request failed. See Shard0.Failed.
func (s Shard1[A]) Failed() string { return "" }

// Pending reports whether the shard is being rendered again. See
// Shard0.Pending.
func (s Shard2[A, B]) Pending() bool { return false }

// Failed returns why the last request failed. See Shard0.Failed.
func (s Shard2[A, B]) Failed() string { return "" }

// Pending reports whether the shard is being rendered again. See
// Shard0.Pending.
func (s Shard3[A, B, C]) Pending() bool { return false }

// Failed returns why the last request failed. See Shard0.Failed.
func (s Shard3[A, B, C]) Failed() string { return "" }

func init() {
	render.ShardOf = func(c any) (string, bool) {
		s, ok := c.(Shard)
		if !ok {
			return "", false
		}
		return s.shardName(), true
	}
}

// Every shard value is a Shard, so that the payload writer recognizes a
// shard among the captures whatever its type parameters: an expression that
// reads its state captures it by name.
func (s Shard0) shardName() string          { return s.name }
func (s Shard1[A]) shardName() string       { return s.name }
func (s Shard2[A, B]) shardName() string    { return s.name }
func (s Shard3[A, B, C]) shardName() string { return s.name }

// Every shard value is Refreshable, so cx.Refresh takes it.
func (s Shard0) refreshName() (string, string)          { return shardEndpoint.key, s.name }
func (s Shard1[A]) refreshName() (string, string)       { return shardEndpoint.key, s.name }
func (s Shard2[A, B]) refreshName() (string, string)    { return shardEndpoint.key, s.name }
func (s Shard3[A, B, C]) refreshName() (string, string) { return shardEndpoint.key, s.name }
