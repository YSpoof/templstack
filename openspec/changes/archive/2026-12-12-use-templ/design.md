# Design

## Context

See `proposal.md`. A spike (branch `spike/templ`) showed that unmodified
templ v0.3.1118, marker calls in templ files and a post-pass over the
generated Go produce the existing wire format, with the browser runtime
untouched. templ's runtime was read for the facts this design relies on; they
are listed in `docs/context.md`.

The user chose templ and accepts a fork if templ does not expose what is
needed. Decisions below that the user has not seen are marked
**(unreviewed)**.

## Goals / Non-Goals

**Goals:**

- Template files are plain templ: templ's own tools (`templ fmt`, `templ
  lsp`, editor plugins) work on them without knowing about this framework.
- One command generates everything; its errors point into `.templ` files.
- Template code reads without a package prefix.

**Non-Goals:**

- New template syntax. A fork that adds `$(...)` is possible later and would
  still use the same post-pass.
- Shards and streaming on templ; they get their own changes.

## Decisions

### 1. Unmodified templ, used as a library

`templstack generate` imports templ's `parser/v2` and `generator` packages and
produces `name_templ.go` itself. Nothing in templ is patched. The templ
version is pinned in `go.mod`; a test generates a file without markers and
requires the same bytes as templ's own command, so a templ upgrade that
changes generation is noticed.

The post-pass finds marker calls through type information (the called
function's package and name), never by matching generated text, because the
shape of templ's generated code is not a documented contract.

Fork: only if templ stops exposing the parser, the generator or the source
map. Not needed today.

### 2. A template vocabulary made for dot import

The user wants template code to read without a package prefix. The names a
template uses live in their own small package, `github.com/yspoof/templstack/rx`, meant to be
imported as `import . "github.com/yspoof/templstack/rx"`:

| Purpose | In a templ file |
| --- | --- |
| State | `{{ count := State(ctx, 0) }}` |
| Reactive text | `@Text(count.Get() + 1)` |
| Reactive attribute | `<p { Attr("hidden", !open.Get())... }>` |
| Event handler | `<button { on.Click(func() { count.Set(0) })... }>` (package `on`, by name) |
| Two-way input | `<input { Bind(name)... }/>` (specified by `add-client-reactivity`; `Model` was the first form) |
| Conditional value | `If(cond, a, b)` |
| Text form of a value | `Format(v)` |

`rx` exports only what templates and reactive expressions need (`State`,
`Signal`, `Text`, `Attr`, `Attrs`,
`Model`, `If`, `Format`, `Event`), because every exported name can collide
with a name of the importing package. A collision is an ordinary Go error,
reported at the template position; the cure is the normal import with the
`rx.` prefix, which works everywhere too.

Everything an application's Go code uses outside templates stays in
`github.com/yspoof/templstack/ui`: `Page`, `Assets`, `Scripts`, `NotFound`, `Request`, procedures.
The two share their machinery through an internal package, so neither exports
low-level encoding functions.

`State` instead of `NewSignal` **(unreviewed)**: it reads better bare and
sits beside `Derived` and `Effect`, which the change `add-client-reactivity`
adds.

A marker's argument is an ordinary Go expression. On the server it is
evaluated as written and gives the first render. The post-pass translates the
same expression to JavaScript. The post-pass rewrites a marker call by
replacing the function's name only, so it works with and without the prefix.

### 3. The render context travels in `context.Context`

templ gives every component an implicit `ctx`. `ui` stores its `*Cx` there.
`State(ctx, initial)` takes the context and finds the `*Cx`; called
with a context that does not carry one, it panics with a message that names
`ui.Page`. Components need no framework parameter.

Procedures keep `func(cx *ui.Cx, ...)`: they are called by the endpoint, not
from a template.

### 4. Generation in one pass over memory

For each directory with `.templ` files:

1. Parse each file with templ's parser and generate its Go into memory,
   keeping the source map templ returns.
2. Type-check the package from memory (`internal/gosrc` overlay) together
   with its ordinary Go files.
3. In each generated file find the marker calls. Translate the expression
   argument with `internal/transpile`. Rewrite the call in place:

   | Written | Rewritten to |
   | --- | --- |
   | `Text(expr)` | `TextRef("key.3", expr, captures...)` |
   | `Attr("hidden", expr)` | `AttrRef("hidden", "key.4", expr, captures...)` |
   | `on.Click(fn)` | `OnRef("click", "key.5", fn, captures...)` |

   Captures are written from `JS.CaptureExprs`, so a procedure of another
   package keeps its qualifier. An expression that captures no signal is
   static and is rewritten to a form that renders the value without a
   binding.
4. Append `func init() { ui.RegisterScript("key", "[...]") }`.
5. Write `name_templ.go` once, only when its bytes changed.

A marker call that was never rewritten fails at run time with a message that
names the command. That happens when someone runs plain `templ generate`.

Errors: translator rejections and Go type errors are reported as
`file.templ:line:column: message`, mapped back through templ's source map.
`//line` directives are not used; gopls ignores them.

The script key stays the first 8 hexadecimal digits of the SHA-256 of import
path, a slash and the template file name.

### 5. Pages are `templ.Component`

```go
func Page(render func(r *http.Request) templ.Component) http.Handler
func Scripts() templ.Component
func NotFound(c templ.Component) templ.Component
func Assets() http.Handler
```

`ui.Page` creates the `*Cx`, puts it in the request's context, renders into a
buffer and writes the response only on success: status from the render (200,
or 404 through `ui.NotFound`), otherwise 500 and none of the page. A panic is
handled as before.

Removed: `ui.View`, `ui.ViewFunc`, `ui.Fail`, `ui.RenderString` and the
exported `ui.Writer`. templ components return errors themselves. This also
settles a review finding: a template could reach `Writer.Raw`. Unescaped
output is now possible only through `templ.Raw`, templ's documented escape
hatch; the requirement in `page-rendering` is reworded to say so.

### 6. Binding attributes named by reference **(unreviewed)**

Today a reactive attribute is announced by `data-ts-bind:NAME` and a handler
by `data-ts-on:EVENT`. Two problems came up:

- templ sanitizes any attribute whose name contains `src`, `uri` or `url` as
  a URL, and one named `...srcdoc` as a document, so `data-ts-bind:src` needs
  a workaround and `data-ts-bind:srcdoc` cannot be written at all.
- The HTML parser lowercases attribute names, so the browser cannot learn
  the exact name of an SVG attribute such as `viewBox` from the marker.

New form: the attribute name carries the expression reference, and the value
carries the kind and the name:

```
data-ts-7574be7a.5="b viewBox [[0,&#34;t&#34;,&#34;0 0 10 10&#34;]]"
data-ts-7574be7a.6="e click [[0,&#34;i&#34;,&#34;3&#34;]]"
```

`b` is a binding, `e` an event. A reference holds only hexadecimal digits, a
dot and decimal digits, so templ classifies the name as an ordinary
attribute, and two bindings on one element never share a name. The reactive
attribute itself (`viewBox="..."`) is still written beside it and still goes
through templ's sanitizing by its own name, which is what is wanted.

The text marker `<!--ts$ REF PAYLOAD-->text<!--/ts$-->` is unchanged.

### 6b. A token on every marker **(unreviewed)**

Markup can reach a page as data: sanitized user HTML that keeps comments or
`data-*` attributes, or attribute names chosen at run time. Without a check,
such markup could look like the framework's markers and bind expressions,
run handlers, call procedures or set signal values.

Every render creates one unpredictable token. The framework's script element
announces it, and every marker the framework writes carries it: reactive text
start and end comments, effect comments, shard start and end comments,
binding attributes and the two-way binding attribute. The runtime accepts a
marker only when it carries the token announced by the script element that
loaded the runtime and ignores all others. A page reached by in-place
navigation has its own token; content a shard renders again carries the token
of that response, named in a response header, and on a page with a token a
shard response without one binds nothing. The token never appears in logs or
events.

Why: a first version covered binding attributes only. A review showed that a
forged effect comment could make a visitor's browser call any procedure with
chosen arguments, so the token covers every marker.

### 7. Checks that need the template tree

templ's parse tree is at hand during generation, so the command rejects, with
template positions:

- a reactive text inside `textarea`, `title`, `script` or `style`, or as a
  direct child of `table`, `thead`, `tbody`, `tfoot`, `tr`, `colgroup` or
  `select`: the browser's parser moves or shows the marker there;
- an attribute written in the template whose name starts with `data-ts-`;
- a reactive attribute named `srcdoc`, or `to`, `from`, `values`, `by` on
  `set` and `animate`.

Attributes that arrive through a spread of a map built at run time cannot be
checked at generation; `Attr` refuses the same names at run time.

### 8. Development loop

Pending the second spike round: either templ's watcher runs this command as
its `--cmd`, or `templstack dev` wraps it. The earlier change `add-dev-command` is
revised or withdrawn accordingly.

### 9. What is deleted

`internal/template`, `internal/generate` (after `internal/routes` took over
route generation), `examples/hello/*.templstack` and their generated files, and
`docs/templates.md` in its current form. The capabilities `template-language`
and `code-generation` are withdrawn from the unarchived change
`add-first-page`.

### 10. Handlers: `{ on.Click(fn)... }` from package `on` (decided by the user)

The path to this form: first the attribute wrapper renamed `Do`
(`onclick={ Do(fn) }`), then one spread with the event as a string
(`{ On("click", fn)... }`), then this. The user's reason for the last step:
a string never autocompletes in the editor, so a type-safe binding needs Go
identifiers.

```templ
import "github.com/yspoof/templstack/on"

<button { on.Click(func() { count.Set(0) })... }>reset</button>
<input { on.KeyDown(func(e Event) { last.Set(e.Key()) })... }/>
<div { on.Event("item-added", func() { ... })... }></div>
```

- Package `github.com/yspoof/templstack/on`, imported by name; a dot import of it is refused.
- One function per standard element event, generated from one list that
  follows the HTML standard's global event handlers (including `command`).
  Window and document events have no function.
- `on.Event(name, fn)` for custom events: the name holds `-`, `:`, `.` or an
  upper-case letter; a standard name there is an error naming the function to
  use; window and document events are refused.
- Only as a direct spread on an element. `rx.On`, `Do`, `OnEvent`, `OnClick`,
  `OnInput`, `OnChange` and the attribute form are gone; an old form is an
  error that shows the form to write. The generated form `OnRef` stays for Go
  helpers.
- Same change: names that exist only for generated code (`TextRef`, `Toggle`,
  `Group` and the like) leave `rx` for `github.com/yspoof/templstack/rx/ref`, so a component named
  `Toggle` or `Group` no longer collides under the dot import. `Bind` on a
  `textarea` writes no `value` attribute.

## Risks / Trade-offs

- [templ is 0.x with one main maintainer] → Pinned version, a byte-equality
  test against templ's own output, markers found by type information. The
  user accepts a fork if it comes to that.
- [Wordier than `$(...)`] `{ on.Click(func() { ... })... }` against
  `onclick=$(func() { ... })`. → One form, chosen by the user; a fork could
  add syntax later without changing anything underneath.
- [Plain `templ generate` breaks the page] It writes files without the
  rewrite. → Loud failure at run time naming the command; documented.
- [templ's formatting of numbers] `{ f }` prints a float with `fmt`, not the
  shared text form. → Only reactive values need the shared form; `Format`
  is there for a static float that must match.
- [Whitespace] templ puts a space between inline elements on separate lines.
  → templ's rule, documented by templ.

## Open Questions

- Final helper spellings, after the second spike round.
- Whether `templstack dev` survives as its own command.
