# Migration recipes: forms, shards and mutations

Recipes 3.14 to 3.17 of section 3 of `docs/migration.md`; the other section numbers are in
`docs/migrationrecipes.md`.

### 3.14 Forms (`form`: 25 / 0)

Nothing to change in the markup. A page's view and a block write `f.Attrs()`, `f.Field(path)` and `f.ErrorFor(path)`
from the form's descriptor and the current URL, as the server does (`docs/formsbrowser.md`, "Forms in a view or a block");
`f.Error`, `f.Values`, `f.Pending` are expressions. Working template (`examples/forms`, `/join`):

```templ
<form { join.Attrs()... }>
	<p><input { join.Field("Name")... }/> <span { join.ErrorFor("Name")... }>{ join.Error("Name") }</span></p>
	<p><input type="checkbox" value="true" { join.Field("Terms")... }/> <span { join.ErrorFor("Terms")... }>{ join.Error("Terms") }</span></p>
	<button disabled?={ join.Pending() }>Join</button>
</form>
```

Also built: an instance, `{{ rf := f.At(key) }}` (`At` inside an expression stays refused); a form passed to a
component, also to a generic `templ Field[T any](f ui.Form[T], …)` that reads `f.Error`, `f.ErrorFor`, `f.Pending`,
`f.Failed`, `f.Attrs`; a component that reads a form its package declares; `BindField`, `BindAt`, `ConfirmLeave`,
`on.Leave`, `on.Flash`, `on.Failure`.

- `f.Field(path)` already writes `name`, the value after a failure, and `aria-invalid` and `aria-describedby` (set
  only while there is an error); `f.ErrorFor(path)` writes the id. Remove hand-written ones.
- A checkbox or radio takes the value as its field's type writes it: `value="true"` for a bool, `value="1"` for an
  int; a float64 field takes none in a view.
- A form with a FILE field cannot use `f.Values(…)` (the input has no JavaScript form: no file or stored file
  field): spread `{ f.Field(path)... }` and `{ f.ErrorFor(path)... }` on each control, file inputs included
  (`examples/uploads`), and show the current file from a resource's URL. Initial values of the other fields come
  from a resource result, `{{ v := editPost.Values(post.Get(ctx, id).Edit) }}`. A page for a failed submission
  carries the texts sent, never a sensitive, stored or file field's. That resource checks who may edit `id`.
- An OPTIONS STRUCT that holds a form or a signal is no value the browser can build. Split it: the plain values (id,
  name, label) in the struct, the form and the bound signal as parameters of their own
  (`examples/field_component`; `docs/bindings.md`, "Shared field components"):

```templ
type FieldOptions struct{ ID, Name, Label string }

templ OptionsField(f ui.Form[SignUp], o FieldOptions, value Signal[string]) {
	{{ eid := fieldID(o.ID, o.Name) }}
	<p><label for={ eid }>{ o.Label }</label>
	<input id={ eid } name={ o.Name } { Bind(value)... } aria-invalid={ If(f.Error(o.Name) != "", "true", "false") } aria-describedby={ eid + "-error" }/>
	<span id={ eid + "-error" } hidden?={ f.Error(o.Name) == "" }>{ f.Error(o.Name) }</span></p>
}
```

  Called as `@OptionsField(signUp, FieldOptions{Name: "Email", Label: "Email"}, email)`. Not built: a generic
  `FieldOptions[T]` that holds `ui.Form[T]`.
- `f.Field(path)` and `f.ErrorFor(path)` need a constant path, or `f.Name("Items", i, "Title")` with constant parts,
  in a view or block. In a generic helper `f.Field(name)` stops (class `form`: `a form whose type holds a type parameter … spread
  the field in a component of the form's own type`). What works: the caller spreads `f.Field("Name")` on its own
  input, and the generic helper writes the label, `f.ErrorFor(name)`, `f.Error(name)` (a parameter name works
  there), `f.Pending()` and `f.Failed()` (`internal/coherence/pages/view/genericforms.templ`). A helper of the
  form's own type (not generic) may call `f.Field` with a constant path. Each call of a generic helper passes a
  constant path, checked against the form's input at generation; any other path stops the view or the block.

What stops a form's spread (class `form`):

```
spreads the attributes of X, which is no variable: bind the form first, {{ rf := f.At(key) }}, or pass it as a parameter
spreads X with a path the generator cannot follow: write a constant path, or f.Name with constant parts
spreads X on a checkbox or radio whose value V its field reads as B: write value=B, as a failed submission writes it back
```

A YES/NO SELECT THAT MUST BE CHOSEN: a `bool` field reads a disabled placeholder left chosen (nothing sent) as
`false`, a silent "No". Make the field a `*bool` and refuse nil in the function; the select stays as it is:

```go
type Offer struct{ PurchaseOnly *bool }

// in the form's function
if in.PurchaseOnly == nil {
	return ui.Invalid("PurchaseOnly", "choose one")
}
```

The failure page shows the placeholder again (`docs/formfields.md`, "A choice that must be made"). A checkbox stays
`bool`: unchecked, it sends nothing. A universal page that reads `f.Values` of such a form fails generation (a pointer does
not travel to the browser): write the controls with `f.Field` alone, or mark the page `//templstack:server`.

### 3.15 A live shard that carries data

It becomes a live resource and a universal component. `ui.Invalidate` and `ui.InvalidateFor` keep their names and
take a resource as well as a shard (`docs/resources.md`, "Live"). A shard without arguments (now playing) becomes
`NewResource0` with `ui.Live()` returning a view type (artwork is a URL, never a data URI); the invalidation call is
the same. Search results: the shard rendered `@Row(r)` and registered the query with the search service as a side
effect of the render. After:

```go
var searchRows = ui.NewResource1("search.rows", func(cx *ui.Cx, q string) ([]RowView, error) {
	return search.Snapshot(sessionOf(cx), q), nil
}, ui.Live(ui.Audience(sessionOf)), ui.Debounce(300*time.Millisecond))
// startSearch is a procedure: the side effect moves into it
```

The template binds `q := State(ctx, "")` to the input, calls `@Effect(q.Get(), func(v string) { startSearch.Call(v)
})` and ranges over `searchRows.Get(ctx, q.Get())`, writing `@Row(r)`. A resource only reads, and runs on every
refetch, so a render that registered something becomes a procedure called from an `Effect` or from the form that
submits. The service calls `ui.InvalidateFor(searchRows, owner)` when the search is the visitor's. `ui.Audience`
takes `func(ctx context.Context) string` and comes from the visitor, never from the browser; `ui.Debounce` is 1 ms
to 10 s. Check each shard:

- An invalidation makes every page that shows any set of the resource ask again for all its shown sets: one POST
  per viewing page. An audience narrows by visitor, not by argument (rooms by URL: every viewer of every room
  refetches). Return a snapshot the function keeps in memory, not a database query per run. Never call
  `ui.Invalidate` inside a resource function.
- A frame's refresh is quiet: a live resource's `Pending()` does not show it (a live shard's does).

The browser follows a live resource where its `Get` stands in the markup of the component that shows it, or in a
`Derived`. A read into a local at page level, passed down, renders once:

```templ
{{ s := status.Get(ctx) }}
@Card(s) // not followed: Card shows the first value; no warning
@Card(status.Get(ctx)) // not followed either; warns "status.Get(ctx) is read once here: …"
```

Two forms follow it (`examples/live_resource` reads in the markup, `{ counter.Get(ctx) }`):

```templ
templ Card() { <p>{ status.Get(ctx).Label }</p> } // read in the component that shows it: @Card()

{{ s := Derived(ctx, status.Get(ctx)) }} // at page level; the card reads s.Get()
@Card(s) // templ Card(s Computed[Status]) { <p>{ s.Get().Label }</p> }
```

`Derived` takes an expression: `Derived(ctx, func() Status { return status.Get(ctx) })` is a function literal, and the
page navigates through the server (`reads status in a function literal, which rendering may call`).

### 3.16 What stays a shard; server events

Markup only the server can make: a Go-written or other module's component, user HTML, scripts, a heavy HTML list. A
live shard of that kind keeps `Live()`. Declare it in the page's package as `var comments =
ui.NewShard1("posts.comments", Comments)`, or exported in another package of the module (`var CommentsShard = …`,
placed as `@posts.CommentsShard.Component(post.ID)`; a shard of a package behind middleware that guards code is placed
only by pages behind that middleware, as the server refuses it elsewhere: class `guardedCode`, `places the shard X of
the package P, which is behind the middleware of M: …`; reading its handle is fine) (options: `ui.Debounce`,
`ui.Every`, `ui.Live` with constant durations; the generator reads the declaration in its package), place it with `@comments.Component(post.ID)`,
`@comments.Defer(args, fallback)` or `@comments.Lazy(args, fallback)`, and check its arguments inside the function. A shard whose own
component refreshes it (a handler calls `list.Refresh()`, or a procedure declares `ui.Refreshes(&list)`) makes Go
report an initialization cycle: declare `var list ui.Shard0` and assign it once in `func init() { list =
ui.NewShard0("refresh.list", List) }`. The generator reads the name and the options from that one assignment when
they are constants (`examples/refresh`); otherwise the stop is `places the shard X, whose declaration the generator
cannot read`.

A placement at page level is written in a view as the server writes it: in a browser render the runtime loads the
content with one shard request after the bind (`Component` shows nothing for one round trip). The fallback is `nil`
or a call of a component. An island takes no children. A placement inside a block (an `if`, `for` or `switch` over
state) stops it (class `shard`): place it at page level, inside an element that state hides (3.24). A page or component holds the shard's handle: `Pending()`,
`Failed()` and `Refresh()` reach every instance of the shard on the page, the islands the view placed included
(3.9).

A server event is declared `var toast = ui.NewEvent("app:arrived")` (a constant name, in the declaration or in one
assignment in `func init`) and listened to as `{ on.Window(on.Event(toast, func(e Event) { msg.Set(e.Detail()) }))...
}`: the view binds it as the server does and the page lists it on its live connection (`docs/serverevents.md`). A
name the generator cannot read stops the page (class `eventName`: `listens to the server event X, whose name the
generator cannot read: declare it … as var X = ui.NewEvent("name", options), with a constant name, or set it so in a
func init`).

### 3.17 A mutation that refreshes what the page shows

`cx.Refresh(res)` makes the browser ask again, one request per name. To carry the new data in the answer declare the
resource in the procedure's or form's options, `ui.NewProc1("posts.add", addFn, ui.Refreshes(listPosts))`
(`docs/singleflight.md`); the function still calls `cx.Refresh(listPosts)`. A procedure or form that signs in, signs
out or changes a role must not declare `ui.Refreshes` (the resources would run as before the call): use
`cx.RefreshPage()` or a redirect.
