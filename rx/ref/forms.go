// Package ref holds the forms that `templstack generate` rewrites the markers of
// package rx to: the referenced forms, which carry the reference of a
// translated expression and its captures. Generated code imports it under
// its own alias; a template never writes these names. Go code outside a
// template may call by hand the forms that take no reference: the bindings
// (BindRef, BindAtRef, BindFieldRef, BindGroupRef, their Content forms and
// OpenRef) and a form's (FormRef, FormError, FormField, FormValues); the
// other forms need an entry of the expression table that only the generator
// writes.
package ref

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
)

// ref, a parameter of the forms below, names the
// expression in the page's expression table, as key.index; captures are the
// values of the variables the expression captured, in the order its
// JavaScript takes them.

var textEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// TextRef is the generated form of Text for an expression that reads a
// signal: the text between two comments that name the expression (and
// carry the render's token when render.MarkerTokens is on). Inside
// PlainChildren it is the text alone, which the browser cannot update but
// shows as it should.
func TextRef[T render.Scalar](ref string, v T, captures ...any) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		text := textEscaper.Replace(render.Format(v))
		if render.PlainText(ctx) {
			suppressed(ctx, "reactive text written as plain text", ref)
			_, err := io.WriteString(w, text)
			return err
		}
		payload, err := bindingPayload(ctx, ref, captures)
		if err != nil {
			return err
		}
		start, end := render.CommentStart(ctx, "ts$", ref+" "+render.CommentEscaper.Replace(payload)), render.CommentEnd(ctx, "ts$")
		liveText(ctx, start, end, captures)
		_, err = io.WriteString(w, start+text+end)
		return err
	})
}

// PlainChildren is generated around the content of <textarea> and <title>
// when it calls a component: the browser shows that content as text, so a
// reactive text in it, which the generator cannot always see, is written
// without its marker comments, and an effect not at all.
func PlainChildren() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		children := templ.GetChildren(ctx)
		return children.Render(render.WithPlainText(templ.ClearChildren(ctx)), w)
	})
}

// suppressedRefs are the references of the markers suppressed so far: a
// page renders the same template on every request, so each is logged once
// per process.
var suppressedRefs sync.Map

// suppressed logs, once per marker reference, that a marker lost its
// updates inside plain text: what happened and the marker's reference,
// since the component's place in the template is not known at run time.
func suppressed(ctx context.Context, what, ref string) {
	if _, logged := suppressedRefs.LoadOrStore(ref, true); logged {
		return
	}
	slog.WarnContext(ctx, "rx: inside <textarea> or <title>, "+what+"; it does not update", "ref", ref)
}

// StaticText is the generated form of Text for an expression that reads no
// signal: the text alone, since the browser would never change it.
func StaticText[T render.Scalar](v T) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, textEscaper.Replace(render.Format(v)))
		return err
	})
}

// AttrRef is the generated form of Attr for an expression that reads a
// signal: the attribute, and a second attribute data-ts-REF that tells the
// browser which expression produces it. templ writes and sanitizes the
// attribute by its own name. ctx is the template's, for the render's
// signals and token. It panics on a name Attr refuses or a capture that
// cannot be encoded, because an Attributer cannot return an error.
func AttrRef[T render.Scalar](ctx context.Context, name, ref string, v T, captures ...any) templ.Attributer {
	attrs := append(attr(name, v), marker(ctx, "b", name, ref, captures))
	liveAttrs(ctx, attrs, 0, nil, captures)
	return attrs
}

// StaticAttr is the generated form of Attr for an expression that reads no
// signal: the attribute alone.
func StaticAttr[T render.Scalar](name string, v T) templ.Attributer { return attr(name, v) }

// OnRef is the generated form of the functions of package on: an attribute
// data-ts-REF that tells the browser which expression's function to run when
// event fires. handler is never called on the server; it is passed so that
// it stays compiled.
func OnRef[H on.Handler](ctx context.Context, event, ref string, handler H, captures ...any) templ.Attributer {
	return handlerMarker(ctx, "OnRef", "e", event, ref, captures)
}

// OnWindowRef is the generated form of on.Window: OnRef's attribute with
// the kind w, which tells the browser to listen on the window. The
// listener lives as long as the element's part of the page.
func OnWindowRef[H on.Handler](ctx context.Context, event, ref string, handler H, captures ...any) templ.Attributer {
	return handlerMarker(ctx, "OnWindowRef", "w", event, ref, captures)
}

// OnDocumentRef is the generated form of on.Document: OnRef's attribute
// with the kind d, which tells the browser to listen on the document.
func OnDocumentRef[H on.Handler](ctx context.Context, event, ref string, handler H, captures ...any) templ.Attributer {
	return handlerMarker(ctx, "OnDocumentRef", "d", event, ref, captures)
}

// HandlerRef is the generated form of a handler with options: the marker
// of OnRef, OnWindowRef or OnDocumentRef by kind (e, w or d), whose event
// field is EVENT/OPTIONS, the options in their canonical order. It panics
// on options that a marker may not carry.
func HandlerRef[H on.Handler](ctx context.Context, kind, event, ref string, options []on.Option, handler H, captures ...any) templ.Attributer {
	return optionsMarker(ctx, "HandlerRef", kind, event, ref, options, nil, captures)
}

// ActiveHandlerRef is the generated form of a handler that calls
// e.PreventDefault(): HandlerRef's marker with the option active as well,
// which keeps its listener from being passive. options may be empty.
func ActiveHandlerRef[H on.Handler](ctx context.Context, kind, event, ref string, options []on.Option, handler H, captures ...any) templ.Attributer {
	return optionsMarker(ctx, "ActiveHandlerRef", kind, event, ref, options, []string{"active"}, captures)
}

// ServerEventRef is the generated form of on.Window(on.Event(ev, ...)) for
// a server event declared with ui.NewEvent: HandlerRef's marker of kind w
// with the option server as well, which has the page list event on its
// live connection. options may be empty. It panics, failing the render, for
// an event not declared with ui.NewEvent or not served by the render's
// route tree, and on options that a marker may not carry.
func ServerEventRef[H on.Handler](ctx context.Context, event, ref string, options []on.Option, handler H, captures ...any) templ.Attributer {
	if err := render.EventServed(ctx, event); err != nil {
		panic(err)
	}
	return optionsMarker(ctx, "ServerEventRef", "w", event, ref, options, []string{"server"}, captures)
}

// optionsMarker is the marker of the form name for a handler with options
// and the internal options more. It panics on options that a marker may not
// carry.
func optionsMarker(ctx context.Context, name, kind, event, ref string, options []on.Option, more []string, captures []any) templ.Attributer {
	texts := more
	for _, o := range options {
		texts = append(texts, o.String())
	}
	text, err := render.HandlerOptionsText(kind, texts)
	if err != nil {
		panic(fmt.Sprintf("ref.%s: event %q: %v", name, event, err))
	}
	checkEvent(name, event)
	return deferredMarker(ctx, kind, event+"/"+text, ref, captures)
}

// TriggerRef is the generated form of on.Visible, on.SizeChange,
// on.Interval, on.Leave, on.Mount, on.Flash and on.Failure: the marker
// data-ts-REF="TOKEN t NAME[/OPTIONS] PAYLOAD" with NAME visible, size,
// interval, leave, mount, flash or failure, and every, the period of an
// interval (zero for the others), written as every:MS. It panics on options the
// trigger does not take. handler is never called on the server.
func TriggerRef(ctx context.Context, name, ref string, every time.Duration, options []on.Option, handler any, captures ...any) templ.Attributer {
	var texts []string
	for _, o := range options {
		texts = append(texts, o.String())
	}
	if every != 0 {
		ms, err := render.IntervalText(every)
		if err != nil {
			panic("ref.TriggerRef: " + err.Error())
		}
		texts = append(texts, "every:"+ms)
	}
	field, err := render.TriggerField(name, texts)
	if err != nil {
		panic("ref.TriggerRef: " + err.Error())
	}
	return deferredMarker(ctx, "t", field, ref, captures)
}

// Options is the generated form of the options of a handler, which keeps
// them as the template wrote them.
func Options(options ...on.Option) []on.Option { return options }

// handlerMarker is the marker of a handler of the form name, of kind e, w
// or d. It panics on an invalid event name.
func handlerMarker(ctx context.Context, name, kind, event, ref string, captures []any) templ.Attributer {
	checkEvent(name, event)
	return deferredMarker(ctx, kind, event, ref, captures)
}

// checkEvent panics on an invalid event name of the form name.
func checkEvent(name, event string) {
	if !render.ValidEventName(event) {
		panic(fmt.Sprintf("ref.%s: event %q is not a valid name: %s", name, event, render.EventNameRule))
	}
}

// Group is the generated form of Attrs: the attributes of each part, in
// order.
func Group(parts ...templ.Attributer) templ.Attributer {
	var items templ.OrderedAttributes
	for _, part := range parts {
		items = append(items, part.Items()...)
	}
	return items
}

// attr returns the attribute name with value v, as templ should write it. A
// bool becomes a plain bool, because templ drops values of named types. A
// URL attribute (render.URLAttr) whose value is not a relative URL or http,
// https, mailto or tel becomes #, the same rule the browser applies on
// updates; templ then sanitizes the value again by its own rules.
func attr[T render.Scalar](name string, v T) templ.OrderedAttributes {
	checkAttrName(name)
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Bool {
		return templ.OrderedAttributes{{Key: name, Value: rv.Bool()}}
	}
	text := render.Format(v)
	if render.URLAttr(name) && !render.SafeURL(text) {
		text = "#"
	}
	return templ.OrderedAttributes{{Key: name, Value: text}}
}

// refusedAttrs are reactive attribute names the browser would treat as an
// animation target, and style and class, which go through
// Style and Class and their checks. to, from, values and by matter only on SVG's set and animate,
// but the element is not known here, so they are refused everywhere.
var refusedAttrs = map[string]bool{"to": true, "from": true, "values": true, "by": true, "style": true, "class": true}

// checkAttrName panics on a name that a reactive attribute may not have:
// an invalid name, one of refusedAttrs, a document attribute
// (render.SrcdocAttr: srcdoc behind data- or a prefix too, which templ
// escapes twice), a srcset attribute
// (render.SrcsetAttr: a list of URLs, which templ sanitizes one by one and
// SafeURL does not), an event handler attribute (on..., hx-on... or
// data-hx-on..., which templ treats as script) or the framework's own
// data-ts-.
func checkAttrName(name string) {
	lower := strings.ToLower(name)
	switch {
	case !validName(name):
		panic(fmt.Sprintf("rx.Attr: %q is not a valid attribute name", name))
	case refusedAttrs[lower], render.SrcdocAttr(name), render.SrcsetAttr(name), strings.HasPrefix(lower, "on"), strings.HasPrefix(lower, "hx-on"),
		strings.HasPrefix(lower, "data-hx-on"), strings.HasPrefix(lower, "data-ts-"):
		panic(fmt.Sprintf("rx.Attr: attribute %q cannot be reactive", name))
	}
}

// validName reports whether name can be an attribute name, by the rule templ
// uses, and holds no space, which the binding attribute uses as separator.
func validName(name string) bool {
	return name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return r <= ' ' || (r >= 0x7f && r <= 0x9f) || strings.ContainsRune(`"'>/=<`+"`&", r)
	})
}

// validRef reports whether ref has the form key.index that generated code
// writes, which keeps data-ts-REF an ordinary attribute name for templ and the
// browser.
func validRef(ref string) bool {
	key, index, ok := strings.Cut(ref, ".")
	notHex := func(r rune) bool { return !('0' <= r && r <= '9' || 'a' <= r && r <= 'f') }
	notDigit := func(r rune) bool { return !('0' <= r && r <= '9') }
	return ok && key != "" && index != "" && !strings.ContainsFunc(key, notHex) && !strings.ContainsFunc(index, notDigit)
}

// bindingPayload encodes the captures of the binding ref, rendered with
// ctx. A signal of another render would carry an identity that means
// another signal in this page, so it fails the render.
func bindingPayload(ctx context.Context, ref string, captures []any) (string, error) {
	if err := checkBinding(ctx, ref, captures); err != nil {
		return "", err
	}
	return encodePayload(ctx, ref, captures)
}

// checkBinding returns the error bindingPayload fails with before it
// encodes anything: an invalid reference, a table the handler does not
// serve, a capture of another render, of none (foreign) or of the wrong type.
func checkBinding(ctx context.Context, ref string, captures []any) error {
	if !validRef(ref) {
		return fmt.Errorf("rx: %q is not an expression reference", ref)
	}
	if err := scriptServed(ctx, ref); err != nil {
		return err
	}
	for _, key := range render.ScriptUses(ref) {
		if err := render.ScriptServed(ctx, key); err != nil {
			return fmt.Errorf("rx: block %s renders components of another package: %w", ref, err)
		}
	}
	if err := foreign(ctx, captures); err != nil {
		return fmt.Errorf("rx: binding %s: %w", ref, err)
	}
	if err := checkCaptures(ref, captures); err != nil {
		return fmt.Errorf("rx: binding %s: %w", ref, err)
	}
	return nil
}

// encodePayload encodes the captures of the binding ref, checked by
// checkBinding; in a render that keeps a signal table it records their
// entries there.
func encodePayload(ctx context.Context, ref string, captures []any) (string, error) {
	payload, err := render.From(ctx).Payload(payloadCaptures(ctx, ref, captures))
	if err != nil {
		return "", fmt.Errorf("rx: binding %s: %w", ref, err)
	}
	return payload, nil
}

// payloadCaptures returns the captures of the expression ref, a binding's or
// a derived value's, as a payload holds them (formCaptures), and notes the
// forms whose failed submission the expression reads (noteOutcome).
func payloadCaptures(ctx context.Context, ref string, captures []any) []any {
	noteOutcome(ctx, ref, captures)
	return formCaptures(ctx, captures)
}

// noteOutcome notes, on a page that shows a failed submission, the forms
// among the captures of the expression ref when its browser form reads what
// the submission gives back (render.Context.UseOutcome).
func noteOutcome(ctx context.Context, ref string, captures []any) {
	if !render.HasFormOutcome(ctx) || !render.ReadsOutcome(ref) {
		return
	}
	for _, c := range captures {
		if name, _, ok := render.FormOf(c); ok {
			render.From(ctx).UseOutcome(name)
		}
	}
}

// foreign returns an error for the first capture that is a signal, a
// derived value or an element reference of another render than the one of
// ctx: its identity would mean another signal in this page, and its marker
// another token. An element reference that no render made has no identity.
func foreign(ctx context.Context, captures []any) error {
	rc := render.From(ctx)
	for i, c := range captures {
		owner := render.OwnerOf(c)
		_, isRef := c.(rx.ElementRef)
		if owner == rc || owner == nil && !isRef {
			continue
		}
		if owner == nil {
			return fmt.Errorf("capture %d is an element reference made by no render, "+
				"a zero rx.ElementRef or the result of rx.ElementByID; create it in the template with rx.Ref(ctx)", i)
		}
		kind := "a signal"
		if isRef {
			kind = "an element reference"
		}
		return fmt.Errorf("capture %d is %s created by another render; "+
			"%s belongs to the render that created it, so create it in the template, not in a package variable or a cached component", i, kind, kind)
	}
	return nil
}

func mustPayload(ctx context.Context, ref string, captures []any) string {
	payload, err := bindingPayload(ctx, ref, captures)
	if err != nil {
		panic(err)
	}
	return payload
}
