# URL state: writing a render key

What a `Set` of a render key, or a field bound to it, does to the page on screen.
The rest of URL state, also what this text says is "below" and is not here, is `docs/urlstate.md`.

## Writing a render key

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

URL state is never written while a template renders, on the server or in the
browser: clamp into a local and render from it, or redirect to the corrected
address (`docs/expressions.md`, "Statements in templates").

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
the visitor's, made at that change with the value it sets: a handler still
waiting (`Debounce`, `Throttle`) runs as the choice is made, never later. A date or a number that is not whole when it is left (a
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

All this only in a page of the visitor the page on screen is of by now, or when
it is still no one's, as for a refresh (`docs/refresh.md`). Where the session changed meanwhile, in
another tab, and the answer is another visitor's page, it is as another page:
it shows what the server renders for the address, the scroll kept, and nothing
typed since, no dialog and no focus goes into it. Where typed text, or a
script's move, would lose something entered for it that the address does not
hold, the page on screen stays instead; a visitor's move discards it.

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
