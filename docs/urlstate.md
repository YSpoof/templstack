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
position (`docs/navigation.md`). A link that also adds a fragment is fetched,
and adds an entry too under either driver: an entry is its address's text. A redirect that answers a form, a procedure
or a shard is never such a change: it fetches its destination
(`docs/redirects.md`).

A key is an ASCII letter, then ASCII letters, digits, `-`, `_` and `.`, at most
32 bytes, a constant, declared once per page: `Query` and `QueryFlag` share
the key, and the server panics on its second declaration in one render, the
page with its layouts and the components it renders; a template that
declares one key twice where it evaluates both exactly once, written inline or through a
component of its package it renders there (`@Filter()` twice), is refused at
generation, even when nothing renders that template, unless an unconditional
`@ui.Redirect`, `@ui.Moved` or `@ui.Fail` (not `ui.NotFound`) ends the render
between the two: declare it once and pass the signal, or share it through one
handle (below). A page and its layouts
are one render, and so is an error page, which renders inside them in place
of the page: a key that a page, an error page or an inner layout declares
exactly once where a layout around it declares it exactly once too fails
generation of the route tree, at the inner declaration (`... declares the key
"page" that the layout app.Layout around it declares too ...`); a layout
cannot hand a page its signal, so use another key, or share it through one
handle (below). Two pages under one layout may declare one key. Generation does not
see, and the render decides: a declaration that may not run (also after a
`return` that may run), one through a component of another package, pages and
layouts written as Go functions, a layout's key after `{ children... }`
under a page that ends the render, and a tree generated one directory at a
time without its root. URL state belongs to the page
render: `Query` inside a shard fails (`Query declares URL state ... inside
shard instance ...; declare it in the page and pass the signal as an
argument`); pass the signal to the shard instead, which then renders again when
it changes.

## One key for a layout and its pages

A search box in a layout's header owns `?q=`, and a page under it filters its
list by the same text. A layout cannot pass a page a signal (a navigation in
place renders the page alone, `docs/layouts.md`), so both declare the key
through one handle, a package-level variable of the module:

```go
// app/state.go
var Q = rx.NewQueryState("q", "") // QueryFlag: rx.NewQueryFlagState("open")
```

```templ
//templstack:layout
templ Layout() {
	{{ q := app.Q.Use(ctx) }}
	…
	<input type="search" { Bind(q)... }/>
	{ children... }
	…
}

//templstack:page
templ List() {
	{{ q := app.Q.Use(ctx) }}
	@matches(q)
}
```

(`examples/page_modes`, the list page.) `Use(ctx)` declares the handle's
`Query` (or `QueryFlag`) with its key and initial value, and every `Use` of one
handle in a render (the layout's, the page's, an error page's, an inner
layout's, a component's, twice in one template too) is the key's one
declaration: on the server each starts from the request as `Query` does, and
in the browser they are one signal, which any of them may `Get` and `Set`.
Typing in the layout's box writes the address once and filters the page's
list, as `matches` reads `q` in markup, where the browser follows it; the
page's `q.Set("")` empties the box. The signal outlives the page region while
the layout holds it: a navigation to another page under the layout, rendered
by the server or by the browser, binds the new page's `Use` to it, and the
address it reaches sets it, as a link that changes only `q` and back and
forward do. When only pages use the handle, it is a page's `Query` in each.

A `Use` the page reads where the browser does not follow it (a `{{ }}`
statement, a resource's argument outside every block: below) makes the key a
render key while that page is on screen: typing in the layout's box, or its
`Set`, writes the address and renders the page again ("Writing a render key"
below; `examples/page_modes`, the report page), by the page's view where it
navigates. The layout stays: it shows the key through its box alone, whose
value its frame does not count, so the box is the element the visitor types
into and the layout's `State`s keep their values, for a write as for a link
("A layout and a change of its key" below, with what replaces the layouts all
the same). `templstack generate -explain` lists the layout's `Bind` or `Set`
under the key of each page, error page or inner layout inside it that reads the
key so, since each change costs a request. It sees the `Use` in each template
of the chain and the signal passed from it to components of its package; it does
not see a component that calls `Use` itself (a layout's header component that
binds the handle), and a package generated without its tree's root lists none.
Read the key in markup or inside a block that builds, as `matches` does, and
typing asks the server nothing.

The handle's initial value is a constant, which a page's view writes; its key
follows the key rule, checked when the package starts. Only one handle shares
a key: a direct `Query`, `QueryFlag` or another handle of the key in the same
render fails as a key declared twice does. Beside a direct call the text names
the handle as the way to share (`Query: key "q" declared twice in this page;
declare it once and pass the signal, or share it through one handle: var H =
rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each
template`); generation refuses it where it sees both, with the same hint. Two
handles of one key ask for one (`Query: key "q" declared twice in this page, by
two handles: a key names one signal, which one handle declares; declare one
handle for the key at package level and use it in each template`); generation
refuses them at their declarations, in the packages of a program (`URL state
handle "q" has the key of the URL state handle at …: a URL state key names one
signal, which one handle declares; use that handle, or rename one`). A handle
is a package-level variable that the constructor declares with constants: a
`Use` of anything else (a handle made in place, a local variable, a struct
field, a function's result) is refused at generation (`h.Use: the generator
cannot read this handle's declaration: declare it once in this module, var NAME
= rx.NewQueryState(KEY, INITIAL) …`), since each could be another handle of the
key. The page rules stay: inside a shard `Use` is refused as `Query` is. A snapshot shares a key the same way,
`rx.NewSnapshotState` (`docs/reactivity.md`); storage signals have handles of
their own (`docs/storedstate.md`).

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
`Derived` from the key used that way, and a key declared or read inside a block that stops,
which only the server renders. A `Query` written where its signal is used
(`@Pager(Query(ctx, "page", 1))`, `offset(Query(ctx, "page", 1))`) is
judged by that use as a declared one is; where the page evaluates it once,
unconditionally, a page's view declares it before its expression as it
declares `{{ page := Query(ctx, "page", 1) }}`; the view stops, with the way
out (declare it at page level; docs/pageviews.md), in a block, which renders
again in the browser; in a branch of `if` or `switch`, an `else if` or a
`case`, which may not run; in a loop, which runs it once per iteration; in a
component's children, which run as often as the component writes them; in a
shard's fallback; and on the right of `&&` or `||`. Read in a text,
`{ Query(ctx, "q", "").Get() }`, or in an attribute's value, it is refused at
generation: read it in a `{{ }}` statement. The generator decides, and a page the server
rendered and one the browser rendered treat a key alike (the server's entry
and the view's declaration both carry `render`).

A link, a GET form, `ui.Go`, `ui.Replace`, back or forward that changes a
render key is a navigation in place to the same page, as between two
addresses of one page with other path parameters: the page is fetched, or
rendered by its view, for the new address, with its reads and its head,
under the pending mark and after the leave guard's question; a fresh load of
the address shows the same, but for the page's `State`: each one the
framework can tell is the same `State` keeps its value, and the rest starts
again from its seed (below, "The page's State across a render key"). Being a
navigation, it resets the rest of what a fresh load resets: a half-typed field
that is not bound, the refs, `on.Mount` and the effects (made anew), and the
window scrolls to the top unless the link says `data-templstack-noscroll`. An
open dialog or popover and the focus stay. Two addresses whose pairs decode
alike, in another order between keys or with other escapes, are the same
state: a move between them fetches nothing. A change of a key whose every use
is followed keeps everything: a filter that must keep the page's state is read
in markup.

`docs/migrationrecipes.md` 3.3 holds a search in a GET form beside a pager,
and a paginated list whose title follows the page.

A `State` seeded from a key counts as a read the browser does not follow,
even when an `Effect` sets that `State` from the same value later: the
generator does not match effects to seeds. Seed it with `Peek` then ("Seeding
from the address without a render key" below), and a change of the key
renders nothing.

### Writing a render key

`Set` of a render key, from a handler or a field bound to it, renders the page
on screen again for the address with the new value, in place and in the same
history entry, as a link to it would: the server renders the page, one request
per change; under `ui.ServerNavigation(false)` a page with a view asks for its
data alone and its view renders it, as a page with `ssr=false` always does. So
the page shows what a reload of its address would show. A key the browser
follows is written as before and renders nothing.

```templ
{{ q := Query(ctx, "q", "") }}
{{ found := posts.Get(ctx, q.Get()) }}
<input type="search" { Bind(q)... }/>
<p>{ strconv.Itoa(len(found)) } found</p>
```

**Who wrote the key decides what the write is.** *Typed text* is a write of a
field text is typed into, bound to the key or with a handler of the visitor's
`input` or `change` event (`on.Input(func(e Event) { q.Set(e.Value()) })`,
delayed by `Debounce` or not), with what the effects it causes write in the
same update: a `textarea`, editable content, and an `input` of the types
`text`, `search`, `url`, `tel`, `email` and `password`, or of none.
Any other write is a *move*: a click's `Set`, a timer's, an effect's, and the
choice of a select, a checkbox, a radio button, a range, a color, a date or a
number, bound or not.

A **move** is a navigation to the address with the key written, as a link to it
that adds no history entry and keeps the scroll. It starts at once, as a click
on a link does. Until the next page is shown the page on screen is still the
old one: the key, the address and everything the page shows keep their values,
so a Save clicked meanwhile, or an `on.Leave` handler that saves a draft, reads
the record on screen. Only the code that called `Set` reads its new value,
until it returns or awaits: a leave guard, another handler or a request it
causes meanwhile sees the page's value. The keys it sets make one move, and a later move
takes the place of one under way, in the same leave. Declined, or when no
answer comes, a move leaves the key, the address and the controls unchanged; a
plain `State` the same handler set stays set. A select or another control shows
the page's value again as soon as it was chosen from, and the new one with the
new page. So with a `Bind` and an `on.Change` on one select, read the choice
from `e.Value()` in the handler: the key still has the page's value there. A
write of the value the page was rendered for is no move.

A move starts from what the next page renders, as a link does, its snapshots
too: `Snapshot(ctx, "body", post.Body)` shows the next record's body, and the
history entry's record is that page's from then on. A followed fragment link,
or an entry the application adds, ends a move under way.

The *visitor's* move, a `Set` made while the handler of an event of theirs runs
(a click, a key, a choice), asks a `ConfirmLeave` that is true, runs
`templstack:leave` and `on.Leave`, and discards what a link would discard. What
the same handler sets after an awaited call, while its move waits or its page is
asked for, goes on with it: one move, one question, one leave, and the page is
asked for again with both keys where it was asked for already. An event a
script can make the browser fire, `submit`, `reset`, `toggle`, `beforetoggle`,
`copy`, `cut` and `paste`, is the visitor's only soon after they acted on the
page (`navigator.userActivation.isActive`) or while the handler of another event
of theirs runs. Any other move is a *script's*: a timer's, an effect's, a
`Debounce`d or `Throttle`d handler's that runs later (but one of a control's
`input` or `change`, below), code after an awaited call
whose handler made no move before it, a stream's or a listener's, an event a
script dispatched. It asks nothing and discards nothing: it is made only where
nothing the visitor entered would be lost (as for typed text, below, and an
edited snapshot too) and no move of the visitor's is under way, else dropped;
development mode says so, once per page and reason (`templstack: a write of "id"
that no event of the visitor's made was dropped: ...`).

So after a call that made a record, go to it with `ui.Replace` (or a link), not
with a `Set` of the key: the `Set` is a script's move, dropped while the title
just saved is still in its field, and the visitor saves it twice.

```templ
<button { on.Click(func() {
	newID := create.Call(title.Get())
	ui.Replace("/posts?id=" + strconv.Itoa(newID))
})... }>Create</button>
```

`ui.Replace` asks a `ConfirmLeave` that is still true, so set what it watches
(`dirty.Set(false)`) before it.

A choice moves once it is made, and nothing knows of it before: not the key,
the address, an effect or a Save. A range or a color moves when it is let go. A
number box shows the digits typed and moves at its `change`, on Enter, when it
is left, or at a step of its arrows, since the first digits of 15 name another
record; left empty, it moves nowhere. A date or a time typed with keys moves on
Enter or when it is left, since the browser says `change` at the first digit of
the year; picked from the popup, it moves at once. This holds for a `Bind`,
also with `Debounce`, and for a handler of the control's `input` or `change`,
delayed by `Debounce` or `Throttle` or not: what it sets is the control's move,
the visitor's, made at that change with the last value it set, or as the handler
runs when it runs later. A date or a number that is not whole when it is left (a
part deleted, `5e`) moves nowhere and the control keeps it, and a date half typed
goes on when only the window lost the focus. It holds only for render keys: a number box bound to a key the browser follows, or to a `State`,
writes at each digit as before.

**Typed text** shows in its field already, so the page may lag behind it, and
nothing is asked. The address is written as for any key (300 ms after the last
change, at most once a second), then the page is rendered. While rendering
would lose something the visitor entered, the address and the signal have the
new value and the page keeps showing the old one: a `ConfirmLeave` that is
true, a file chosen, an edited field or editable text that the render does not
keep (below), a date half filled. It is looked at again when the answer
arrives, and after each update of the page, each event of a field and each
click: once nothing would be lost, the page is rendered. In development mode
the console names the element, once per page (`templstack: a write of "q"
changed the address of /posts alone: to render the page again would lose
something of the visitor's: ...`). A choice still being made, digits in a number
box, holds it back too.

Meanwhile the key names what the visitor typed and the page shows what it was
rendered for. For a search text that is only a list that lags behind. For a text
key that names a *record*, a slug typed into a box beside a draft, it is a
hazard: a Save clicked then sends the new slug with the old record's draft. Move
between records with a link, a button or a picker, never with a text box bound
to the key.

Kept is what a link that changes the key keeps: URL state, also what the
visitor typed into it since; a snapshot, where the next page renders it with the
value this one was rendered with, which tells that the same thing is edited;
stored values; and the page's `State`s, by the rules below, with the fields
bound to them; the open dialogs and popovers (by `id`); and the page's scroll.
Where the next page renders a snapshot with another value, one that was not
edited takes that value, and an edited one holds the render back unless the next
page renders it with exactly the value entered: after a Save, or because the
edit happens to equal it. The value of any other field
is not carried, whatever its `id`: the field of the next record has the same
one. So on a page with a form beside a filter,
bind the fields to `State`s the rules below keep.

The field in use is found again by its `id`, else by the signal it is bound to,
else by its `name` in its form, else by its handlers, where it is the only one
of its kind, and keeps the focus and the selection. A number field shows what
was typed, `1.0` or nothing, though its signal says 1, and, but for a visitor's
move, a field without a binding that has the focus or wrote the key keeps its
text. A number or email field, whose caret the browser does not tell, gets it
at the end.

The render waits while the part it replaces has a procedure call or a form's
submission under way, which it would abort: an answer that arrives meanwhile is
shown when they end. So a long call (`ui.NoLimit`, a large upload) delays the
renders of its page for as long, and development mode names one that takes more
than two seconds; streams do not count, and start again. It also waits for an
input method composing text, a pointer held down, and the focused field with a
number that is not whole (`-`, `1.`), at most two seconds without a key.

When a layout holds the key too, the layouts stay where the layout shows it
through markers alone; otherwise the write replaces them with the page, as a
link that changes the key does ("A layout and a change of its key" below). A key
of the page alone keeps them.

Not kept, as with a navigation: the refs, `on.Mount` and the effects (made
anew), and the `State`s that start again. `templstack:navigate` says `refresh:
true`.

A newer write or a navigation stops a render under way, `ui.RefreshPage` one of
typed text: an answer for another address than the last is never shown. So
under steady typing, with pauses that write but a server slower than a second,
the page changes only once the visitor pauses for as long as the server takes.
A redirect to another address of the same page (`?q=a+` to `?q=a`) is rendered
in its place, what was typed meanwhile kept; one to another page is a
navigation to it that replaces the entry.

When no answer comes (the network fails), the page stays, said once in the
console; the render of typed text is tried again with the next write and when a
call or a submission ends. An answer that cannot be shown in place (another
build, another head), or none within the time a navigation has (30 s,
`docs/timelimits.md`), loads the address as a document, and a redirect to
another page is followed: but for a visitor's move only where nothing entered
would be lost.

The address alone changes where pages are not shown in place (an application
without a route tree or `ui.RegisterPages`; `docs/navigation.md`), which
development mode says once per page. A page that shows a flash is rendered
without it, as a link does.

What it costs: a request per change; the `on.Mount` handlers and effects run
anew; inside the page the scroll of scrolled containers and the browser's undo
history of its fields are gone, and where the layouts are replaced ("A layout
and a change of its key" below) every `State` too, by a page the server
renders. `Bind(q, Lazy)` writes on Enter or when the field loses the focus,
so typing asks nothing, and `Debounce` waits longer; a select, a checkbox and a
radio button write once per choice. A page that writes its own render key again
and again is stopped: after five writes in a row, each made within about a
second of the end of the render before it, or of a move declined or dropped, it
is rendered no more until the visitor presses, types or chooses something, said
in the console. An `on.Mount` or an effect that never settles, two keys that
correct each other, and a timer of a second count so; a slideshow of three
seconds does not, nor does a render that is only tried again. `templstack
generate -explain` names each write (below).

### A layout and a change of its key

A link, a GET form, a history move and a write that change a render key keep the
layouts on screen when the layouts' frame is the same at both addresses
(`docs/layouts.md`, "The rule"). The frame does not count URL state where a
marker the browser follows renders it: a text `{ q.Get() }`, an attribute's
value, a toggle of `Class`, a property of `Style`, the value or the checked of
a bound `<input>` or `<details>`, and the same of a value `Derived` from it.
The kept layout shows the new address's value there, by the signal. What the
frame counts, so that a change of it replaces the layouts with the page,
rendered by the server, every `State` starting again:

- a read in Go: a `{{ }}` statement, a component's argument
  (`@Title(q.Get())`), `class={ ... }`, the condition of an attribute, the
  attributes a Go function makes;
- the argument of a shard or of a resource read;
- a bound `<select>` or `<textarea>`, whose value is in its content;
- the body of a block (`if`, `for`, `switch`) that the key decides: from
  `q.Get() != ""`, a change from one word to another keeps the layouts, one
  that shows or hides the body does not;
- a key the server `Set` while it rendered;
- a marker that shows a form beside the key, while the page shows that form's
  outcome.

To keep the layouts, show the key through a marker (`{ strings.ToUpper(q.Get())
}` in the markup, not in a statement), move the block or the select into the
page, and give a form in the layout a `ui.Action`: without one its `action`
holds the address, so every navigation replaces the body (`docs/layouts.md`).

### The page's State across a render key

A navigation that changes a render key renders the page again, on the server
or by its view, and the page's `State` and `LiveState` keep their values where
they can: a value moves only from a `State` to itself. The framework keeps a
`State` when the template shows that it is the same `State` on both renders
and that keeping it shows what a fresh load would; every other `State` starts
again from its seed, as on a fresh load. It judges by the template, never by
comparing values, so the rules below are the whole story.

This holds for a link, a GET form, `ui.Go`, `ui.Replace`, back and forward
between two addresses of one page that differ in the value of a `Query` or
`QueryFlag` key of the page, and for a write of a render key. Not touched: a navigation to another page, also
to another address of the same route that differs in its path (`/item/1`,
`/item/2`: put the id in the path and nothing is kept), `ui.RefreshPage`
(`docs/refresh.md`), a change of keys the browser follows (nothing renders, so
every `State` stays), a layout's `State` (kept across pages already,
`docs/layouts.md`) and the `State` of a shard (`docs/shardstate.md`: the shards
inside the page start again; one given a kept `State` as an argument asks once
for its content when the value differs from the one the page rendered it
with).

Besides the `State`, the open dialogs and popovers and the focus and its
selection are put back, as a refresh does, by an `id` that no other element of
the page has. A dialog is put back open by its `id` alone, whether or not
the `State` that explains it was kept: one whose controlling `State` started
again (see below) shows open with that `State` at its first value, so keep
that `State`, or close the dialog in `on.Mount` when the `State` says so. Not
kept:
the scroll (a write keeps it), the refs, the text of a field that is not bound, and the
effects, which are made anew; no effect runs for a kept or a restarted value,
only for the next change.

#### Which State is kept

A `State` is kept when all of these hold:

- **Written directly in a template's body**, not made by a Go function
  (`func newOpen(ctx context.Context) rx.Signal[bool]` is one call for every
  caller) or in a function literal.
- **Reached the same way every time**: not in an `if`, `else`, `for`, `switch`
  or type switch of a template, nor under Go control flow in a `{{ }}`
  statement, nor after a `return` of its own function written in a `{{ }}`
  statement (what is rendered after it, a component's `State` and the
  children too, starts again; a `return` in a component's children ends only
  the children: what follows the component in the caller is not affected). A
  template, or a children block, whose `{{ }}` statements hold a `goto`, a
  label, a `defer` or a `go` statement keeps nothing: everything in it starts
  again. `{{ ctx, cancel := context.WithTimeout(ctx, d); defer cancel() }}` is
  such a `defer`: every `State` of that template starts again; move the
  timeout into a Go function. Plain markup in a structure costs nothing: a
  loop over rows that declares no `State` and renders no component changes no
  `State`.
- **Used only where the browser follows it**: read in markup, a block, a
  handler, a `Bind`, a shard's argument. Read in a `{{ }}` statement, as a
  resource's argument or by a component that reads it so (the uses that make a
  key a render key), the server's render shows the seed beside the kept value,
  so it starts again.
- **Of a type the page can send to the browser.**
- **Seeded from constants, or from keys** (below).

A seed is constant when it reads nothing but literals, constants and calls of
package-level functions, of any package, on such values, and package variables
with their fields and methods: `State(ctx, 0)`, `State(ctx, defaultText())`,
`State(ctx, strings.ToUpper(prefix))`. Kept.

A seed is keyed when it also reads a `Query` or `QueryFlag` of the page by a
constant key, with `Get` or `Peek`, directly, through a `Derived` of it, or as
the argument of a function. It starts again when one of its keys changed in the
navigation and is kept when another changed:

```templ
{{ q := Query(ctx, "q", "") }}
{{ page := Query(ctx, "page", 1) }}
{{ draft := State(ctx, seedFor(q.Get())) }}
{{ note := State(ctx, noteFor(page.Peek(), "x")) }}
```

A link that changes `q` gives `draft` its new seed and keeps `note`; one that
changes only `page` keeps `draft` and starts `note` again. The `Get` or `Peek`
of the key must be written in the seed itself, also as the argument of a
package-level function whose other arguments are constants. Anything else
starts again on every render-key navigation, never kept silently: a local copy
(`{{ v := id.Get() }}` then `State(ctx, draftFor(v))`), a key given as a
parameter, a resource's value, the `Peek` of another `State`, a field or a
method of data, a helper given `ctx`. A `State` that another `State`'s seed
reads (`base` in `State(ctx, base.Peek())`) starts again too: that read is one
the browser does not follow.

A component's `State` follows the same rules, and then the call matters.
A call of a component written as a template is kept when it is given nothing
that depends on the request: literals, constants, composite literals and
conversions of them, a signal or a handle given whole (a `State`, a `Query`, a
parameter of the template of either kind, a handle held in a package variable),
the call of a component that is itself kept:

```templ
@Panel("notes")
@Editor(id)
@Toggle(open)
```

Given data, every `State` it renders, at any depth, starts again: a field or an
element of data (`@Card(post)`, `@Row(items[i])`), a `Derived`, a package
variable, what a function returns (`@Label(strconv.Itoa(n))`). The same call
may show another record now. A component written in Go (`templ.ComponentFunc`,
a method, a component of another module, a call of a function value, a local
closure, in a statement or in text)
starts everything it renders again, and what a component value renders
(`@c`, `c` from a `{{ }}` statement) the same, whichever component it is. The
children of a call of a template (`@Frame() { ... }`) are judged where they are
written, also when the call is given data; the children given to a component
written in Go start again.

A signal seeded with what a Go function given `ctx` returned is data too, also
given whole: after `{{ me := State(ctx, loadUser(ctx)) }}`, `@Profile(me)`
starts the `State`s of `Profile` again. The same goes for a call, in a
statement, a text or an attribute, of a Go function or method that is given
`ctx`, a component, or a closure or value that holds `ctx`: what it renders
starts again.

```templ
{{ card := func(p Post) string { return render(ctx, p) } }}
<p>{ card(post) }</p>
```

| Where a `State` is written | What happens |
|---|---|
| page body, constant seed: `State(ctx, 0)` | kept |
| page body, seed from a key: `State(ctx, seedFor(q.Get()))` | starts again when `q` changed, kept when another key changed |
| page body, another seed: a parameter, a resource's value, a local copy of a key (`v := id.Get()`) | starts again |
| body of a component called with constants or a signal whole: `@Editor(id)` | kept |
| body of a component given data: `@Card(post)`, `@Row(items[i])`, or a signal seeded by a function of `ctx`: `@Profile(me)` | starts again |
| `{ children... }` of a call of a template | judged where written |
| a component written in Go, with its children, a component value `@c`, a call of a closure that holds `ctx` | starts again |
| under `if`, `else`, `for`, `switch` of a template, or Go control flow of a `{{ }}` statement | starts again |
| after a `return` of its own function in a `{{ }}` statement (one in a component's children ends only the children), or in a template or a children block whose statements hold a `goto`, a label, a `defer` or a `go` | starts again |
| made by a Go function or in a function literal | starts again |
| read in a `{{ }}` statement (`{{ n := count.Get() }}`), as a resource's argument, by a component that reads it so | starts again |
| after the first place where the list of `State`s differs | starts again |

The last row is the prefix rule. The page's `State`s are compared in render
order with those of the last render, and keeping stops at the first place where
they differ: a `State` that came or went before it (under a condition), another
component at its place, another type, a list that got longer or shorter.
Everything from there on starts again, because the same position may now stand
for another `State` (two instances of one component shift together). A `State`
that starts again by the rules above does not stop the rest: the walk goes on
after it.

```templ
{{ id := Query(ctx, "id", 1) }}
{{ pinned := isPinned(id.Get()) }}
if pinned {
	@PinnedNote()
}
@Details()
```

`PinnedNote` declares a `State`. From a pinned record to an unpinned one the
`State` of `Details` is at another place in the list, so it starts again;
between two pinned or two unpinned records it is kept. Declare the `State`s
that come and go after the others (`@Details()` before the `if`) and they
cost nothing.

#### Starting again on purpose, and keeping on purpose

One rule, with no switch: everything that can be kept is kept. Watch this:
any `State` seeded with a constant, on the page or in a component given no
data, keeps what was typed for record 1 when a link changes `?id=` to record 2.
A page-level `{{ draft := State(ctx, "") }}` does it as much as this one, in a
component:

```templ
templ Page() {
	{{ id := Query(ctx, "id", 1) }}
	{{ title := titleOf(id.Get()) }}
	<h1>{ title }</h1>
	<a href="?id=2">Next</a>
	@Editor()
}

templ Editor() {
	{{ draft := State(ctx, "") }}
	<textarea { Bind(draft)... }></textarea>
}
```

`id` is a render key and `Editor()` is given nothing, so the text typed for
record 1 is still there under record 2. To start such a `State` again with each
record:

- seed it from the key where the key is declared: `{{ draft := State(ctx,
  draftFor(id.Peek())) }}` or `State(ctx, seedFor(id.Get()))` in `Page`, a
  function of the package called with the key's value. It then starts again
  when `id` changed and is kept when another key (a pager's `page`) changed;
- or give the component its data, `@Editor(doc)`: it starts again on every
  render-key navigation, the pager's too;
- or put the id in the path: another page keeps nothing.

To keep a `State` across a pager click, write it at page level (or in a
component given constants or a signal whole), seed it with a constant or
with the keys that must restart it, read it in markup and set it in a handler
or an `Effect`, and keep it out of every structure. A `State` read in a
`{{ }}` statement starts again (`{{ n := count.Get() }}` makes `count` start
from its seed on every render-key navigation, as the server's render read the
seed there): read it in markup, in a block or in a `Derived` instead
(`{{ twice := Derived(ctx, count.Get()*2) }}`).

#### Seeing it

`templstack generate -explain` lists the render keys of each page
(above), not the `State`s: nothing says which one is kept or why one starts
again, only the rules. In development mode (`TEMPLSTACK_DEV=1`, as `templstack
dev` runs the application) the console says, once per page, when the list of
`State`s differs from the last render's (`console.error`):

```
templstack: the State 0:3 of the page /a is the first that differs from the State at its place in the last render (a State declared under a condition before it came or went, or another component there): it and every State after it start again from their seeds across a navigation that changes a render key; declare the States under a condition after the others
```

`0:3` is the number of that `State` among the page's, in render order. A
`State` that starts again by its seed, its place or its uses is not reported.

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
7 templates are render keys: a link, a GET form, a history move or a write that
changes one renders the whole page again; templstack generate -explain lists
each with the use that makes it one`; `templstack dev` prints it on its first
generation and then only when the package's render keys change. `-explain` lists, under each page, a
line per render key with the use that makes it one, and below it a note per
write of the key, a `Set` or a field bound to it: `note: Bind(q) (at
app/list.templ:14:23) writes the render key "q": the page is rendered again,
one request per change: for the page, or, under ui.ServerNavigation(false), for
its data, which its view renders, at most one a second; Bind(q, Lazy) renders
on Enter or blur`, with `; with its layouts, by the server, every State
starting again, when the change alters what a layout renders from the key other
than through a text, an attribute or an input that follows it` where a layout
reads the key so (`docs/reference.md`); a layout that only shows it through
markers adds nothing. Nothing warns.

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
