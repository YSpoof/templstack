package ref

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// ClassToggle is one name of ClassRef. Generated code makes it with Toggle.
type ClassToggle struct {
	name, ref string
	on        bool
	captures  []any
}

// Toggle is a class name with its condition's current value on, the
// reference of the condition's expression and that expression's captures.
// An empty ref marks a condition that reads no signal, which the browser
// never changes.
func Toggle(name, ref string, on bool, captures ...any) ClassToggle {
	return ClassToggle{name: name, ref: ref, on: on, captures: captures}
}

// ClassRef is the generated form of Class: the class attribute holding the
// static classes and the names that are on, then one marker data-ts-REF="c
// NAME PAYLOAD" per toggle with a reference. It panics on a static part or
// a name that breaks the rules, and on a toggle of a name that is already
// static or toggled: the browser would remove that class when the toggle
// turns off. ctx is the template's, for the render's signals and token.
func ClassRef(ctx context.Context, static string, toggles ...ClassToggle) templ.Attributer {
	names, ok := render.StaticClasses(static)
	if !ok {
		panic(fmt.Sprintf("rx.Class: static classes %q are not distinct class names separated by single spaces", static))
	}
	given := len(names) // names[:given] are the static ones
	// The class attribute at 0 when a name is on, then the markers.
	attrs := make(templ.OrderedAttributes, 1, 1+len(toggles))
	var live []string // the names on that the browser keeps current (Followed)
	rc := render.From(ctx)
	for i, t := range toggles {
		switch {
		case !render.ValidClassName(t.name):
			panic(fmt.Sprintf("rx.Class: %q is not a class name; use printable ASCII without space, quotes, backtick, backslash and <", t.name))
		case slices.Contains(names[:given], t.name) || slices.ContainsFunc(toggles[:i], func(o ClassToggle) bool { return o.name == t.name }):
			panic(fmt.Sprintf("rx.Class: class %q is both static and toggled, or toggled twice", t.name))
		}
		if t.on {
			names = append(names, t.name)
		}
		if t.ref != "" {
			attrs = append(attrs, marker(ctx, "c", t.name, t.ref, t.captures))
			if t.on && rc.Followed(t.captures) {
				live = append(live, t.name)
			}
		}
	}
	switch {
	case len(names) == 0:
		return attrs[1:]
	case len(names) == given:
		attrs[0] = templ.KeyValue[string, any]{Key: "class", Value: static} // the names joined
	default:
		attrs[0] = templ.KeyValue[string, any]{Key: "class", Value: strings.Join(names, " ")}
	}
	if len(live) > 0 {
		// The frame counts the class without the names in live.
		shown := slices.DeleteFunc(names, func(name string) bool { return slices.Contains(live, name) })
		cutAttr(ctx, attrs, 0, attrsIf(len(shown) > 0, "class", strings.Join(shown, " ")))
	}
	return attrs
}

// attrsIf returns the attribute name with value when ok, else none.
func attrsIf(ok bool, name, value string) templ.OrderedAttributes {
	if !ok {
		return nil
	}
	return templ.OrderedAttributes{{Key: name, Value: value}}
}

// StyleProp is one property of StyleRef. Generated code makes it with Prop.
type StyleProp struct {
	name, ref, value string
	captures         []any
}

// Prop is a style property with its value's current text, the reference
// of the value's expression and that expression's captures. An empty ref
// marks a value that reads no signal.
func Prop(name, ref string, value string, captures ...any) StyleProp {
	return StyleProp{name: name, ref: ref, value: value, captures: captures}
}

// StyleRef is the generated form of Style: the style attribute holding the
// static declarations and every property with a value, then one marker
// data-ts-REF="y NAME PAYLOAD" per property with a reference. It panics on
// static declarations or a property name that breaks the rules, which are
// mistakes in the template. A value that breaks the rule may come from
// data, a signal's initial content for example, so it is left out and
// logged with its property, never with the value itself, once per property
// and reference. ctx is the
// template's, as for ClassRef.
func StyleRef(ctx context.Context, static string, props ...StyleProp) templ.Attributer {
	css, bad := render.StaticDeclarations(static)
	if bad != "" {
		panic(fmt.Sprintf("rx.Style: static declaration %q is not name: value with a lower-case or custom (--) property name and a value of letters, digits, space and . %% # + _ - ( ) , with balanced parentheses, without url(", bad))
	}
	var markers templ.OrderedAttributes
	shown, live := css, false // shown: css without the values the browser keeps current
	rc := render.From(ctx)
	for _, p := range props {
		if !render.ValidProperty(p.name) {
			panic(fmt.Sprintf("rx.Style: %q is not a CSS property name; use lower-case letters, digits and hyphens, or -- then letters of either case, digits, hyphens and underscores for a custom property", p.name))
		}
		switch {
		case p.value == "":
		case render.ValidStyleValue(p.value):
			css += p.name + ":" + p.value + ";"
			if p.ref != "" && rc.Followed(p.captures) {
				live = true
			} else {
				shown += p.name + ":" + p.value + ";"
			}
		default:
			refusedStyle(p.name, p.ref)
		}
		if p.ref != "" {
			markers = append(markers, marker(ctx, "y", p.name, p.ref, p.captures))
		}
	}
	// Only characters templ's style sanitizing leaves alone remain, so
	// templ writes the text as it is.
	items := append(attrsIf(css != "", "style", css), markers...)
	if live {
		cutAttr(ctx, items, 0, attrsIf(shown != "", "style", shown))
	}
	return items
}

// refusedStyles are the properties, with their references, whose value
// StyleRef left out so far: the value may come from a client, who could
// otherwise write a log line on every render, so each is logged once per
// process.
var refusedStyles sync.Map

// refusedStyle logs, once per property and reference, that StyleRef left
// out a value of property name: the property and the reference, never the
// value itself.
func refusedStyle(name, ref string) {
	if _, logged := refusedStyles.LoadOrStore(name+" "+ref, true); logged {
		return
	}
	slog.Warn("rx.Style: value left out; a style value may hold only letters, digits, space and . % # + _ -, at most 200 bytes", "property", name, "ref", ref)
}

// marker is the attribute data-ts-REF="KIND NAME PAYLOAD" of one binding
// written at once: an attribute (b), a class toggle (c) or a style property
// (y). A handler (e, w, d) and a trigger (t) are written by deferredMarker,
// a leave guard (g) by ConfirmLeaveRef. The kinds are the shared table's,
// browser/testdata/markers.json.
func marker(ctx context.Context, kind, name, ref string, captures []any) templ.KeyValue[string, any] {
	return templ.KeyValue[string, any]{Key: "data-ts-" + ref, Value: render.Marker(ctx, kind+" "+name+" "+mustPayload(ctx, ref, captures))}
}

// deferredMarker is marker as the one attribute of a handler or a trigger,
// which a caller may pass to a component: it panics at once on what
// checkBinding refuses, a capture of another render among them, but
// encodes the captures only when templ renders the spread, so that a
// component that never spreads the value writes none of them to the page,
// nor to its signal table.
func deferredMarker(ctx context.Context, kind, name, ref string, captures []any) templ.Attributer {
	if err := checkBinding(ctx, ref, captures); err != nil {
		panic(err)
	}
	return &deferred{build: func() templ.OrderedAttributes {
		payload, err := encodePayload(ctx, ref, captures)
		if err != nil {
			panic(err)
		}
		return templ.OrderedAttributes{{Key: "data-ts-" + ref, Value: render.Marker(ctx, kind+" "+name+" "+payload)}}
	}}
}

// deferred is a list of attributes that build makes once, the first time
// templ asks for them, also when several requests spread a cached value at
// once; a value spread twice writes the same list twice. A panic of build
// reaches the first caller, and later calls get no attributes.
type deferred struct {
	once  sync.Once
	build func() templ.OrderedAttributes
	items templ.OrderedAttributes
}

func (d *deferred) Items() []templ.KeyValue[string, any] {
	d.once.Do(func() { d.items = d.build() })
	return d.items
}
