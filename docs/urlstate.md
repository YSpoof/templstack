# URL state

A signal whose value lives in the page URL's query: `Query` for a value,
`QueryFlag` for the presence of a key. Signals in general are in
`docs/reactivity.md`, navigation between entries in `docs/navigation.md` ("URL
state"); the example is `examples/url_state`.

URL state is one of two kinds of signals whose truth is in the browser. The
other keeps its value in the browser's storage instead of the address:
`LocalStorage` and `SessionStorage` (`docs/storedstate.md`), for state that
belongs to the visitor's browser and should not be shared as a link.

```templ
{{ q := Query(ctx, "q", "") }}
{{ page := Query(ctx, "page", 1) }}
<input type="search" { Bind(q)... }/>
@results.Component(q, page)
```

`Query(ctx, key, initial)` returns a signal like `State`, of type `int`,
`float64`, `string` or `bool`, whose value lives in the page URL's query under
`key`. The server starts it from the page request's URL when exactly one pair
carries the key and its value is in the type's text form (an `int` or a
`float64` as the browser writes it: `5`, `1.5`, `-0`, `NaN`; a `bool` as `true`
or `false`; at most 1024 bytes); anything else (absent, repeated, malformed,
`05`, `1.50`) gives `initial`, never an error page. So a reload, a shared link
and a visitor without JavaScript get the state the URL names.

A change is written back to the address bar 300 ms after the last one, and at
least a second after the previous write (browsers limit how often a page may
replace its address),
replacing the current history entry, never adding one: the key's pair is set
where it was or appended, and removed when the value equals `initial`; other
pairs and the fragment stay. A field bound with `Bind(q, Debounce(...))` writes
the signal after its own delay, and the 300 ms start then. The address gets
the signal's value, never an optimistic guess (`SetOptimistic`): a guess taken
back writes nothing. A waiting write is
made at once when a navigation starts or the page is hidden, and dropped by
back or forward, with what a field's pending write made then sets
(`docs/handleroptions.md`); while a navigation is under way nothing is written, and a
change made meanwhile is written if the page stays. A link, a GET form, `ui.Go` or `ui.Replace` to the page on
screen that changes only its URL-state keys, none of them a render key (below),
adds an entry (or replaces it) and
sets the signals without a fetch, a pending mark or the leave guard's question;
back and forward between such entries set them again at the entry's scroll
position (`docs/navigation.md`). A redirect that answers a form, a procedure
or a shard is never such a change: it fetches its destination
(`docs/redirects.md`).

A key is an ASCII letter, then ASCII letters, digits, `-`, `_` and `.`, at most
32 bytes, a constant, declared once per page. URL state belongs to the page
render: `Query` inside a shard fails (`Query declares URL state ... inside
shard instance ...; declare it in the page and pass the signal as an
argument`); pass the signal to the shard instead, which then renders again when
it changes.

## Render keys

A key is a render key unless every use of its signal on the page is one the
browser follows. Followed: a text or an attribute (`{ page.Get() }`), a
toggle, a block (`if`, `for`, `switch`) that the browser renders again,
`Derived` and `Effect` when what reads them is followed too, a handler,
`Bind(page)` on an element, the signal given to a shard
(`@results.Component(q, page)`), which the server renders again when it
changes, and the signal given to a component of the same package whose own
uses of it are all followed. Anything else makes it a render key: a use in a
`{{ }}` statement outside every block (`{{ n := page.Get() }}`, a resource
read `{{ list := posts.Get(ctx, page.Get()) }}`, a helper
`offset(page)`, a method value `page.Get`, a signal's initial value, a
value a function literal captures, called there or given to a helper
(`twice(func() int { return page.Get() })`, also by its variable's name),
a title computed from such a read), a
component's argument outside every block (`@Pager(page.Get(), …)`), the
signal given to a component that reads it that way (`@Pager(page)` whose
`{{ cur := page.Get() }}` feeds `aria-current`), or to one the generator
cannot read (of another package, a method, a component value), a value
`Derived` from the key used that way, and a read inside a block that stops,
which only the server renders. The generator decides, and a page the server
rendered and one the browser rendered treat a key alike (the server's entry
and the view's declaration both carry `render`).

A link, a GET form, `ui.Go`, `ui.Replace`, back or forward that changes a
render key is a navigation in place to the same page, as between two
addresses of one page with other path parameters: the page is fetched, or
rendered by its view, for the new address, with its reads and its head,
under the pending mark and after the leave guard's question; a fresh load of
the address shows the same. Being a navigation, it resets what a fresh load
resets: the page's `State`, an open dialog, a half-typed field that is not
bound and the focus are those of a fresh load, and the window scrolls to the
top unless the link says `data-templstack-noscroll`. A change of a key whose
every use is followed keeps them all: a filter that must keep the page's
state is read in markup.

`Set` of a render key, from a handler or a bound field, writes the address
and renders nothing, as for any key, so a search field keeps its focus while
the visitor types, and what the page read where the browser does not follow
it keeps the old value. The generator warns at such a `Set` (`page.Set
changes URL state "page", which this page reads where the browser does not
follow it (page.Get()): the address changes but the page is not rendered
again; link to the address instead …`) and at a field bound to such a key
(`q is bound to a field, and URL state "q" is read where the browser does not
follow it (…): … read q where the browser follows it, or submit the field in
a GET form (name="q"), which renders the page again`).
`docs/migrationrecipes.md` 3.3 holds a search in a GET form beside a pager,
and a paginated list whose title follows the page.

A `State` seeded from a key counts as a read the browser does not follow,
even when an `Effect` sets that `State` from the same value later: the
generator does not match effects to seeds. Its `Set` and `Bind` warnings
then name the two ways out of a seed (`… (v.Get() in Results, the seed of a
State): … when an Effect keeps that State current, seed it with v.Peek(),
which the browser does not follow; or seed it with a constant and show a
Derived that chooses between the kept value and the live one`).

### Seeding from the address without a render key

`s.Peek()` reads what `s.Get()` reads but says that the read is not to be
followed: it is no use that makes a render key, and in the browser it
subscribes nothing. A dialog opened by its address seeds from the address at
load and follows it in the browser itself:

```templ
{{ add := QueryFlag(ctx, "add") }}
{{ rename := Query(ctx, "renameModel", "") }}
{{ shown := State(ctx, shownDialog(add.Peek(), rename.Peek())) }}
@Effect(shownDialog(add.Get(), rename.Get()), func(v string) { shown.Set(v) })
<a href="?renameModel=7">Rename</a>
<button { on.Click(func() { rename.Set(""); add.Set(false) })... }>Close</button>
<p>{ shown.Get() }</p>
```

A link to `/?renameModel=7`, its close and back and forward set the keys
without rendering the page again; nothing shows a later change of a peeked
value unless an `Effect` (or a handler) writes it. A search whose results
keep the last settled view does the same:

```templ
{{ q := Query(ctx, "q", "") }}
{{ v := Derived(ctx, find.Get(ctx, q.Get())) }}
<input { Bind(q, Debounce(300*time.Millisecond))... }/>
{{ shown := State(ctx, v.Peek()) }}
@Effect(v.Get(), func(x Found) {
	if !x.Loading {
		shown.Set(x)
	}
})
```

or, without `Peek`, seeds `shown` with a constant (`State(ctx, Found{})`)
and shows `Derived(ctx, settled(shown.Get(), v.Get()))`, a function of its
package that chooses between the kept value and the live one. Do not peek a key
that a whole list follows (a filter, a page number): let it be a render key,
whose navigation renders the page as a fresh load shows it, or read it in a
block. `Peek` stands in a `{{ }}` statement outside every block and in a
function literal (a handler, an `Effect`'s function); in markup and inside a
block the generator refuses it (`s.Peek() reads the value without following
it, which a {{ }} statement outside every block (…) and a function literal
(…) are for; in markup and inside a block, which the browser renders again
from what they read, read it with Get`).

### What the generator says

After each package with render keys, `templstack generate` prints one note
(the exit status and the warnings stay): `app: note: 23 keys of URL state in
7 templates are render keys: a link, a GET form or a history move that
changes one renders the whole page again; templstack generate -explain lists
each with the use that makes it one`; `templstack dev` prints it on its first
generation and then only when the package's render keys change. `-explain` lists, under each page, a
line per render key with the use that makes it one (`docs/reference.md`).

## Presence flags

```templ
{{ add := QueryFlag(ctx, "add") }}
{{ dialog := Ref(ctx) }}
<a href="/?add=">Suggest a fruit</a>
<dialog { dialog.Attr()... } { on.Mount(func() {
	if add.Get() {
		dialog.ShowModal()
	}
})... } { on.Close(func() { add.Set(false) })... }>
	<button { on.Click(func() { add.Set(false) })... }>Close</button>
</dialog>
@Effect(add.Get(), func(open bool) {
	if open {
		dialog.ShowModal()
	} else {
		dialog.Close()
	}
})
```

(`examples/url_state`.) `QueryFlag(ctx, key)` returns a `bool` signal of URL
state read by the presence of `key`, whatever its value: `/?add=`, `/?add`,
`/?add=1` and `/?add=false` are true, `/` is false. A key that `Query` would
not read either, repeated (`/?add&add=1`) or with a value over 1024 bytes,
reads false, the flag's initial value. `Set(true)` writes `add=`, unless the
address holds the key already (`/?add=1` stays as it is); `Set(false)` removes
it. Everything else is as for `Query`: the server reads it from the request,
writes replace the current entry with the same spacing, a link to `/?add=`
sets it without a fetch and adds an entry, back and forward set it again, and
the key and the page-only rules apply. A key is declared once, by `Query` or
by `QueryFlag`: both on one key fail the render (`QueryFlag: key "add"
declared twice in this page; ...`). An effect does not run when the page
starts, so the page opens the dialog for `/?add=` in `on.Mount`. Closing by
`Set(false)` replaces the entry, so back goes to the entry before the one that
opened it; a close that back should undo is a link to the address without the
key.
