package rx

import (
	"github.com/a-h/templ"
)

// Class marks an element's class attribute with toggled names, spread into
// the element: <div { Class("card", "active", open.Get(), "big", n.Get() > 2)... }>.
// static holds the classes that are always there, separated by single
// spaces; it is template text and must be a constant string. Then come
// pairs of a class name and a bool condition. HTML allows one class
// attribute per element, so Class renders the whole attribute, and the
// element must not have a class attribute of its own. In the browser each
// condition adds or removes only its own name; classes added by other code
// stay. Unrewritten by `templstack generate`, it fails the render.
func Class(static string, pairs ...any) templ.Attributer { return unrewritten("rx.Class") }

// Style marks an element's style attribute with properties that follow
// expressions: <div { Style("color: red", "width", Format(pct.Get())+"%")... }>.
// static holds declarations that are always there; it is template text and
// must be a constant string. Then come pairs of a property name and a string
// value. A property whose value is empty is left out. Values are restricted
// to a small safe alphabet (see styleValue), on the server and in the
// browser alike. Style renders the whole attribute, and the element must not
// have a style attribute of its own. In the browser each value sets only its
// own property, through the element's style object; an empty value brings
// back a static declaration of that property, as the server renders it.
// Under a content security policy that ignores style attributes (style-src
// without style-src-attr 'unsafe-inline') the element gets its declarations
// through the style object when the page binds, when it has at least one
// pair (docs/reactivity.md). Unrewritten by `templstack generate`,
// it fails the render.
func Style(static string, pairs ...any) templ.Attributer { return unrewritten("rx.Style") }
