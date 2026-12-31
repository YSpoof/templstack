# What a body may hold

For someone who has read `docs/structure.md`: what the body of a block may
hold, and what stops it.

| Allowed | Coherence case |
| --- | --- |
| text, white space, HTML and Go comments | `Texts`, `Spaces` |
| elements, void or not, constant attributes (`class` normalised as templ does) | `Elements`, `ConstantAttributes` |
| `name={ expr }` of a string, int, float64 or bool (and types based on them) in templ's default or URL context | `Escaping`, `URLs`, `Numbers`, `Named` |
| `name?={ expr }` | `BoolAttributes` |
| conditional attributes | `BoolAttributes`, `CondAttrs` |
| `{ expr }` of a string, int, float64 or bool (and types based on them) | `Escaping`, `Numbers`, `Named` |
| `if`/`else if`/`else`, `switch` with `default`, `for` over a slice | `Branches`, `Switch`, `Rows` |
| a `switch` whose tag or any `case` reads state: tagless, over a `State`, a `Derived` or a resource read, a struct tag | `SwitchState`, `SwitchDerived`, `SwitchKind`, `SwitchWhole` |
| `{{ x := expr }}`, `{{ x := State(ctx, v) }}` in a keyed row or a branch | `Declarations`, `RowState`, `BranchState` |
| `{{ }}` statements that write the template's own locals: `=`, `op=`, `++`, `var`, `if`, `for`, `switch` | `Statements` |
| an `if` or a `switch` with an initializer | `Initializers` |
| `for` over an int, `for` with a condition, the three-clause `for` (never a list of rows: the whole block renders again) | `Loops` |
| `class={ ... }` of strings, `[]string`, `templ.KV(string, bool)` and `templ.Classes(...)` of those | `Classes` |
| `@component(args)` of the module (any file of the package, or another package of the same `go.mod`), not recursive, with no block of its own | `Components`, `OtherFileComponents`, `PackageComponents` |
| a call's children and `{ children... }` in a component, rendered zero, one or more times, forwarded, with state | `Children`, `ChildrenInRows`, `ChildrenTwice`, `ChildrenForwarded`, `ChildrenState` |
| a `templ.Component` made of a template of the module or `templ.NopComponent`: passed, declared, rendered with `@v` | `ComponentValues` |
| `{{ r := Ref(ctx) }}`, `{ r.Attr()... }` or `r.Attr()` passed to a parameter of type `templ.Attributer`, its methods in handlers | `Refs`, `RefRows`, `RefInComponent` |
| `{{ d := Derived(ctx, expr) }}` read by text, attributes and conditions | `DerivedValues` |
| a `templ.Attributes` literal with constant keys: spread, passed on, declared | `Spreads` |
| a generic component, its type argument inferred or explicit; a value of a type parameter's type only passed on; a `ui.Form[T]` read by `Error`, `Pending`, `Failed`, `Progress`, `Sent`, `Total` and spread by `Attrs`, `ErrorFor` (never `Values`; `Field` only on an input whose kind needs no field type) | `Generics` (and `PageGenericForms` in `internal/coherence/pages`, with its 422 renders) |
| reactive text, `Attr`, `Attrs`, reading state or not | `Markers`, `StaticAttrs` |
| handlers of package `on` with constant options, `on.Window`, `on.Document`, `on.Event` | `Markers`, `Events` |
| `on.Mount`, `on.Visible`, `on.SizeChange`, `on.Interval`, `@Effect`, `Keep` | `Markers` |
| `on.Leave` (with `on.BeforeFetch`), `on.Flash`, `on.Failure` | `Triggers` |
| `Class`, `Style` | `Toggles` |
| `Bind`, `BindGroup`, on any field, on `details` and a contenteditable element | `Binds` |
| the options of a bound select (`Bind`, `BindField`, `BindAt` in a keyed row), marked by the generator or by `OptionValue` in a component, a value no option holds, a duplicate; the content of an empty bound textarea | `BoundSelects` |
| handlers and triggers of package `on`, a ref's `Attr` and `Join` of attributes (nil parts, duplicate keys), passed to a component as `templ.Attributer` or `templ.Attributes`, `nil` for a map, spread by it | `AttrArgs` |
| a component reading a procedure, a stream, a form, a resource or a shard its own package declares (unexported too), or another package exports (`kit.Rename`), called from its package or another; a shard by the name its declaration gives it | `FormHandles`, `ShardHandles` |
| a function of the module, a function literal or a function parameter passed on, given to a component's parameter of a function type (`link func(page int) string`); never a capture of a block, a view's payload or a marker | `FuncArgs` |
| a struct of values and components written at a component's call (`@Modal(ModalOptions{Title: "t", Actions: Buttons()})`): every component field given; the callee renders `@o.Actions`, passes it or the whole struct on, reads its value fields | `StructComponents` (and `PageStructComponents` in `internal/coherence/pages`) |
| `BindField`, `BindAt`, on any field and on `details`, with `Lazy` or `Debounce`, in a keyed row, a key no row has | `FieldBinds`, `FieldBindRows` |
| `BindAt` in a generic component whose rows and key are its own parameters (`RowField[R any](rows Signal[[]R], key int, field string)`, the key generic too), one browser form for every row type, each call checked by its row type | `GenericRows` |
| `ConfirmLeave` whose message the translator translates (constants, parameters, locals; never state) | `Guards` |
| a form's `Attrs`, `Field` and `ErrorFor`, an instance (`{{ rf := f.At(k) }}`), a form passed to a component; `f.Error`, `f.Values`, `f.Pending` | `Forms` (and `FormsPage` in `internal/coherence/pages`, with its 422 renders) |
| `@ui.NotFound(c)` of a call of a component of the module, or of `nil` | `NotFound` |
| `@templ.Raw(s)` of a string the browser computes (a resource's field, a parameter, a constant, a function the translator translates); constant HTML that declares a shadow root stops (below), one in computed HTML is attached only in the server's document | `Raw` |
| a page's view only (`docs/pageviews.md`): `{{ x := State(ctx, v) }}` at page level | `PageState` in `internal/coherence/pages` |
| a page's view only: a block in the page or in a component of the module it calls | `PageBlocks`, `ComponentBlocks`, `PackageComponents` |
| a page's view only: a resource, a procedure or a shard (`Refresh` in a handler, `Pending`, `Failed`; reaching every instance of the shard on the page, the islands the view placed included), read in `{{ }}`, an expression or a handler | `PageResources`, `PageProcedures`, `PageShardHandles` |
| a page's view only: the page's parameters of type string, int, []string or *string | `PageParams` |
| a page's view only: `Query` and `QueryFlag` at page level (the first render starts from the destination URL's query) | `PageQuery` |
| a page's view only: `LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, `Leader` and `Snapshot` at page level (rendered with their initial, restored at the bind to what this tab holds; another tab's `Broadcast` value comes later; a `Leader` with false, until this tab leads) | `PageStorage` |
| a page's view only: a shard placed with `Component`, `Defer` or `Lazy` outside blocks, declared in the page's package or another of the module with a constant name and options (`ui.Debounce`, `ui.Every`, `ui.Live`), its fallback `nil` or a component call | `PageIslands`, `PageForeignIslands` |
| a page's view only: `@ui.Head() { ... }` (here or in a component of any package of the module) with `title`, descriptive `meta` and `link` elements whose `name`/`property`/`itemprop`/`rel`/`as` are constants; `if`/`for`/`switch` that read no state among them | `PageHead`, `PageHeadTitle` |

The generator's construct table (`internal/templgen/blockcheck.go`) is this
list: the builder asks it for every construct it writes, and a test fails
when an allowed row has no coherence case.

Anything else stops the block. The warning names the first construct and
its place:

```
app.templ:12:3: warning: reads state but is rendered once on the server; the browser cannot render it again because its body places a shard (at app.templ:14:5); to render it again when the state changes, make the component a shard with ui.NewShard1 (or NewShard0 to NewShard3) and pass the signal as its argument
```

| Stops the block | Its body ... |
| --- | --- |
| a shard placed with `Component`, `Defer` or `Lazy` | places a shard inside a block, which renders again in the browser: place it at page level, inside an element that state hides (hidden?={ … }), and with Lazy it loads when first shown |
| a form's `Field` of any kind, or its `ErrorFor`, with a path that is no constant nor `f.Name` with constant rows and field (on a form with a concrete input type; a generic helper's `Field[T]` takes the path as a parameter, and its call passes a constant) | spreads f.Field(path) with a path the generator cannot follow: write a constant path, or f.Name with constant parts |
| a form's `Field` on a checkbox or radio whose value its field reads in another form (`on` for a bool, `01` for an int), whose value is of another type than its field, or of a float64 field | spreads f.Field("Agree") on a checkbox or radio whose value "on" its field reads as true: write value="true", ... |
| a form's spread on a form that is no variable | spreads the attributes of o.Form, which is no variable: ... |
| `ui.Head` (in a block or a component a block calls) | calls ui.Head inside a block, which renders again in the browser: call it at page level, outside an if, a for or a switch over state |
| `ui.Scripts`, `ui.Styles` (in a page or an error page: an ERROR at generation, also through a component it calls) | calls ui.Scripts, which belongs to the head of a layout or of the framework's document |
| another component of package `ui`, as `ui.Script` | calls ui.Script, a component of package ui the browser cannot render |
| `ui.Fail`, `ui.Redirect`, `ui.Moved` | calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server |
| `templ.Raw` of HTML the browser cannot compute, or with errors | writes templ.Raw of HTML the browser cannot compute (MESSAGE): return the HTML from a resource, or place it through a shard |
| a component marked `//templstack:server` | calls X, which is marked //templstack:server, so the browser cannot render it; place it as an island: var x = ui.NewShard1("pkg.x", X) and @x.Component(a), or mark the page //templstack:server |
| `ctx` other than as the first argument of a call of the framework's module | f(ctx) reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server |
| `ui.Request(ctx)`, `ui.Cookie(ctx, …)`, `ui.Flashed(ctx)`, `ui.Session(ctx)` and a value of the request (URL, query, header) | ui.Request(ctx).URL.Path reads the request: take the path from the page's parameters, the query from URL state (Query), cookies, headers, the session or the viewer from a resource; or mark the component //templstack:server |
| a `Derived` that reads no state, or outside `{{ d := Derived(ctx, expr) }}` | declares a derived value that reads no state: write {{ x := expr }}; declares a derived value |
| `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, `Leader`, `Snapshot` declared inside | declares Query inside a block, which renders again in the browser: declare it at page level |
| `s.Peek()` outside a function literal (in markup outside every block too: an ERROR at generation) | s.Peek() reads the value without following it, which a {{ }} statement outside every block (a State's seed, a value computed once) and a function literal (a handler, an Effect's function) are for; in markup and inside a block, which the browser renders again from what they read, read it with Get |
| `State` or `Ref` in a block of a shard's template or of a helper of it (also in a component the block calls, or in a component value one of them makes: calls X, whose body declares state inside a shard), or in a row without a key | declares state inside a shard; ... in a row whose element has no data-templstack-key or id |
| a component of another module (another `go.mod`, the framework's packages) | calls X, a component of another module |
| a component of another package of the module whose package does not generate | calls X, whose package does not generate: ERROR |
| a component of another package behind middleware the block's package is not behind | calls X, whose expressions are behind the middleware of P, which does not run for every page of this package (views: which is not the code group of the page's view) |
| a component written in Go, recursive, or with a block of its own; children of a component value, of a marker or of a function of `ui` | calls X, a component written in Go; calls X with children; ... |
| a `templ.Component` from outside the block or the view, or one made in Go, by a function variable (`@kit.Made()` of `var Made = func() templ.Component`) or a conversion (`@templ.ComponentFunc(f)`) too; a component value used other than spread, rendered or passed on | passes a templ.Component; passes c, a templ.Component from outside the block or the view: make the component value inside it; renders X, a component written in Go: make it a template, or place it through a shard; uses v, a value the browser holds as markup, other than by spreading or rendering it, or passing it on |
| in a generic component, a value of a type parameter's type read other than passed on | reads v of type T, which holds a type parameter: a generic component may only pass such values on to a component |
| in a generic component, `BindAt` whose rows or key are read from a struct (`o.Rows`) instead of being its own parameters | binds rows by o.Rows of type Options[R], which holds a type parameter: a generic component's BindAt takes the rows and the key as its own parameters |
| in a generic component, a `ui.Form[T]` read other than by `Error`, `ErrorFor`, `Pending`, `Failed`, `Attrs`, `Progress`, `Sent`, `Total`, or `Reset` and `Cancel` in a handler | reads f of type ui.Form[T], which holds a type parameter: a generic component may only read Error, ErrorFor, Pending, Failed, Attrs, Progress, Sent and Total of such a form, call Reset and Cancel in a handler, and pass it on to a component |
| a component of another file or package whose own body stops | calls X, whose body CONSTRUCT (at PLACE): the callee's own stop, PLACE from the module's root |
| a component whose float product would need a conversion in its Go | calls X, which multiplies floating-point values: a block does not change the Go of a component |
| `SET.URL(name)` of a `ui.Files` set with a name that is not a constant (a constant name renders: docs/files.md) | has an expression the browser cannot run: assets.Static.URL(post.Image): the file's name is not a constant: return the URL from the resource (Static.URL(name) in the resource's function), or write the constant name |
| a value that is not state holding a struct with an exported field the block never reads | reads X, whose fields ... the block does not show; they would be written into the page: ... |
| a block marked `//templstack:static`, in it or in a component it calls (a page's view renders one outside its blocks: `docs/structure.md`, "Opt-out") | holds a block marked //templstack:static, which only the server renders: the whole block stays on the server; move the marked block out of this one, or, to keep its markup out of public code (a page's view renders a marked block too), mark the page //templstack:server REASON or place the markup through a shard |
| a block inside `<svg>` or `<math>` (a `foreignObject`'s HTML content is fine) | is inside <svg>, whose markup the browser cannot render again there |
| `{! c }`; `{ children... }` of a block or a page; `templ.GetChildren` | passes a templ.Component; renders { children... }; calls templ.GetChildren: write { children... } where the children go |
| `<script>`, `<style>` in any case, `<!DOCTYPE>` | writes a <script> element; ... |
| `Class={ ... }` or another case of the name | writes Class={ ... }: write the name class in lower case |
| a class item of another type: a named string type, a map, `templ.Class`, a `templ.KeyValue` that is no `templ.KV(...)` call | writes class item X of type T: what to write instead |
| `style={ ... }` | writes style={ ... }, which is removed: write { Style("STATIC", "property", value)... } (reactive or not), a constant style="…", or a class |
| a `<template>` with the attribute `shadowrootmode`, in any case, also where a conditional, bool or expression attribute, `Attr`, `Attrs` or a literal may write it, or with a spread of a parameter or a local, whose names are unknown there; also in the constant HTML of `templ.Raw`, or a constant part of its concatenation; any other `<template>` renders (a page that declares a shadow root is loaded as a document: `docs/navigation.md`) | writes a <template> that has, or through a spread may have, shadowrootmode: only a document's own markup attaches a declared shadow root; render it on the server: keep the element outside the block, or attach the shadow root from a script |
| a computed attribute name, with any value or none (`{ name }="x"`, `{ name }`); a spread of attributes a Go function makes (`{ links.Download()... }`), or of `templ.Attributes` from outside the block or the view; a literal's key that is not a constant name, or in the event, style, srcset, srcdoc or animation context; a literal's value other than string, int, float64, bool, `templ.SafeURL`, `templ.KV(string, bool)` or nil | computes an attribute name; spreads links.Download(), attributes a Go function makes: write the templ.Attributes literal in the template; passes m, attributes the browser cannot write: ...; uses m, attributes from outside the block or the view: ...; spreads templ.Attributes with the key ... |
| attributes that may hold a handler or a trigger (a parameter, `Join` of one) used inside a `for` loop they were not made in, or made into a component value | uses a inside a for loop, attributes made outside it ...; makes a component value of X with attributes that may hold a handler ... |
| a `templ.Component` in a field of a struct that is no parameter or local holding a struct built at a call (`@box.Body` of a package variable) | renders box.Body, a templ.Component in a field of a struct, which the browser cannot hold: pass the component as the children of the call, or as an argument of its own |
| a struct holding components passed to a component other than as a literal at the call, one that leaves a component field out, or with an embedded or unexported field, or a value field of a type the browser cannot hold | passes opts, a struct holding components, which the browser builds only at the call: write the struct literal in the call, as kit.ModalOptions{...}; builds kit.ModalOptions without Actions, a component it holds: give every component field at the call; ... |
| in a generic component, `f.Field(path)` of a `ui.Form[T]` on an input whose kind depends on the field's type | spreads f.Field(name) of ui.Form[T], a form whose type holds a type parameter: the input's kind depends on the field's type, which a generic component does not know; spread the field in a component of the form's own type |
| a handle a component reads, where the block's Go hides its name by a local | calls X, which reads save, a handle its package declares, which a variable of the same name hides here: rename one of them |
| an attribute in templ's event, srcdoc, srcset or animation context | writes an attribute in the srcdoc context |
| a `{{ }}` statement, an initializer or a loop the translator rejects (a range over a map, a string, a channel or a function), or a range that assigns variables declared before the loop (`for i, x = range xs`; write `:=`) | has a {{ }} statement / an initializer / a for loop the browser cannot run: its message; has a for loop the browser cannot run: its range assigns variables declared before the loop, with =: declare the loop's own, with := |
| a type switch; `fallthrough` | has a ... |
| `{ v }` of a type with a `String` or `Error` method | writes { v }, which templ writes with T.String: write { v.String() }, or format it in the resource |
| `{ v }` of another type | writes { v }, whose type T has no text the browser writes as fmt does |
| a binding option other than `Lazy` or `Debounce` of a constant, written in the call (`Bind(s, kit.Lazy)` of `var Lazy = rx.Lazy`, a function that returns an option, a duration that is no constant); two options are an error of generation (`docs/handleroptions.md`) | uses a binding option the browser cannot write: write `Lazy` or `Debounce(300*time.Millisecond)` at the call |
| `templ.KV` whose arguments one call returns (`templ.KV(pair())`; `State(seeded(ctx))` is an error of generation, `docs/templates.md`) | writes class item templ.KV(pair()) of type T: ... |
| handler options or an option the browser cannot write; `ConfirmLeave` whose message the translator cannot translate | uses X; uses ConfirmLeave with a message the browser cannot compute (ITS MESSAGE): write the message from constants and parameters, or compute it in the resource |
| an expression the translator rejects, a constant of the build target (`runtime.GOOS`, `os.PathSeparator`: `docs/expressions.md`, "Constants are folded with Go's rules") in a marker that reads no state too, and in what the block's code holds as text: the names of `Keep`, `Attr`, `Attrs` and of an event, a spread's keys, the constant parts of `Class` and `Style`, the constants of `Debounce`, `Throttle`, `on.Interval` and `on.Keys`, in a view a shard's name and the durations of its options | has an expression the browser cannot run: its message, as the constant runtime.GOOS depends on the target the binary is built for: ... read it from a variable, whose value the server sends |

The stop for a call of a `//templstack:server` component of another
package says to declare the shard in the component's own package, under an
exported name, and to place it from the caller by that handle:
`declare it as a shard in package kit: var ThreeShard =
ui.NewShard3("kit.three", Three), and place it with
@kit.ThreeShard.Component(a, b, c)`. A component of the caller's package
keeps the short hint above; one of more than three parameters is told that
no shard takes them.

`{{ }}` statements, `if` and `switch` with an initializer, the three-clause
`for`, `for cond` and `for range n` follow `docs/expressions.md`, "Statements
in templates": a local a statement declares or assigns is the block's, scoped
as Go scopes it. A loop other than a range over a slice is never a list of
rows: when what it reads changes, the whole block renders again. A `range`
over a map, a string, a channel or a function stops the block with the
translator's message.

templ's formatter (`templ fmt`) writes a `{{ }}` that holds a block statement
(`if`, `for`, `switch` with braces) over several lines, and one with `;`
between statements differently each time: write one statement per `{{ }}`,
and an `if` or a `for` inside `{{ }}` over several lines as `templ fmt`
prints it.

A callee's own stop is named with its place in the callee's file, and
recursion across files is named along the calls:

```
list.templ:22:5: warning: reads state but is rendered once on the server; the browser cannot render it again because its body calls greet, whose body has an expression the browser cannot run: parameter ctx of viewer of type context.Context is not supported in a reactive expression (at rows.templ:17:7); ...
list.templ:30:5: warning: ... because its body calls ping, whose body calls pong, whose body calls ping, which calls itself (at list.templ:38:4); ...
```

A callee of the same file still names its stop bare.

Inside a shard, a block that does not build keeps the shard's warning
(`docs/shards.md`), with the construct inserted before its hint.

## Field bindings and the leave guard in the browser

The builder writes `BindField` and `BindAt` as `b.bindField(FORM, signal,
field, option)` and `b.bindAt(FORM, rows, key, field, option)`: FORM is
`field` (value, or checked for a bool field), `content` (the marker alone:
a textarea, a select, an input that writes its own value or checked) or
`open` (a `details` element); the option is `""`, `lazy` or `debounce:N`.
`ConfirmLeave(condition, message)` is `b.guard(REF, captures, message)`,
the message computed in the browser: it reads no state (the rewrite's rule),
so it equals the server's. `on.Leave`, `on.Flash` and `on.Failure` are
`b.on("t", NAME, REF, captures)` as the other triggers. The module
`blockMarkers.js` that holds the first three loads only with generated code
that calls them (`ui/assets.go` `builderImports`).
