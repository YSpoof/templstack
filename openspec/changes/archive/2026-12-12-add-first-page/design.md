# Design

## Status: largely history

The change `use-templ` replaced the project's own template language with
templ before this change was archived, and this change's specifications were
rewritten for templ. Read decisions 1 to 6 and 10 as history: `.templstack` files,
`internal/template`, the own generator, `ui.View`, `ui.Writer` and `ui.Event`
no longer exist (templ components, `templstack generate` on `.templ` files and
`rx.Event` took their places). Decision 7's wire format was changed by
`use-templ` (binding attributes named by reference, the marker token).
Decisions 8, 9 and 11 still hold in substance and were extended by later
changes. The capabilities `template-language` and `code-generation` were
withdrawn. Reviews of this change happened per unit; there was no single
review of the whole diff.

## Context

See `proposal.md` for motivation. The translator (`internal/transpile`), the
coherence harness and `browser/expr.js` exist. `ui` holds `Signal` and `If`.

The user settled the syntax: a component is a Go function returning markup,
bare text with `{expr}` for server values and `$(expr)` for reactive ones,
attributes without prefixes (`onclick=$(...)`, `hidden=$(...)`), extension
`.templstack`. Everything else below was decided without the user, who asked for
the work to continue on recommendations. Those decisions are marked
**(unreviewed)** and listed again in `docs/context.md`.

## Goals / Non-Goals

**Goals:**

- A template file reads as Go. No new keywords, no second way to call a
  function.
- Generation needs no type information to produce the Go code's structure;
  types are used only where JavaScript is produced or a value's rendering
  depends on its type.
- One wire format, written by `ui` and read by `browser/runtime.js`, simple
  enough to state in a table.

**Non-Goals:**

- Structural changes in the browser. Showing and hiding goes through
  `hidden`; anything more is a shard, in a later change.
- Minimal HTML output, source maps, a watch mode, formatting of templates.
- The multiply-add rewrite of floating-point products (stays recorded in
  `docs/context.md`; the test machine never fuses).

## Decisions

### 1. Packages

```
internal/template/     .templstack text -> syntax tree (no Go type knowledge)
internal/generate/     syntax tree -> Go source; type-check; call transpile
internal/gosrc/        gains loading with in-memory files
cmd/templstack/             the command
ui/                    Cx, View, Writer, Page, Assets, Scripts, Text, Event
browser/               expr.js (helpers), runtime.js; embedded in Go
examples/hello/        example application and end-to-end test
```

### 2. Finding markup in Go **(unreviewed)**

The parser walks the file with a small Go lexer (strings, runes, raw strings,
comments, brackets). A `<` starts markup when the previous significant token
cannot end an operand, that is, when it is not an identifier, a literal, `)`,
`]` or `}`, and the next character is a letter, `>` or `!`. After `return`,
`(`, `,`, `=`, `:=`, `{` and similar, `<` is markup. This is the rule JSX
uses. Go inside markup (`{...}`, `$(...)`) is scanned the same way, so markup
nests.

### 3. Syntax tree (contract: `internal/template/ast.go`)

The file is a list of parts: Go text (byte range) and markup. Markup nodes:
`Element`, `Fragment`, `Doctype`, `Text`, `GoExpr` (`{expr}`), `Reactive`
(`$(expr)`), `If`, `For`. Go inside markup is `Code`, again a list of parts.
Every node has byte offsets `Start`, `Stop` into the file. The types are
fixed in `ast.go`; parser and generator are written against it.

Control flow is written inside braces, `{if c { ... } else { ... }}` and
`{for ... { ... }}` **(unreviewed)**. A brace already means "Go here", so a
keyword after it is unambiguous, while a bare `if` among text is not (templ
has that ambiguity). The body is markup children. The header ends at the
first `{` outside parentheses and brackets, as in Go.

Text follows the JSX whitespace rule (see the spec). Static text and static
attribute values are HTML as written, copied verbatim.

### 4. Components are functions, used by calling them **(unreviewed)**

`{Card(cx, "Title", <p>body</p>)}`. Children are an ordinary parameter of
type `ui.View`. A tag form with named properties (`<Card title="...">`) needs
the callee's signature at generation time, across files that are being
generated in the same run and across packages; that is real machinery for
sugar, so it waits.

A component takes `cx *ui.Cx` when it needs signals or the request
**(unreviewed)**. Explicit, like `context.Context` everywhere else in Go;
Topcoat does the same with `cx: &Cx`.

Errors: a component returns only `ui.View`, so calls compose as expressions.
`ui.Fail(err)` is a view that fails the render. Error boundaries come later.

### 5. `ui` rendering API (contract: stubs in `ui/`)

```go
type Cx struct{ /* context, request, signal counter */ }
func NewCx(ctx context.Context) *Cx
func (cx *Cx) Context() context.Context
func (cx *Cx) Request() *http.Request          // nil outside HTTP

type View interface{ Render(w *Writer) }
type ViewFunc func(w *Writer)

type Writer struct{ /* buffer, cx, first error */ }
func (w *Writer) Raw(html string)                        // static HTML
func (w *Writer) Text(text string)                       // escaped text
func (w *Writer) View(v View)                            // nil renders nothing
func (w *Writer) Attr(name string, value any)            // ` name="v"`, bool = presence
func (w *Writer) Bind(ref, text string, captures ...any) // reactive text
func (w *Writer) BindAttr(name, ref string, value any, captures ...any)
func (w *Writer) On(event, ref string, handler any, captures ...any)

func Text[T Scalar](v T) string                 // the shared text form
func RenderString(cx *Cx, v View) (string, error)
func Fail(err error) View
func Page(render func(cx *Cx) View) http.Handler
func Assets() http.Handler                      // mount at "/_templstack/"
func Scripts() View
func RegisterScript(key, source string)         // called by generated code
```

`value any` in `Attr` and `BindAttr` is a scalar; the generator guarantees
it. `handler` in `On` is never called on the server; passing it keeps the
handler compiled and type-checked by `go build`.

### 6. Generated Go

```go
// Code generated by templstack from counter.templstack. DO NOT EDIT.

package app

import ( /* the template's imports */; templstackui "github.com/yspoof/templstack/ui" )

//line counter.templstack:5:1
func Counter(cx *ui.Cx, start int) ui.View {
	count := ui.NewSignal(cx, start)
	return templstackui.ViewFunc(func(templstackW *templstackui.Writer) {
		templstackW.Raw("<button")
		templstackW.On("click", "3f2a91c0.0", func() { count.Set(count.Get() + 1) }, count)
		templstackW.Raw(">Count: ")
		templstackW.Bind("3f2a91c0.1", templstackui.Text(count.Get()), count)
		templstackW.Raw("</button>")
	})
}

func init() { templstackui.RegisterScript("3f2a91c0", "[[(count) => ...,\"s\"], ...]") }
```

- Go text is copied verbatim, with `//line` directives so positions in type
  errors and in compiler errors refer to the template.
- `{expr}` becomes `templstackW.Text(templstackui.Text(expr))` for a scalar and
  `templstackW.View(expr)` for a view. Which one needs the type.
- `{if}` and `{for}` become the Go statement with the children's calls
  inside.
- A reactive expression with no signal among its captures is static:
  `templstackW.Text(templstackui.Text(expr))`, no binding.
- The script key is the first 8 hexadecimal digits of the SHA-256 of import
  path, a slash and the file name. A reference is `key.index`.

Two passes, because captures and types are known only after type-checking:

1. Emit the "check form": the final structure with reactive expressions in
   place but no captures and empty references, and `{expr}` wrapped in a
   placeholder call.
2. Type-check the package from memory (`gosrc`, with the check forms of all
   its templates and its ordinary `.go` files, ignoring `*_templstack.go` on
   disk). Find each placeholder and reactive expression in the syntax tree by
   the reserved names. Call `transpile.Expr` for reactive expressions. Emit
   the final form.

Alternative: one pass with generic helpers that need no types. Rejected:
captures must be listed in the order the JavaScript expects, and that order
comes from the translator.

Type errors come out of step 2 with template positions through the `//line`
directives. Errors of step 2 make the command fail before any file of that
package is written.

### 7. Wire format (contract between `ui` and `browser/runtime.js`)

| What | HTML |
| --- | --- |
| Reactive text | `<!--ts$ REF PAYLOAD-->TEXT<!--/ts$-->` |
| Reactive attribute | the attribute itself, plus ` data-ts-bind:NAME="REF PAYLOAD"` |
| Event handler | ` data-ts-on:EVENT="REF PAYLOAD"` |

`REF` is `key.index`. `PAYLOAD` is a JSON array with one entry per capture,
in order:

| Capture | Entry |
| --- | --- |
| `int` | decimal string, `"-3"` |
| `float64` | string that JavaScript `Number()` reads back exactly: shortest digits, `"NaN"`, `"Infinity"`, `"-Infinity"`, `"-0"` |
| `string` | string |
| `bool` | `true` or `false` |
| signal | `[id, code, value]`: id a non-negative integer, code one of `i f t b`, value as above |

Numbers travel as strings because JSON numbers lose 64-bit integers and
cannot say `NaN`. The expression table gives the type code of each capture
(`s` for a signal), so the browser knows how to read each entry.

A signal is written in full at every reference. The first one the browser
meets creates it; later ones are ignored. That keeps the format free of
ordering rules, which streaming and shards will need.

Escaping: inside a comment, the JSON has `-`, `<`, `>` and `&` replaced by
`\u002d`, `\u003c`, `\u003e`, `\u0026`. After the number-as-string rule these
characters occur only inside JSON strings, where the escapes are valid, so
the comment cannot be closed early. Inside an attribute the JSON is escaped
as any attribute value.

Expression table, one per generated file, registered at `init`:

```js
[[(count) => () => { count.set($.add(count.get(), 1n)); }, "s"], [(count) => count.get(), "s"]]
```

`ui.Assets()` serves three modules: `expr.js` and `runtime.js` from the
embedded `browser` directory, and `exprs.js`, assembled from the registry:

```js
import * as $ from "./expr.js";
export default { "3f2a91c0": [[...], ...], ... };
```

`ETag` is the SHA-256 of the body. No `eval`, no inline script, so a strict
Content-Security-Policy works.

Alternative: Topcoat ships each expression's JavaScript inside the HTML and
compiles it with `new Function`. Rejected in the transpiler change already.

### 8. Rendering rules shared by both sides

- Attribute value `bool`: present or absent. Anything else: `Text(value)`.
- URL attributes: the rule of the spec, implemented once in Go
  (`ui`) and once in `runtime.js`.
- Text form: `ui.Text` and `$.text`. For `float64` the definition is
  JavaScript's `Number` to string; Go reproduces it from
  `strconv.FormatFloat(f, 'e', -1, 64)` digits. The coherence harness
  compares the text form of every scalar result, so each existing case also
  tests this.

### 9. Browser runtime

One module. Signals hold a value and a set of subscribed effects; an effect
re-tracks its reads on every run; changed signals schedule their effects in a
microtask; an effect runs at most 100 times per flush. On start a tree walk
over elements and comments reads the markers of decision 7. Text bindings
replace the nodes between the two comments. The first run of an effect only
subscribes when the computed text equals what the server wrote.

Events: the handler function is created once per element from the captures;
a `ui.Event` parameter receives `{value(), checked(), key()}` over the DOM
event.

Tests run in `node --test` against a small fake document written for the
tests (elements, attributes, comments, child lists, events). The real browser
is covered by the end-to-end test.

### 10. `ui.Event` in the translator

A root function literal may take one `ui.Event`. `e.Value()`, `e.Checked()`,
`e.Key()` become `e.value()`, `e.checked()`, `e.key()`. On the server the
type exists so templates type-check; its methods return zero values. The
harness gets an event parameter kind built from a string and a boolean.

### 11. End-to-end test **(unreviewed)**

`examples/hello` is a small program with a counter, a two-way input, a
toggle, a list and a component with children. Its test starts the server on
a free local port, runs Google Chrome headless with `--dump-dom` on a page
that carries a test-only script which clicks and types and then marks the
document as done, and checks the dumped HTML. No browser automation protocol
is needed, so no WebSocket client. The test lives behind `scripts/e2e.sh`
with its own cap, because a browser needs more memory and threads than the
default cap allows; `scripts/test.sh` stays fast and does not need Chrome.

## Risks / Trade-offs

- [`<` rule misreads Go] A `<` after an operator-like token followed by a
  letter is always markup, which is never valid Go there, so valid Go cannot
  be misread. Broken Go may give a markup error instead of a Go error. →
  Acceptable.
- [Verbatim static text] A stray `<` or `&` in text is copied as written and
  the browser repairs it. → Same as writing HTML by hand.
- [Two passes] Each package is type-checked from source on every run, which
  will be slow for large applications. → Later: cache, or a watch mode.
- [Generated code names] `templstackui` and `templstackW` are reserved; a template that
  uses them breaks. → Documented.
- [URL allow-list is small] `data:` images are refused. → Safe default; an
  explicit trusted-URL type can come later.
- [Assets path fixed] `/_templstack/` is hard-coded in `Scripts`. → Routing change
  will own mounting.

## Open Questions

- Tag syntax for components.
- Whether `ui` should be split (`ui` for templates, another package for
  serving) once routing exists.
