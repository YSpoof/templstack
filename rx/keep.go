package rx

import "github.com/a-h/templ"

// Keep marks an element the visitor's version of wins, spread directly into
// it: <video id="intro" { Keep()... }> keeps the whole element, its subtree
// and state, when a shard renders again or a navigation in place leads to a
// page that renders it too, with the same key (data-templstack-key, else
// id) and name. With attribute names, <nav id="menu" { Keep("class",
// "aria-expanded")... }>, the element follows the new render but keeps the
// visitor's values of those attributes; only class, hidden, open, aria-*
// but aria-current, and data-* but the framework's can be kept, which
// templstack generate checks. The attribute it writes carries the render's
// token, so content from user data cannot mark an element kept. A whole
// kept element is never bound. `templstack generate` rewrites it to
// ref.KeepRef; unrewritten it fails the render.
func Keep(names ...string) templ.Attributer { return unrewritten("rx.Keep") }
