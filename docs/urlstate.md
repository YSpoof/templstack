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
back or forward; while a navigation is under way nothing is written, and a
change made meanwhile is written if the page stays. A link, a GET form, `ui.Go` or `ui.Replace` to the page on
screen that changes only its URL-state keys adds an entry (or replaces it) and
sets the signals without a fetch, a pending mark or the leave guard's question;
back and forward between such entries set them again at the entry's scroll
position (`docs/navigation.md`).

A key is an ASCII letter, then ASCII letters, digits, `-`, `_` and `.`, at most
32 bytes, a constant, declared once per page. URL state belongs to the page
render: `Query` inside a shard fails (`Query declares URL state ... inside
shard instance ...; declare it in the page and pass the signal as an
argument`); pass the signal to the shard instead, which then renders again when
it changes. Structure outside shards that reads it stays as rendered, as for
any state: a page whose title depends on the value declares it with `State`
and links normally.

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
