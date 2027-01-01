# client-reactivity Specification

## Purpose

Gives server-rendered pages the browser-side reactivity of Svelte and Solid:
derived values, effects, class and style toggles, bindings for every kind of
form field, and the pending and failure state of server calls.

## Requirements

### Requirement: Derived values
`Derived(ctx, expr)` SHALL return a read-only value whose `Get()` gives the
value of `expr`. On the server `expr` SHALL be evaluated once, as written,
and the first render SHALL show that value. In the browser, readers of the
derived value SHALL see the new value after a signal that `expr` read
changed.

#### Scenario: First render
- **WHEN** `total := Derived(ctx, price.Get() * float64(qty.Get()))` is rendered with `@Text(total.Get())`, `price` holding `2.5` and `qty` holding `4`
- **THEN** the page shows `10`

#### Scenario: Update
- **WHEN** a handler sets `qty` to `5` on that page
- **THEN** the page shows `12.5`

#### Scenario: Derived from a derived value
- **WHEN** `double := Derived(ctx, total.Get() * 2)` is shown and `qty` changes from `4` to `5`
- **THEN** the page shows `25`

### Requirement: Derived value computed once per change
In the browser a derived value SHALL be computed at most once per change of
what it read, however many expressions read it, and SHALL NOT be computed
while nothing reads it.

#### Scenario: Three readers
- **WHEN** three reactive texts read the same derived value and one signal it reads changes once
- **THEN** the derived expression runs once and all three texts show the new value

#### Scenario: No reader
- **WHEN** no expression on the page reads a derived value and a signal it reads changes
- **THEN** the derived expression does not run

### Requirement: Derived value without a change does not notify
When a derived value is computed again and its value is equal to the
previous one, the expressions that read it SHALL NOT run again because of
it.

#### Scenario: Same parity
- **WHEN** `even := Derived(ctx, n.Get()%2 == 0)` is read by a reactive text and `n` changes from `2` to `4`
- **THEN** the text's expression does not run again

### Requirement: Effects do not run at start
`@Effect(expr, fn)` SHALL render nothing visible. The function `fn` SHALL NOT
run when the page starts in the browser, because the server rendered the
page from the same state, and SHALL never run on the server. A row of a
block that the block's render in the browser binds anew because its data
changed SHALL keep its `State`, and its effect SHALL start from the value
computed then, except for a change owed to it ("Effects run after a change").

#### Scenario: Page load
- **WHEN** a page with `@Effect(query.Get(), func(q string) { hits.Set(search.Call(q)) })` loads
- **THEN** `fn` has not run on the server or in the browser and no request was sent

#### Scenario: A row's data alone
- **WHEN** an effect of keyed rows watches `p.Base + picks.Get()` and sets a `State` of its row, and only the list changes, giving one row another `Base`
- **THEN** `fn` does not run and the row shows the value its `State` had

### Requirement: Effects run after a change
When the value of an effect's expression changed, the browser SHALL call the
effect's function once with the new value. Several changes made together
SHALL lead to one call with the latest value. A recomputed value equal to
the previous one SHALL NOT cause a call. When a block's render in the browser
binds an effect anew in the same update in which state its expression read, a
pending or failed state included, changed, the browser SHALL call the
effect's function once, with the value computed from the new captures, if
that value differs from the one the function last saw or, before any call,
the one at start; while a call made before the effect was bound anew is
awaited, that call SHALL wait until it ends; a change of the row's data
alone, or of a signal the expression only peeks at, SHALL NOT cause a call.

When a render of a block binds anew a keyed row that keeps its element and
whose key does not repeat, an `Effect` SHALL go on from the effect that the
same call of the template (equal scopes, `block-state-scopes`, and equal
references) made in the row's previous binding, wherever its comment stands,
and SHALL start anew when that binding has none. It goes on so also where the
effect at its comment has unknown scopes, unless one bound before it has taken
that effect over. Where its own scopes are unknown, where several effects of either binding share scopes and references,
or where a row named by its index is among the scopes, it SHALL go on only
from the effect last bound at its kept comment, if that one has the same
references and, where both scopes are known, the same scopes but for the
index. So it does where the previous binding has no effect of its call and the
one at its comment has unknown scopes, and after a binding in which the key
repeated. Scopes are unknown for an effect of a page's view, one bound from the
server's markup that the block's first render in the browser has not named, and
one of a block or component generated before this version, each effect judged
by itself. An effect SHALL hand over at most once, and only to the row's next
binding. A row whose render makes an effect by another call than before SHALL
be bound anew, also when its markup and captures are equal.

The effect bound anew SHALL go on with the count of the calls in a row whose
function changed the watched value itself.

The change is still lost, or an effect may go on from another one's value,
where the row's element is replaced rather than kept or the parser moves its
markup (a `<tr>` without its `<tbody>`); where rows without a key shift; and
where a signal is set and set back in the update that changes the row's data.
By design a branch that the same change opens starts its effect anew, and that
change is not passed to it, so is every row's effect where one keyed list is
written as two loops in an `if` and its `else`. Inside a keyed row the comment
still tells, by its place, for a `for` without keys, for calls the template
does not tell apart (a row whose key repeats in an inner `for`) and for a
server's row no render was paired with. So it does for an inner row that is a
call (`@Item(t)`, its key inside the component) and holds only effects. Pages
generated before this version keep the old behaviour, by place, for all their
effects until `templstack generate` is run again. A component value placed
once (`@v`) that becomes another one of the same
component has the first one's effect go on for it.

#### Scenario: One change
- **WHEN** a handler sets `query` from `""` to `go`
- **THEN** `fn` runs once with `go`

#### Scenario: Changes made together
- **WHEN** one handler sets `query` to `g` and then to `go`
- **THEN** `fn` runs once, with `go`

#### Scenario: Same value again
- **WHEN** the expression is `len(query.Get()) > 2` and `query` changes from `golang` to `gopher`
- **THEN** `fn` does not run

#### Scenario: A row's data and the signal together
- **WHEN** an effect of the keyed rows `a` and `b`, both of `Base` 2, watches `p.Base + picks.Get()` with `picks` 0, and one update gives `a` the `Base` 3 and sets `picks` to 1
- **THEN** `fn` of `a` runs once, with `4` and the new row, and `fn` of `b` runs once, with `3`

#### Scenario: A change the old row's value does not show
- **WHEN** the watched value of a row changes with `picks` only for the row's new data, and one update gives the row that data and sets `picks`
- **THEN** `fn` runs once, with the value computed from the new data

#### Scenario: A change the new row's value does not show
- **WHEN** one update gives row `a` the `Base` 1 and sets `picks` from 0 to 1, so its value stays `2`
- **THEN** `fn` of `a` does not run

#### Scenario: The signal alone
- **WHEN** only `picks` changes from 0 to 1
- **THEN** `fn` of each row runs once, with `3`

#### Scenario: A row removed with the change
- **WHEN** one update removes row `a` and sets `picks`, and the row is added back later with the data it had first
- **THEN** `fn` of `a` runs neither time, and the row added back has a new effect

#### Scenario: A kept row
- **WHEN** one update changes the data of row `a` and sets `picks`
- **THEN** `fn` of row `b`, whose data is unchanged, runs once

#### Scenario: A row's effect that keeps changing its value
- **WHEN** `fn` of a row sets `picks` and changes its row's data on every call
- **THEN** the effect is slowed to one call per second and the console says so

#### Scenario: State read through an object
- **WHEN** a row's watched value reads a state, or a derived state, through an object's `pending()`, and one update changes that state and the row's data
- **THEN** `fn` of each row runs once, with the new value, and a later change of the data alone does not call it

#### Scenario: A value that stays nil
- **WHEN** a row's watched value is nil before and after one update that changes the row's data and a signal the expression reads
- **THEN** `fn` does not run

#### Scenario: A signal only peeked at
- **WHEN** the watched value peeks at a signal, captured by the row or not, and one update changes that signal and the row's data
- **THEN** `fn` does not run

#### Scenario: A call still awaited
- **WHEN** a row is bound anew while `fn` of its effect waits, and `picks` changes with the data or after it
- **THEN** `fn` is not called again until that call ends, then once with the latest value and the latest row, and never twice at the same time

#### Scenario: Two effects in one row
- **WHEN** a row has two effects and one update changes its data and the signal only one of them reads
- **THEN** only that effect's `fn` runs

#### Scenario: A text or an element before the effect
- **WHEN** a text, a reactive text or an element comes or goes before one or two effects of a keyed row, or before the element that holds one, in a row the server or the block rendered
- **THEN** each goes on: a change in the same update calls it once with the new value, an awaited call of it runs to its end with nothing called again, its timer fires and its stream stays open (`browser` `runtime.rowEffectPath.test.mjs`: the cases `A1`, `A3`, `two elements come before two calls`, `B nothing comes or goes`)

#### Scenario: Effects that change order or element
- **WHEN** two effects of a keyed row change order, bare or in their elements, keyed elements included, or one moves into another element
- **THEN** each goes on for itself (the cases `A8`, `an Effect moves into another element`, `B calls in keyed elements change order`)

#### Scenario: One of two reads a stream
- **WHEN** one of two calls of a component in a keyed row reads a stream, a text comes or goes before them or they change order, and their signal changes
- **THEN** the other one is called once, the stream stays open and holds back its own effect alone (`two calls of a component, one reading a stream: … the stream holds back that one alone`)

#### Scenario: A branch gives way to one with the same component
- **WHEN** a branch of a keyed row gives way to another that calls the same component, with a text before one of them or none, also where markup and captures are equal
- **THEN** the first effect stops and the other starts anew, not called for a change made in that update (the cases `A4`, `A5`, `a branch gives way to one with the same markup and captures: its Effect stops, the other's starts anew`)

#### Scenario: A call comes or goes beside another of its component
- **WHEN** a call of a component comes or goes before another call of it
- **THEN** the call that stays goes on for itself, and the new one starts anew (the cases `A6`)

#### Scenario: A call goes as another comes
- **WHEN** one call of a component leaves a keyed row as another of it enters
- **THEN** no effect goes on (the cases `A7`)

#### Scenario: Effects the template does not tell apart
- **WHEN** two effects of a keyed row share path and references, and then an element comes before them, a text does, or one of the two enters or leaves
- **THEN** behind the element each goes on for itself; behind the text none does; when one of the two enters or leaves, the one at the kept comment goes on from that comment's effect (`Effects that share their scopes and references are told apart by the kept comments`)

#### Scenario: Another call's comment
- **WHEN** an effect that shares its path with another takes the comment of an effect of a different call
- **THEN** it takes nothing from that one, which goes on for itself where its call now stands (`an Effect that shares its scopes takes nothing from another call, whose comment it has now`)

#### Scenario: The whole block rendered
- **WHEN** a render of the whole block puts a call before another of its component in a keyed row
- **THEN** the call that stays goes on for itself (`a render of the whole block tells the calls by their scopes too`)

#### Scenario: An effect away for a render
- **WHEN** an effect leaves a keyed row and comes back in a later render, its signal changed as it left or not, its awaited call still under way or not, with paths or without
- **THEN** it starts anew and the old call does not hold it back (`B an Effect that was away for a render starts anew`, `B an Effect whose signal changed as it left starts anew when it comes back`, `B an Effect that left during its awaited call is not held back by it when it comes back`)

#### Scenario: Back with a repeated key
- **WHEN** an effect leaves a keyed row and comes back as its list repeats the row's key
- **THEN** it goes on from nothing (`an Effect that left goes on for none once the row's key repeats`)

#### Scenario: A loop without keys inside a keyed row
- **WHEN** the first of two inner rows, each with a call of a component, is removed, or a text comes before the one inner row
- **THEN** the effect of the one left goes on from the removed one's, and behind the text it starts anew; with keyed inner rows each goes on for itself (`C a loop without keys inside the row: the kept comment tells`)

#### Scenario: Keyed elements in a loop named by its index
- **WHEN** the keyed elements of a loop inside a keyed row, whose rows are named by their index, lose the first one, give one to another, or get one first
- **THEN** an effect goes on only with its own element: the second's stays, the replacing one's starts anew (`keyed elements in a loop whose rows are named by their index: … an Effect goes with its element`)

#### Scenario: A branch in a row named by its index
- **WHEN** such a row gives its branch to another with the same component
- **THEN** no effect goes on (`a branch in a row named by its index gives way to another: none goes on`)

#### Scenario: An effect with known scopes beside one without
- **WHEN** an effect without scopes comes before the one the row had, at its comment
- **THEN** it takes that one over, and only it: the effect that was there starts anew (`an Effect with a path and one without never go on from one`)

#### Scenario: One without scopes leaves the others theirs
- **WHEN** a row holds an effect without scopes and two with them, and one of those leaves as a text comes
- **THEN** the one without and the one that stays each go on for itself (`an Effect without a path leaves those beside it theirs`)

#### Scenario: A change that flips a branch outside rows
- **WHEN** one update flips a branch outside rows to another with the same component, markup and captures, and changes the watched signal
- **THEN** the new effect at the kept comment calls its function once with the new value (`outside rows a branch gives way to one with the same markup and captures: it stops, and a change is handed over once`)

#### Scenario: A component value at one place
- **WHEN** a component value placed once becomes another one of the same component
- **THEN** the first one's effect goes on for it (`C a component value that becomes another one of its component, at one @v: the first one's Effect goes on`)

#### Scenario: A replaced row element
- **WHEN** a render gives a keyed row an element of another tag
- **THEN** its effects start anew (`C a row whose element is replaced starts its Effects anew`)

#### Scenario: A block generated before effects had paths
- **WHEN** a keyed row of such a block is bound anew with a text before its effect, or with another branch of the same component
- **THEN** the kept comment tells: behind the text the effect starts anew, and the other branch's goes on from the closed one's (`C a block generated before Effects had paths: the kept comment tells`)

#### Scenario: A server's row no render was paired with
- **WHEN** the block's first run failed, and the row the server rendered is bound anew, then rendered and bound anew again
- **THEN** the first binding goes by the kept comments, the later one by the calls (`C a server's row that no render was paired with: the kept comment tells, once`)

### Requirement: Only the expression is tracked
Signals read inside the effect's function SHALL NOT make the effect run
again; only the signals read by its expression SHALL. A signal the function
writes SHALL cause a call only when the expression reads it.

#### Scenario: Read inside the function
- **WHEN** `fn` reads `other.Get()` and `other` changes later
- **THEN** `fn` does not run because of that change

### Requirement: Effect calls do not overlap
While a call of an effect's function waits for the server, the same effect
SHALL NOT be called again. Changes during the wait SHALL collapse into one
more call with the latest value after the running call ends.

#### Scenario: Typing during a slow search
- **WHEN** `fn` waits for a procedure and `query` changes to `a`, `ab` and `abc` meanwhile
- **THEN** after the first call ends, `fn` runs once more, with `abc`, and never twice at the same time

### Requirement: Class toggles
`{ Class(static, name, cond, ...)... }` SHALL render the element's whole
`class` attribute: the static classes followed by each name whose condition
is true. In the browser each condition SHALL add or remove only its own
class name; other classes on the element, including ones added by other
code, SHALL stay.

#### Scenario: First render
- **WHEN** `<div { Class("card", "active", open.Get(), "wide", wide.Get())... }>` is rendered with `open` true and `wide` false
- **THEN** the element has `class="card active"`

#### Scenario: Toggle keeps other classes
- **WHEN** a script adds the class `seen` to that element and `open` becomes false
- **THEN** the element's classes are `card` and `seen`

### Requirement: Style toggles
`{ Style(static, property, value, ...)... }` SHALL render the element's whole
`style` attribute: the static declarations followed by each property with
its value, passed through templ's style sanitizing. In the browser a change
SHALL set only its own property; other properties SHALL stay.

#### Scenario: Width follows a signal
- **WHEN** `<div { Style("color: red", "width", Format(pct.Get()) + "%")... }>` is rendered with `pct` holding `30` and `pct` becomes `40`
- **THEN** the element is first `30%` and then `40%` wide and stays red

#### Scenario: Unsafe value on the server
- **WHEN** the value of a style property is `expression(alert(1))` at render time
- **THEN** the server does not write that value into the `style` attribute

### Requirement: Reactive style values are simple values
A reactive style value SHALL be applied only when it is empty or consists of
letters, digits, space and the characters `. % # + _ -`, with at most 200
characters. Any other value SHALL NOT be written: the server SHALL leave the
property out, the browser SHALL leave the style as it was, and both SHALL
report the refusal without the value.

#### Scenario: Simple value
- **WHEN** a reactive style value becomes `40%`
- **THEN** the property is set to `40%`

#### Scenario: Function on the server
- **WHEN** the value of a reactive `background` property is `url(x.png)` at render time
- **THEN** the rendered `style` attribute holds no `background` property and the report does not contain `url(x.png)`

#### Scenario: Function in the browser
- **WHEN** a reactive `color` property changes from `red` to `rgb(1,2,3)`
- **THEN** the element stays red and the console report does not contain `rgb(1,2,3)`

#### Scenario: Too long
- **WHEN** a reactive style value has 201 characters
- **THEN** it is not written

### Requirement: Style property names
A property name given to `Style` SHALL consist of lower-case letters, digits
and hyphens, starting with a letter, or SHALL be a custom property: two
hyphens followed by one or more ASCII letters of either case, digits, hyphens
and underscores. A custom property's name SHALL be written and set with its
case kept. Any other name SHALL be refused and the render SHALL fail. The Go
render, the generator and the browser SHALL follow one table of names
(`browser/testdata/names.json`, `styleProperties`).

#### Scenario: Custom property
- **WHEN** a template uses `Style("", "--accent", c.Get())`
- **THEN** the page renders and the property follows the signal

#### Scenario: Digit in a custom property
- **WHEN** a template uses `Style("", "--accent-2", c.Get())`
- **THEN** the page renders and the property follows the signal

#### Scenario: Case of a custom property
- **WHEN** a template uses `Style("", "--cardId", a.Get(), "--cardid", b.Get())`
- **THEN** the page renders both properties with their names as given, and each follows its own signal (`rx` `TestStyleInjection`; `browser/test/runtime.safety.test.mjs` "custom properties keep their case: --cardId and --cardid are two")

#### Scenario: The server and the browser agree on the case
- **WHEN** a block writes `Style("--Base: 1px", "--cardId", v.Get(), "--cardid", b)` and renders again after `v` changes
- **THEN** the browser's render equals the server's, each property with its own value (`internal/coherence/blocks` `TestSiblingSteps`, case `CustomProps`)

#### Scenario: Names a custom property refuses
- **WHEN** a name is `--`, `--a b`, `--a:b`, `--a;`, `--a"`, `--a'`, `--é`, `--a(b)` or `--a\62`
- **THEN** the render fails and the browser refuses the name (`internal/render` `TestSharedNames`; `rx` `TestStyleInjection`; `browser/test/runtime.safety.test.mjs` "style property names are checked when bound")

#### Scenario: Camel case
- **WHEN** a template uses `Style("", "backgroundColor", c.Get())`
- **THEN** the render fails (`internal/templgen` `TestErrors`, case `toggles`)

### Requirement: Static parts are constant template text
The static part of `Class` and of `Style` SHALL be a constant; a value
computed at run time SHALL be rejected at generation. The static part of
`Style` MAY contain `(`, `)` and `,`, but SHALL be rejected when it contains
`url(` or a backslash, or when the parentheses of a value do not balance;
the runtime SHALL leave a style text with such a value unparsed.

#### Scenario: Static part from a variable
- **WHEN** a template writes `Style(base, "width", w.Get())` with `base` a variable
- **THEN** generation fails with an error at the call

#### Scenario: Function in the static part
- **WHEN** a template writes `Style("color: rgb(0, 0, 0)", "width", w.Get())`
- **THEN** generation succeeds

#### Scenario: URL in the static part
- **WHEN** a template writes `Style("background: url(x.png)", "width", w.Get())`
- **THEN** generation fails with an error at the call

#### Scenario: Unbalanced parentheses in the static part
- **WHEN** a template writes `Style("width: calc(1px; color: red)", "height", h.Get())`
- **THEN** generation fails with an error at the call, and the runtime does not apply `width:calc(1px;color:red);`

### Requirement: Class names
A class name in `Class`, static or toggled, SHALL consist of one or more
printable ASCII characters (`0x21` to `0x7E`) other than `"`, `'`, `` ` ``,
`\` and `<`; it MAY start with a digit. White space, control characters
and non-ASCII characters SHALL be refused. The generator, the server and
the browser SHALL apply the same rule, pinned by one shared table. A toggled
name that also appears in the static part SHALL be an error.

#### Scenario: Utility class
- **WHEN** a template writes `Class("card", "md:w-1/2", wide.Get())`
- **THEN** the page renders and the class follows the signal

#### Scenario: Tailwind variants and arbitrary values
- **WHEN** a template toggles each of `2xl:flex`, `data-[state=open]:block`, `bg-[#fff]`, `w-[calc(100%-1rem)]`, `!p-4`, `*:p-2`, `@md:flex` and `[&>p]:mt-2`
- **THEN** the page renders and each class follows its signal in the browser

#### Scenario: Name starting with a digit
- **WHEN** a template toggles the class `9lives`
- **THEN** the page renders and the class follows the signal

#### Scenario: Refused characters
- **WHEN** a template toggles a class name holding a space, a tab, `"`, `'`, `` ` ``, `\`, `<` or `é`
- **THEN** the toggle is refused with an error

#### Scenario: Every added character survives the marker
- **WHEN** a toggle of a name holding any one of `! # $ & ( ) * + , ; = > ? @ ^ { | } ~` is rendered and bound
- **THEN** the browser reads the same name from the marker and toggles exactly that class

#### Scenario: Toggle repeats a static class
- **WHEN** a template writes `Class("card active", "active", on.Get())`
- **THEN** the toggle is refused with an error

### Requirement: No reactive style attribute
A reactive attribute named `style` SHALL be refused, at generation for a
constant name and at render otherwise. Reactive styles SHALL go through
`Style` only.

#### Scenario: Style through Attr
- **WHEN** a template writes `<div { Attr("style", s.Get())... }>`
- **THEN** generation fails with an error at the marker

### Requirement: Bind takes scalar signals
`Bind` SHALL accept a signal holding a `string`, `bool`, `int` or `float64`
only. A signal of any other type SHALL be refused, at generation where the
type is known and at render at the latest.

#### Scenario: Signal of a slice
- **WHEN** a template writes `<input { Bind(tags)... }/>` with `tags` a `Signal[[]string]`
- **THEN** the page is never served with that binding: generation or the render fails

### Requirement: Derived value written once per payload
In a render without a signal table, a derived value that the captures of one
binding reach several times SHALL be written in full once in that binding's
payload and referred to by its identity afterwards. The browser SHALL create
one computation for it.

#### Scenario: Derived value captured twice
- **WHEN** a reactive text reads `total.Get()` and `double.Get()`, where `double` is derived from `total`
- **THEN** the binding's payload defines `total` once and refers to it the second time, and the browser computes `total` once per change

### Requirement: Text field binding
`{ Bind(signal)... }` on an `input` of a text type or a `textarea`, with a
`Signal[string]`, SHALL write what the user types to the signal and show
later changes of the signal in the field. On an `input` the server SHALL
write the signal's value as the field's value.

#### Scenario: Typing
- **WHEN** a bound text input and `@Text(name.Get())` are on a page and the user types `Ana`
- **THEN** the text shows `Ana`

#### Scenario: Signal set by a handler
- **WHEN** a handler sets the signal of a bound `textarea` to `hello`
- **THEN** the `textarea` shows `hello`

#### Scenario: Signal updates a text input
- **WHEN** a handler sets the signal of a bound text input to `Bo`
- **THEN** the input shows `Bo`

### Requirement: Checkbox binding
`{ Bind(signal)... }` on a checkbox, with a `Signal[bool]`, SHALL check the
box when the signal is true, write the box's state to the signal when the
user toggles it, and follow later changes of the signal.

#### Scenario: User toggles
- **WHEN** a bound checkbox is unchecked and the user clicks it
- **THEN** the signal holds `true`

#### Scenario: Handler sets the signal
- **WHEN** a handler sets the signal to `false`
- **THEN** the box is unchecked

### Requirement: Number binding
`{ Bind(signal)... }` on a `number` or `range` input, with a `Signal[int]` or
`Signal[float64]`, SHALL show the signal's text form and write the field's
value to the signal when it parses as the signal's type. Text that does not
parse SHALL leave the signal unchanged. With a `Signal[string]` the signal
SHALL hold the field's value as the browser reports it, `""` while the text
is not a number, and the field SHALL show the signal's text.

#### Scenario: Valid number
- **WHEN** a number input is bound to a `Signal[int]` and the user enters `42`
- **THEN** the signal holds `42`

#### Scenario: Invalid number text
- **WHEN** a number input is bound to a `Signal[int]` holding `42` and the field's value becomes `4.5` or empty
- **THEN** the signal still holds `42`

#### Scenario: Range moved
- **WHEN** a range input is bound to a `Signal[float64]` and the user moves it to `0.25`
- **THEN** the signal holds `0.25`

#### Scenario: Signal set by a handler
- **WHEN** a handler sets a bound `Signal[float64]` to `1.5`
- **THEN** the field shows `1.5`

#### Scenario: Number text in a string signal
- **WHEN** a number input is bound to a `Signal[string]` and the user enters `1e3`
- **THEN** the signal holds `1e3`, and once the field's value becomes empty because its text is no number, the signal holds `""`

### Requirement: Select binding
`{ Bind(signal)... }` on a `select`, with a `Signal[string]`, SHALL write the
chosen option's value to the signal when the user chooses, and select the
option whose value equals the signal when the signal changes.

#### Scenario: User chooses
- **WHEN** the user chooses the option with value `b`
- **THEN** the signal holds `b`

#### Scenario: Handler sets the signal
- **WHEN** a handler sets the signal to `c`
- **THEN** the option with value `c` is selected

### Requirement: Radio group binding
`{ BindGroup(signal, value)... }` on a radio button SHALL check the button
when the signal equals `value` and SHALL set the signal to `value` when the
user selects the button. When the signal changes, exactly the buttons of the
group whose value equals it SHALL be checked.

#### Scenario: User selects
- **WHEN** three radio buttons are bound with values `s`, `m` and `l` and the user selects `m`
- **THEN** the signal holds `m`

#### Scenario: Handler sets the signal
- **WHEN** a handler sets the signal to `l`
- **THEN** the button `l` is checked and `s` and `m` are not

### Requirement: Initial content of text areas and selects
The signal SHALL be the source of truth for every field bound with `Bind`,
`BindAt` or `BindField`. A `<select>` so bound SHALL mark its first option
whose value equals the bound value `selected`, on the server and in a
browser render alike, byte for byte, so the first paint and a page without
JavaScript show it. A value that no option holds SHALL mark no option on either side. As the
page starts, and while the value is the same, also when a render binds the
select anew or a one-way value is computed again, an option the browser
restored or the visitor chose SHALL stay where no option holds the value, and
the signal SHALL stay as it is; a mark the server or a shard's answer wrote for
another value of the signal SHALL NOT show, neither as the page starts, nor
in a `select` the page keeps, nor in one an answer inserts.
When the signal of a single `select`, bound two-way or by `value={ … }`,
takes a value no option holds after the start, the `select` SHALL show what the
server's page shows for it, also in place of the visitor's choice: the last
option its author marked `selected`, else the first enabled one (an option of a
disabled `optgroup` is not enabled, a hidden one is), and in a list box (`size`
above 1) without such a mark none; the signal SHALL keep its value.
In a `select` bound two-way, a mark on an option whose value the signal
held when the `select` itself was last rendered SHALL count as the binding's,
not the author's; a block or a shard rendered again inside the `select` SHALL
NOT count as such a render.
An option that shows the signal's value, whether the binding or a render wrote
it, the browser restored it or the visitor chose it, SHALL NOT count as the
visitor's choice: where a render gives it another value in place and no option
holds the signal's value, the `select` SHALL show what the server's page shows.
While no option holds the value, a `select` without a choice of the
visitor's SHALL follow its options as they change, and the option of the
signal's value SHALL show as it arrives.
A `select` bound by `value={ … }` alone SHALL follow them too
(`browser-runtime`, "Form field bindings start from the signal"). A bound `<textarea>` whose template
leaves it empty, or white space only, SHALL get the bound value as its
content, as text, on both sides; content the author writes SHALL stay, written
with one line feed in front, on both sides, so that a line break the content
starts with survives (the same holds for a `<textarea>` with a form's `Field`:
`forms`); a `<textarea>` with neither is plain templ and untouched. A bound
value that starts with a line break (`\n` or `\r`) SHALL be written with one
more line feed in front, alike on the server and in the browser, because HTML
drops the first line break after `<textarea>`, so that the textarea holds the
value whole and a submission sends it again as it was. A block that holds such a
`<textarea>` and renders again SHALL leave what the visitor typed in the
textarea it keeps in place, and the line feed written in front SHALL never be
part of a value the textarea shows, before or after the block renders again.
`<select multiple>` SHALL stay unbound.

#### Scenario: Without JavaScript
- **WHEN** a page renders a select bound to a signal holding `b`, with the options `a`, `b` and `c`, and an empty `<textarea>` bound to a signal holding `a < b`, and is loaded with JavaScript disabled
- **THEN** the option `b` is selected and the text area shows `a < b`, escaped (`rx/ref` `TestOptionValueRefMarksTheFirstMatch`, `TestBoundTextRef`)

#### Scenario: Same bytes in the browser
- **WHEN** a block renders bound selects and text areas, with a value some option holds once or twice, a value none holds, values with spaces and hostile texts, in the browser and on the server
- **THEN** both write the same bytes (`internal/coherence/blocks` `TestBlocksCoherence`, case `BoundSelects`; `browser` `boundSelect.test.mjs`)

#### Scenario: Fields of a struct and of a row
- **WHEN** a select is bound with `BindField` to a field of a struct, or with `BindAt` to a field of a keyed row, also in a generic component
- **THEN** it marks its option as one bound with `Bind` does (`internal/templgen` `TestGolden` case `boundselect`; `rx/ref` `TestBoundTextRef`; `internal/coherence/blocks` `TestBlocksCoherence`)

#### Scenario: No option holds the value
- **WHEN** a bound select's value is held by none of its options
- **THEN** no option is marked on the server or in the browser, and as the page starts the select and the signal stay as they are (`rx/ref` `TestOptionValueRefMarksTheFirstMatch`; `browser` `boundSelect.test.mjs`, "as the page starts, a select whose options hold none of the value is left alone")

#### Scenario: Signal wins at start
- **WHEN** a select is bound to a signal holding `sky blue` and one of its options, with no `value`, has the text ` sky\n blue `, and the runtime starts
- **THEN** the runtime writes the select's value once, so the select shows that option (`browser` `boundSelect.test.mjs`, "as the page starts, a select whose options hold none of the value is left alone")

#### Scenario: Written after the start
- **WHEN** the runtime has started and the signal of a select bound to `a` becomes `z`, which no option holds, the server having marked the option of `a` and the author none or the option of `b`
- **THEN** the select shows `a`, or `b` where the author marked it, and the signal keeps `z` (`browser` `boundSelect.test.mjs`, "after the start a value no option holds shows the server's option, and the signal keeps it"; `browser` `boundSelect.test.mjs`, "the mark on the option of the value the server rendered is no author's")

#### Scenario: Text area content
- **WHEN** a template writes `<textarea { Bind(note)... }></textarea>`, one with only white space between its tags, and one whose content is `{ note.Get() }`
- **THEN** the first two get the bound value as their content and the third keeps its own (`rx/ref` `TestBoundTextRef`; `browser` `boundSelect.test.mjs`, "a bound textarea's content is the value of its binding"; `internal/templgen` `TestGolden` case `boundselect`)

#### Scenario: A bound text area with content of its own
- **WHEN** a template writes `<textarea { Bind(note)... }>{ initialNote }</textarea>` or `<textarea { BindAt(rows, key, "Note")... }>{ initialNote }</textarea>` with `initialNote` `\nfirst`, and a plain `<textarea>` with content
- **THEN** each bound one is written with one line feed before its content, as `>\n` in the server's code and in the view's, so its content is `\nfirst` whole, and the plain one is untouched (`internal/templgen` `TestGolden`, the cases `boundselect`, `bindat`, `bindfield` and `formfields`; `browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `textareas rendered by the server and by the view`)

#### Scenario: A value that starts with a line break
- **WHEN** a bound empty `<textarea>` holds `\nfoo`, `\r\nfoo`, `\n\n`, `\rx`, `a\n` and `""`
- **THEN** its content is `\n\nfoo`, `\n\r\nfoo`, `\n\n\n`, `\n\rx`, `a\n` and `""`, the server's `BoundTextRef` and the browser's `boundText` alike (`rx/ref` `TestBoundTextRefKeepsTheFirstLineBreak`; `browser/test/boundSelect.test.mjs`: `a textarea's content that starts with a line break gets one \n in front, as BoundTextRef writes it`)

#### Scenario: A select with multiple
- **WHEN** a template writes `<select multiple { Bind(color)... }>` with an option that has `selected`
- **THEN** the select is left as written (`internal/templgen` `TestGolden` case `boundselect`)

#### Scenario: Kept in step after start
- **WHEN** the runtime has started on that page and the user chooses the option `c`
- **THEN** the select's signal holds `c` (`browser` `runtime.model.script.test.mjs`)

#### Scenario: A bound text area morphed in place
- **WHEN** a block of two text areas with content of their own renders, the visitor types into the first, and the block renders again from the markup written before the leading line feed existed and from the markup written now, for content `plain` and for content that starts with a line break
- **THEN** both markups give the same values for `plain` (`plain` and `plain`, then the typed text and `plain again`, the same elements kept), and for content that starts with a line break the markup now written shows the content whole (`\nlead`) and keeps the typed text (`typed`) beside the new content `\nnext` (`browser/test/textareaFeed.test.mjs`: `a textarea's content that starts with no line break: the same before and after`, `a textarea's content that starts with a line break keeps it; typed text stays`)

#### Scenario: A block rendered again in Chrome
- **WHEN** the page `/choose` has two bound textareas whose content starts with a line break, the visitor types `typed` into the first and the block renders again twice
- **THEN** the first holds `typed`, the second `\nlead`, whole (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `a block rendered again keeps its textareas' text`)

### Requirement: Pending state of a procedure
`p.Pending()` SHALL be `false` on the server. In the browser it SHALL be
`true` while at least one call of `p` from the page is under way and `false`
otherwise, and expressions that read it SHALL update when it changes.

#### Scenario: Button disabled while saving
- **WHEN** `<button { Attr("disabled", save.Pending())... }>` starts a call of `save`
- **THEN** the button is disabled until the result arrives and enabled afterwards

#### Scenario: Server render
- **WHEN** the page is rendered
- **THEN** the button has no `disabled` attribute

#### Scenario: Two calls at once
- **WHEN** two calls of `save` are under way and the first one ends
- **THEN** `save.Pending()` stays `true` until the second one ends

### Requirement: Failure state of a procedure
`p.Failed()` SHALL be the empty string on the server. In the browser it SHALL
hold a short non-empty text for the most recent call of `p` that ended in
failure, and SHALL become empty when a call of `p` succeeds. Starting a call
SHALL NOT clear it, so the message stays visible during a retry. It SHALL
never contain the server's panic text.

#### Scenario: Failure shown
- **WHEN** a call of `save` fails and the page shows `@Text(save.Failed())`
- **THEN** the text is not empty

#### Scenario: Panic text not shown
- **WHEN** the server function of `save` panics with the message `db password wrong`
- **THEN** `save.Failed()` is a short text that does not contain `db password wrong`

#### Scenario: Kept during a retry
- **WHEN** the visitor then starts another call of `save` and it is still under way
- **THEN** the text still shows the failure

#### Scenario: Failure cleared by a success
- **WHEN** that call succeeds
- **THEN** the text is empty

### Requirement: Derived value that reads no state
A `Derived` whose expression reads no signal, derived value or procedure
state SHALL be reported as a warning at the expression and SHALL stay a
constant on the page. A read with `Peek` is no read of state here, as it
subscribes nothing, and the warning of a `Derived` that reads state only through
`Peek` SHALL say so: `this derived value reads state only through Peek, which
it does not follow, so it never changes; its value is computed once, as a
plain {{ x := expr }} computes it`. Generation SHALL NOT fail.

#### Scenario: Constant derived value
- **WHEN** a template writes `{{ fixed := Derived(ctx, start * 2) }}` with `start` a parameter
- **THEN** generation succeeds with a warning that the derived value never changes, and the page carries it as a constant

#### Scenario: A derived value that only peeks
- **WHEN** a template writes `{{ d4 := Derived(ctx, p4.Peek()*2) }}` with `p4` a `Query` signal
- **THEN** generation succeeds with the warning `this derived value reads state only through Peek, which it does not follow, so it never changes; its value is computed once, as a plain {{ x := expr }} computes it` at the expression, and `p4` is no render key (`internal/templgen` `TestRenderKeys`, `testdata/renderkeys/renderkeys.golden`, `testdata/renderkeys/peek.templ`: `Peeked`)

### Requirement: Effect function and watched value
The function given to `Effect` SHALL be a function literal, and its watched
value SHALL read state. A function that is not a literal, and a watched
value that reads no state, SHALL be errors at the template position, the
second because such an effect can never run.

#### Scenario: Function that is not a literal
- **WHEN** a template writes `@Effect(n.Get(), apply)` with `apply` a declared function
- **THEN** generation fails at `apply`, saying the function has to be a function literal

#### Scenario: Value reads no state
- **WHEN** a template writes `@Effect(start, func(v int) { n.Set(v) })` with `start` a parameter
- **THEN** generation fails at `start`, saying the effect can never run

### Requirement: Effect only where markup is allowed
An `Effect` renders a comment, so it SHALL be an error where only text is
allowed: inside `textarea`, `title`, `script` and `style`, and directly inside
the table and select elements where reactive text is refused.

#### Scenario: Effect in a textarea
- **WHEN** a template writes `<textarea>@Effect(n.Get(), func(v int) { n.Set(v) })</textarea>`
- **THEN** generation fails at the effect, saying it cannot stand inside `<textarea>`

### Requirement: Plain class and style that read state
A plain `class={ ... }` or `style={ ... }` attribute whose expression reads
state renders once on the server and does not follow the state. Generation
SHALL report a warning at the attribute and SHALL NOT fail.

#### Scenario: Class that reads a signal
- **WHEN** a template writes `<p class={ If(on.Get(), "a", "b") }>`
- **THEN** generation succeeds with a warning at the attribute that class does not follow state

### Requirement: Derived values and procedure state count as state
Every check of the generator that depends on whether an expression reads
state SHALL treat a read of a derived value, or of the `Pending` or `Failed`
of a procedure or a shard, like a read of a signal: a plain `if`, `for` or
`switch` that reads state becomes a block the browser renders again, the
warnings for `class` or `style` that read state, and the failures for an
expression that cannot be translated.

#### Scenario: Plain if over a derived value
- **WHEN** a template writes `if total.Get() > 10 { ... }` with `total` a derived value
- **THEN** the condition is a block, as for a signal, and follows `total` in the browser

#### Scenario: Untranslatable expression over procedure state
- **WHEN** a template writes `{ strings.ToUpper(save.Failed()) }`
- **THEN** generation fails at the call, as it would for a signal

#### Scenario: Plain if over shard state
- **WHEN** a page writes `if results.Pending() { ... }`
- **THEN** the condition is a block, as for a signal

### Requirement: Values of another render are refused
`Bind`, `BindAt`, `BindField` and `BindGroup` SHALL refuse a signal that
belongs to another render, and a derived value SHALL refuse to capture a
signal of another render. The refusal SHALL be an error naming the call.

#### Scenario: Signal kept from an earlier request
- **WHEN** a component calls `Bind(s)` with `s` created in an earlier request and stored in a package variable
- **THEN** the render fails with an error naming `Bind`

#### Scenario: Keyed binding of a signal kept from an earlier request
- **WHEN** a component calls `BindAt(rows, 1, "Price")` with `rows` created in an earlier request and stored in a package variable
- **THEN** the render fails with an error naming `BindAt`

#### Scenario: Field binding of a signal kept from an earlier request
- **WHEN** a component calls `BindField(car, "Model")` with `car` created in an earlier request and stored in a package variable
- **THEN** the render fails with an error naming `BindField`

#### Scenario: Derived value over a foreign signal
- **WHEN** `Derived(ctx, other.Get() + 1)` captures a signal of another render
- **THEN** the render fails with an error naming `Derived`

### Requirement: An effect reached through a component
An `Effect` reached through a component that is placed where only text is
allowed (inside `textarea`, `title`, `script` or `style`) SHALL write nothing,
since generation cannot see the placement.

#### Scenario: Component in a textarea
- **WHEN** a component whose body is an `Effect` is placed inside a `<textarea>`
- **THEN** the textarea's content holds no comment

### Requirement: Class and Style are direct spreads
`Class` and `Style` SHALL be accepted only as a direct spread on an element.
Any other use SHALL be an error at the call. `class` SHALL be refused as the
name of a reactive attribute, since `Class` renders the whole attribute.

#### Scenario: Class outside a spread
- **WHEN** a template writes `{{ c := Class("card", "on", a.Get()) }}`
- **THEN** generation fails at the call, saying `Class` is a spread on an element

#### Scenario: Attr named class
- **WHEN** a template writes `<p { Attr("class", c.Get())... }>`
- **THEN** generation fails at the marker, pointing to `Class`

### Requirement: The effect's value is evaluated once on the server
The watched expression of an `Effect` SHALL be evaluated once at render, and
a failure there SHALL fail the render, like any reactive text. It stays part
of the compiled program, so a name or import used only there stays used. The
effect's function SHALL never run on the server.

#### Scenario: Import used only in the watched value
- **WHEN** an imported package is used only inside the first argument of an `Effect`
- **THEN** the generated file builds without an unused import error

#### Scenario: Watched value fails
- **WHEN** the watched expression divides by zero at render
- **THEN** the render fails, as it does for a reactive text

### Requirement: State reached through any expression
State reached through any expression SHALL count as reading state for every
check of the generator: a method that returns a signal, and an element of a
slice of signals, as much as a plain variable.

#### Scenario: Signal from a method
- **WHEN** a template writes `if cart.Total().Get() > 10 { ... }` with `Total` a method that returns a signal
- **THEN** the condition reads state, as for a plain signal, and is a block when its header and body translate

#### Scenario: Element of a slice of signals
- **WHEN** a template writes `{ rows[i].Get() }` with `rows` a slice of signals
- **THEN** the expression is reactive and is translated or rejected like any reactive text

### Requirement: Class and Style spread alone
On an element with `Class` or `Style`, a spread whose attribute names the
generator sees, a `templ.Attributes` literal, SHALL be an error at the spread
when one of its names is `class` beside `Class` or `style` beside `Style`,
compared case-insensitively. The framework's own forms and a literal without
such a name SHALL be accepted. Any other spread SHALL be accepted and checked
at render.

#### Scenario: Foreign spread beside Class
- **WHEN** a template writes `<p { Class("a", "b", on.Get())... } { attrs... }>` with `attrs` a `templ.Attributes` parameter
- **THEN** generation succeeds, and the render checks the names of `attrs`

#### Scenario: Literal with class beside Class
- **WHEN** a template writes `<p { Class("a", "b", on.Get())... } { templ.Attributes{"Class": "x"}... }>`
- **THEN** generation fails at the second spread, pointing to the static part of `Class`

### Requirement: Marker calls outside templates
A marker call in Go code outside a template SHALL fail the render with a
message that the call has to stand in a template. Only `Bind` and
`BindGroup` have forms for Go helpers: `ref.BindRef(ctx, s)` and
`ref.BindGroupRef(ctx, s, value)`, and `ref.BindContentRef` for a `textarea`,
a `select`, an `input` that writes its own `value` and a checkbox that writes
its own `checked`, in package `github.com/yspoof/templstack/rx/ref`.

#### Scenario: Text in a plain Go function
- **WHEN** a `.go` file calls `rx.Text(count.Get())` as a plain Go expression
- **THEN** the render fails, and the error says that the call has to stand in a template

#### Scenario: Bind in a Go helper
- **WHEN** a Go helper returns `ref.BindRef(ctx, name)` for a spread on an input
- **THEN** the input is bound like one written with `Bind`

#### Scenario: Bind in a Go helper for a select
- **WHEN** a Go helper returns `ref.BindContentRef(ctx, status)` for a spread on a `select`
- **THEN** the `select` is bound like one written with `Bind`, without a `value` attribute

### Requirement: A render runs on one goroutine
A render SHALL run on one goroutine; a component SHALL NOT render parts of
one page concurrently.

#### Scenario: Parts rendered together
- **WHEN** a component starts a goroutine that renders part of the page with the page's context
- **THEN** that use is outside the supported rules and the framework does not guarantee identities or the token

### Requirement: Integer number fields
A number field bound to a `Signal[int]` SHALL refuse the text `1e3`, text
with surrounding spaces, and values beyond 64 bits, and keep the signal's old
value.

#### Scenario: Exponent text
- **WHEN** the visitor enters `1e3` in an integer field holding `42`
- **THEN** the signal still holds `42`

#### Scenario: Beyond 64 bits
- **WHEN** the visitor enters `9223372036854775808`
- **THEN** the signal keeps its old value

### Requirement: Float number fields
A number field bound to a `Signal[float64]` SHALL refuse `Infinity` and `NaN`
and keep the old value.

#### Scenario: Infinity
- **WHEN** the visitor enters `Infinity` in a float field holding `1.5`
- **THEN** the signal still holds `1.5`

### Requirement: A focused number field keeps the visitor's text
While a number field has focus, the runtime SHALL NOT rewrite text that
already means the signal's value.

#### Scenario: Trailing zero
- **WHEN** the visitor types `1.50` in a focused float field
- **THEN** the field keeps `1.50` while the signal holds `1.5`

### Requirement: Checkbox writes on change
A bound checkbox SHALL write its state to the signal on the `change` event.

#### Scenario: Toggle
- **WHEN** the visitor clicks a bound checkbox
- **THEN** the signal is written when `change` fires

### Requirement: Unsupported binding pairs are skipped
A binding of a signal type to an element that has no form for it (a multiple
`select`, a file input, a radio group with a signal that is not a string)
SHALL be skipped and reported in the console.

#### Scenario: Multiple select
- **WHEN** `Bind` is used on a `select` with the `multiple` attribute
- **THEN** the binding is skipped and the console holds a report

### Requirement: Empty style value
A style value of the empty string SHALL remove the property and set again
the static declarations of that property or its shorthand, so the element
shows what the server renders for the same state.

#### Scenario: Value becomes empty
- **WHEN** a reactive `width` changes from `40%` to the empty string
- **THEN** the element has no `width` property of its own

#### Scenario: Static value comes back
- **WHEN** `Style("color: red", "color", c.Get())` has `c` change from `blue` to the empty string
- **THEN** the element is red

### Requirement: Toggles trust the server at start
Class and style toggles SHALL NOT rewrite what the server wrote on their
first run. An element with a `Style` marker whose style object is empty at
bind SHALL get the declarations of its attribute, when in the server's form,
through the style object before any of its style toggles applies.

#### Scenario: First run
- **WHEN** the runtime starts on a page with a class toggle
- **THEN** the element's `class` attribute is unchanged until a signal changes

#### Scenario: Style attribute not applied
- **WHEN** the page's policy blocked the `style` attribute of an element with a style toggle of `left` `40px`
- **THEN** the element's `left` is `40px` once the page is bound

#### Scenario: First run reads a stored value
- **WHEN** the policy blocked `display:grid;width:10px;` and the `width` toggle reads a stored `30px`
- **THEN** the element is a grid `30px` wide once the page is bound

### Requirement: Effect whose start value could not be computed
An effect whose watched value could not be computed at start SHALL run its
function on the first value that computes.

#### Scenario: Value fails then works
- **WHEN** the watched expression throws at start and computes `5` after a change
- **THEN** the effect's function runs once with `5`

### Requirement: Failure texts
`p.Failed()` SHALL be one of `status N` (N the HTTP status), `network`,
`timeout` (no answer within the call's time limit, capability `browser-runtime`,
requirement "A call past its time limit fails with timeout"),
`malformed response`, `stale page` (a page of another build, as "No reload
loop" of `browser-runtime` says) or `visitor changed` (an act of another
visitor's page, capability `browser-runtime`, "A refused act fails as visitor
changed").

#### Scenario: Server answers 500
- **WHEN** a call of `save` is answered with status 500
- **THEN** `save.Failed()` is `status 500`

#### Scenario: Network failure
- **WHEN** the request cannot be sent
- **THEN** `save.Failed()` is `network`

#### Scenario: No answer within the limit
- **WHEN** a call of `app.save` has no answer for 30 seconds
- **THEN** `Failed()` reads `timeout` (`browser` `procedure.limit.test.mjs`: `a call without an answer fails with timeout once its limit passes, and its handler stops at the call`)

#### Scenario: Another visitor's page
- **WHEN** a call of `save` is refused because the page is of another visitor
- **THEN** `save.Failed()` is `visitor changed` (`browser` `visitor.test.mjs`: `a refused call fails as visitor changed, and nothing else happens`)

### Requirement: Event in window and document handlers
Inside a window or document handler, `e.Key()` SHALL return the key of a
keyboard event, as for elements. The methods that read the element a
handler is on, `e.Value()`, `e.Checked()`, `e.Open()` and the scroll and
size methods, have no element there: they SHALL be an error at generation
inside a wrapper, with a message that says so. The runtime SHALL give them
`""`, `false` and `0` for such a handler.

#### Scenario: Key of a window keydown
- **WHEN** `{ on.Window(on.KeyDown(func(e Event) { last.Set(e.Key()) }))... }` receives the key `k`
- **THEN** `last` holds `k`

#### Scenario: Value in a window handler
- **WHEN** a template writes `{ on.Window(on.KeyUp(func(e Event) { text.Set(e.Value()) }))... }`
- **THEN** generation fails at `e.Value()`, saying a window or document handler has no element to read

#### Scenario: Scroll position in a window handler
- **WHEN** a template writes `{ on.Window(on.Scroll(func(e Event) { y.Set(e.ScrollTop()) }))... }`
- **THEN** generation fails at `e.ScrollTop()`, saying a window or document handler has no element to read

### Requirement: Dispatching an event from a handler
`Dispatch(name)` and `Dispatch(name, detail)` of package `rx` in an event
handler SHALL dispatch a custom event that bubbles from the element the
handler is on, or from the window or the document for a handler bound with
`on.Window` or `on.Document`. Its detail SHALL be the value given, at most
one: a text as it is, any other value as plain data ("A structured detail is
dispatched as plain data"), and the empty string when none. Listeners SHALL
have run when the handler's next statement runs. A handler's run belongs to the page: when an update (a live shard, a
block) removed the element from the document while the handler awaited, the
event SHALL be dispatched from the first node of the path the element had when
the handler started (its nearest ancestor) that is still in the document, else
from the document, so that the ancestors and the page's scripts hear it and a
listener inside the new content at the same position does not. An element
still in the document, moved elsewhere included, SHALL dispatch from itself,
and a handler bound with `on.Window` from the window. On the server `Dispatch`
SHALL panic with a message naming it.

#### Scenario: Event to a parent
- **WHEN** a button's handler runs `Dispatch("todo:saved", "7")` and its list element binds `on.Event("todo:saved", fn)`
- **THEN** the list's handler runs before the button's handler continues, and reads `7` from `e.Detail()`

#### Scenario: An element replaced while the handler awaited
- **WHEN** a button's click handler awaits, a live swap replaces the list row that holds the button with new content whose elements listen for the same event, and the handler then runs `Dispatch("app:copied", "row 1")`
- **THEN** the event is dispatched from the list that held the row: the list, `main`, `body` and the document hear it `row 1` and the `on.Event` handler of `main` runs, and no element of the new row does (`browser/test/dispatch.replaced.test.mjs`: `an element replaced during the await: its nearest connected ancestor dispatches, and the document hears it`)

#### Scenario: An element still in the document
- **WHEN** the same handler runs `Dispatch` with its button still in the document
- **THEN** the event starts at the button and bubbles through `li`, `ul`, `main`, `body` and the document (`browser/test/dispatch.replaced.test.mjs`: `an element still connected dispatches itself`)

#### Scenario: An element moved while the handler awaited
- **WHEN** the button is moved into `main` while the handler awaits
- **THEN** the event starts at the button in its new place and bubbles through `main`, `body` and the document (`browser/test/dispatch.replaced.test.mjs`: `an element moved elsewhere in the document dispatches from its new place`)

#### Scenario: The whole chain replaced
- **WHEN** the `body` that held the button is replaced while the handler awaits
- **THEN** the document alone hears the event (`browser/test/dispatch.replaced.test.mjs`: `the whole chain up to body replaced: the document dispatches`)

#### Scenario: A window handler
- **WHEN** a handler bound with `on.Window` removes the element the marker stands on while it awaits and then dispatches
- **THEN** the event is dispatched from the window (`browser/test/dispatch.replaced.test.mjs`: `a window handler dispatches from the window, as before`)

#### Scenario: Dispatch on the server
- **WHEN** server code calls `Dispatch("todo:saved")`
- **THEN** it panics and the message names `Dispatch`

### Requirement: Dispatched details are limited
A detail of `Dispatch` over 65536 bytes of UTF-8, of the text or of the JSON
of any other value, SHALL make the handler fail at the call, reported in the
console, without dispatching the event. The detail of an event a server sends
SHALL stay a text of at most 256 bytes (`server-events`, "Emitting a server
event"; `browser-runtime`, "The emit header is checked").

#### Scenario: Long detail
- **WHEN** a handler dispatches a detail of 65537 bytes
- **THEN** no event is dispatched and the console reports the handler's failure, saying `a detail over 65536 bytes` (`browser/test/runtime.events.test.mjs`: `rx.Dispatch with a detail over the limit fails the handler`)

#### Scenario: Bytes, not characters
- **WHEN** a handler dispatches 32768 times `é`, and another 32769 times
- **THEN** the first event is dispatched, and the second handler fails with `rx.Dispatch of todo:saved: a detail over 65536 bytes` and dispatches nothing (`browser/test/runtime.events.test.mjs`: `rx.Dispatch measures a non-ASCII detail in UTF-8 bytes, and reports one over the limit`)

#### Scenario: A structured detail is measured as its JSON
- **WHEN** a handler dispatches a struct with one string field `T` of 32764 times `é`, and then one with that text and `x`
- **THEN** the first is dispatched and the second fails with `rx.Dispatch of app:x: a detail over 65536 bytes` (`browser/test/detail.test.mjs`: `a dispatched detail is limited to 64 KiB of UTF-8`)

#### Scenario: Longer than a server's event
- **WHEN** a handler dispatches a text of 300 bytes
- **THEN** the listener gets all of it, while the limit of a server's event stays 256 bytes (`browser/test/detail.test.mjs`: `rx.Dispatch of a structured value sends plain data of its own`, `a dispatched detail is limited to 64 KiB of UTF-8`)

### Requirement: Reading an event's detail
`e.Detail()` SHALL return the event's detail when it is a text and the empty
string otherwise: for an event without a detail and for a detail of any other
kind. Of such a detail a handler SHALL get only what `DetailOf` reads against a
type ("Reading a detail against a type"). The text is data: shown through a
binding, it SHALL be escaped as any text. On the server it SHALL be empty.

#### Scenario: Toast on the window
- **WHEN** a procedure emits `app:toast` with `saved` and a page binds `on.Window(on.Event("app:toast", func(e Event) { msg.Set(e.Detail()) }))`
- **THEN** `msg` holds `saved`

#### Scenario: Object detail from another script
- **WHEN** a script dispatches `app:toast` with the detail `{ "html": "<b>x</b>" }`
- **THEN** `e.Detail()` returns the empty string

### Requirement: Debounced and lazy fields
`{ Bind(q, Debounce(d))... }` SHALL write what the visitor types to `q` once
the visitor has stopped typing for `d`, or earlier when the field reports a
`change` or is left, and `{ Bind(q, Lazy)... }` when the field is left, also
where the browser reports no `change` because the text is again what it was at
focus, or when it reports one while it keeps the focus (Enter). Meanwhile the
field SHALL show what is typed, and a change of `q` made elsewhere SHALL
still be shown in the field.

The write of a `change`, of a `Debounce` whose delay ends, or one made due by
the field's loss of focus, SHALL wait while
a primary press is held on another element than the field (a press:
capability `browser-runtime`, "A shard's answer waits for a held pointer").
The first handler that runs SHALL make the waiting write, and the bindings,
blocks and effects that follow from it SHALL be up to date before that
handler's code runs, but for a handler run from inside an update of the page,
which goes on. A click on a link, a form's submit and `pagehide` SHALL do the
same in the capture phase. With none of these the press's end SHALL make the
write, and it SHALL be made at most 1 second after it was due. Every handler
the event had SHALL run once; one whose element that render removed SHALL run
with the detached element.
Another control's write of the same signal, a navigation, a refresh and a
snapshot SHALL make it earlier. When another control bound to the same signal
(the same field of a row or a struct, where the binding names one) writes, the
unwritten text of a `Lazy` or `Debounce` field that still has the focus SHALL
be written first, so that the control touched last holds the signal and the
field then shows it; a field of another signal, or of another row or field,
SHALL NOT be written. A write that waited for a press, made then, is no such
write: it SHALL leave the focused field's text, which is newer. A `Set` by
code is not a control's write and SHALL NOT of itself write that text (a
handler finds it written already, as any waiting write of a focused field).
A reset of a form that holds a control of the signal counts as that control's
write: a focused field outside the form SHALL be written first and then show
the reset value.
A field that an update removes, or binds
elsewhere, SHALL make its write without waiting for the press. Typing on in
the field SHALL start the wait anew: a `Debounce` waits for its delay again, a
`Lazy` field for its next `change` or for losing the focus.

A `Lazy` or `Debounce` field that loses the focus while it still holds
unwritten text SHALL have its write made due at that moment, in its order
among the waiting writes, also where the browser fires no `change` (the text
typed and undone), but for a render's move of the field (below). A window that
loses the focus leaves the field focused and SHALL NOT make its write due.

A render that moves the focused field is not the visitor leaving it. While a
render moves the focused field of a `Lazy` or `Debounce` binding, also in a
browser without `moveBefore`, the runtime SHALL NOT make the field's waiting
write because of the `change` or `blur` the move causes, unless a handler hears
an event of the move; the field SHALL keep its focus, selection and text, and
the write SHALL wait for the next `change`, the field being left or the end of
its delay. Where the field stays bound while it is moved (a row a block keeps),
the write SHALL be made due after the render, as for a field left, when the
field did not get the focus back. When a handler of the field or of an element
around it hears a `change`, `blur` or `focusout` that the move causes, the
runtime SHALL make the field's waiting write before the handler runs, so that
the handler reads the text typed; this too holds where the field stays bound
while it is moved.

Enter with nothing more typed since a move without `moveBefore` tells no
`change`: it makes no write, which waits until the field is left, or a
`Debounce` field's delay ends, unless Enter submits the field's form. A field
of a changed row or of a shard's render is not bound while it is moved, so
there the move makes nothing due, and a handler that hears it gets no write
made for it. Safari's events during a move were not measured.

A checkbox or radio button whose click makes the waiting write SHALL keep the
choice clicked through the render made before the click's handlers run, bound
one way or two, also when no handler writes its signal; a render or a signal
change after that, during the same click or later, SHALL show what the signal
says, so a choice its handler refuses is taken back. A radio button without a
name SHALL count as a group of its own. A click put back SHALL leave its signal
as before the click. Of two waiting writes of one signal, the one due last
SHALL land last; a delayed control's own write that did not wait for the press
SHALL come after those that did. A form reset during the wait SHALL leave the default in field and
signal. A `Set` of the same signal during the wait by code no handler starts
then (after an `await`, a live update, `ui.After`) SHALL be replaced by the
typed text.

A click is still lost where its press outlasts the second; where a handler
runs between the press and the click and the block moves the control (the
field's own `on.Change` or `on.Blur`, an `on.MouseDown`, an `on.PointerDown`,
an `on.PointerMove`, an `on.Scroll`, one of a server event, a delayed one
whose time comes); and where a block renders for another reason, which waits
for no press.

#### Scenario: Search box
- **WHEN** a search input is bound with `Debounce(300*time.Millisecond)`, `@Text(q.Get())` is on the page, and the visitor types `abc` quickly
- **THEN** the text shows `abc` 300 ms after the last key and was not updated in between

#### Scenario: Lazy field
- **WHEN** a text input is bound with `Lazy` and the visitor types `x` and leaves the field
- **THEN** the signal holds `x` only after the field lost focus

#### Scenario: A press on a button the text moves or takes away
- **WHEN** text is typed into a field bound with `Lazy` or `Debounce`, and a button is pressed that a block reading the signal moves, or takes away, once the signal holds the text
- **THEN** the click reaches the button, the text is written and the block rendered, then the button's handler runs once and reads the typed text; where the block leaves the button in the page the events come as `pointerdown`, `mousedown`, `change`, `blur`, `focusout`, `pointerup`, `mouseup`, `click` (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, cases `moved lazy`, `moved debounce:20000`, `gone lazy`, `gone debounce:20000`; `browser` `runtime.pressWrite.test.mjs`, "the first handler that runs makes the write, and reads it")

#### Scenario: Two handlers for one click
- **WHEN** the pressed button has two click handlers, or stands in an element with one, and the block that reads the typed text moves it, takes it away or leaves it in place
- **THEN** each handler runs once, both reading the typed text (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, cases `twoMoved lazy`, `twoGone lazy`, `twoStill lazy`, `inner lazy`, `innerStill lazy`; `browser` `runtime.pressWrite.test.mjs`, "each handler of the click runs once, also when the write takes the button away between two")

#### Scenario: An outside-click handler
- **WHEN** the page has a `click` handler with `on.Outside` and the pressed button stands in a block that takes it away once it reads the typed text
- **THEN** the signal is written and the block rendered before the outside handler's code, which reads the typed text, and the button's handler still runs once (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, case `outsideGone lazy`)

#### Scenario: A radio button in the block
- **WHEN** the pressed control is a bound radio button in a block that the typed text moves, with or without an outside-click handler on the page
- **THEN** the click lands, the radio's signal holds its value, the text is written and the radio button shows checked (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, cases `radio lazy`, `outsideRadio lazy`)

#### Scenario: A tap
- **WHEN** text is typed into a `Lazy` field and a button that the text moves or takes away is tapped with a finger
- **THEN** its handler runs once with the typed text and the signal is written (`browser/e2e` `TestTapKeepsItsClickOverADelayedWriteInTheBrowser`)

#### Scenario: The delay ends during a press
- **WHEN** a field bound with `Debounce` keeps the focus, another element is pressed, and the delay ends while the press is held
- **THEN** nothing is written until the click, whose handler runs and reads the typed text (`browser/e2e` `TestDelayedWriteWithoutAClickInTheBrowser`, case `the delay over while held`; `browser` `runtime.pressWrite.test.mjs`, "debounce:300: a change during a press on another element waits for its end")

#### Scenario: Typing on while the write waits
- **WHEN** a waiting write is held by a press and the visitor types on in the field
- **THEN** a `Debounce` field writes the new text its delay after the last input, and a `Lazy` field at its next `change` (`browser` `runtime.pressWrite.test.mjs`, "a debounce that ends during a press waits for the press, and typing on begins it anew", "a lazy field typed in again waits for its next change")

#### Scenario: Released outside the button
- **WHEN** the pressed pointer is moved off the button and released
- **THEN** nothing is written while the press is held, and the signal is written at the release (`browser/e2e` `TestDelayedWriteWithoutAClickInTheBrowser`, case `released outside`; `browser` `runtime.pressWrite.test.mjs`, "lazy: a change during a press on another element waits for its end")

#### Scenario: A press held for more than a second
- **WHEN** a press that took the focus from a `Lazy` field is held, also where a second press begins meanwhile
- **THEN** the signal is written 1 second after the field's `change`, not before (`browser/e2e` `TestDelayedWriteWithoutAClickInTheBrowser`, case `held past the limit`; `browser` `runtime.pressWrite.test.mjs`, "a press never let go holds a write for a second", "a second press begun meanwhile holds the write on, within the same second")

#### Scenario: A press on the field itself
- **WHEN** the field reports a `change` during a press on the field itself, or after a press has ended
- **THEN** the signal is written at once (`browser` `runtime.pressWrite.test.mjs`, "lazy: a change during a press on the field itself, or after one, writes at once", "debounce:300: ...")

#### Scenario: Enter and Tab
- **WHEN** text is typed into a `Lazy` field and Enter or Tab is pressed
- **THEN** the signal is written at once (`browser/e2e` `TestDelayedWriteWithoutAClickInTheBrowser`, cases `Enter`, `Tab`)

#### Scenario: Two fields a press left
- **WHEN** two `Lazy` fields report a `change` during one press
- **THEN** both are written at the press's end (`browser` `runtime.pressWrite.test.mjs`, "two fields a press left are written at its end")

#### Scenario: A field that is gone
- **WHEN** the field whose write waits is removed and its part of the page released
- **THEN** the write is made at once, and only once (`browser` `runtime.pressWrite.test.mjs`, "a write of a field that is gone, or bound no more, is made at once")

#### Scenario: A control of the same signal
- **WHEN** the pressed control is bound to the signal the field's write waits for: a radio button, one whose click is prevented, or a range input
- **THEN** the typed text is written first and the control's value comes last; a prevented click leaves the typed text in the signal (`browser/e2e` `TestDelayedWriteBeforeAnotherOfItsSignalInTheBrowser`, cases `amount`, `amountRefused`, `range`; `browser` `runtime.pressWrite.test.mjs`, "another control of the signal writes after the write that waits, and a click put back leaves it")

#### Scenario: A link under a leave guard
- **WHEN** a link is pressed on a page whose leave guard depends on the typed text, under the Navigation API driver, under the History driver, or to another document
- **THEN** the guard is asked about the typed text: a navigation in place asks and the page stays when answered no, and leaving for another document runs the guard's `beforeunload` (`browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`, cases `a link in place, api`, `a link in place, history`, `a link to another document`)

#### Scenario: A link from URL state
- **WHEN** the field is bound to URL state, a link is pressed, and the visitor goes back
- **THEN** the entry gone back to has the typed text in its address (`browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`, cases `a link from URL state, api`, `a link from URL state, history`)

#### Scenario: A form with a hidden field
- **WHEN** a form's submit button is pressed, the form holding a hidden field whose value follows the signal
- **THEN** the server receives the typed text (`browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`, case `a form`)

#### Scenario: The page is left while a write waits
- **WHEN** the document gets `pagehide`, a click from inside an `a` or `area` with `href` or a form's submission while a write waits for a press
- **THEN** the write is made then, and a click elsewhere, one on an `a` or `area` without `href` included, leaves it to the click's handlers (`browser` `runtime.pressWrite.test.mjs`, "the end of the document, a link's click and a form's submission make the write")

#### Scenario: What follows from the text
- **WHEN** the pressed button's handler calls `RequestSubmit()` on a form whose hidden field shows the typed text, or reads a signal that an effect sets from it
- **THEN** the server receives the typed text, and the handler reads what the effect set (`browser/e2e` `TestHandlerFindsWhatFollowsFromADelayedWriteInTheBrowser`, cases `a hidden field`, `an effect's signal`; `browser` `runtime.pressWrite.test.mjs`, "what follows from the text is there before the handler's code: an effect's signal")

#### Scenario: A choice clicked while the write is made
- **WHEN** the pressed control is a checkbox checked one way, with an `on.Change`, or the second of two radio buttons of a signal that starts at `y`, bound with `BindGroup` or checked one way, in a block that the write renders
- **THEN** the box or radio button stays checked and its signal gets the choice (`browser/e2e` `TestChoiceOverADelayedWriteInTheBrowser`, cases `wayBox`, `wayRadios`, `boundRadios`)

#### Scenario: A click put back
- **WHEN** the pressed control is a bound checkbox whose click a handler prevents, with or without an outside-click handler on the page
- **THEN** the text is written, and the box and its signal are as before the click (`browser/e2e` `TestChoiceOverADelayedWriteInTheBrowser`, cases `cancelled`, `outsideCancelled`)

#### Scenario: Two waiting fields of one signal
- **WHEN** two `Lazy` fields of one signal report a `change` during one press, which ends or whose click runs a handler
- **THEN** the signal holds the text of the field whose write was due last (`browser` `runtime.pressWrite.test.mjs`, "of two fields of one signal the one left last has its text land")

#### Scenario: A form reset while the write waits
- **WHEN** the reset button of the field's form is pressed, the field bound with `Lazy` or `Debounce`
- **THEN** the field and its signal hold the default, also after the limit of the wait (`browser/e2e` `TestResetOverADelayedWriteInTheBrowser`; `browser` `runtime.pressWrite.test.mjs`, "a form reset while the write waits leaves the default in the field and its signal")

#### Scenario: A press inside a shadow tree
- **WHEN** the press is on an element inside an open shadow tree
- **THEN** it counts as one on another element than the field, and the write waits for its end (`browser` `runtime.pressWrite.test.mjs`, "a press inside an open shadow tree, whose host is the target, is one on another element")

#### Scenario: A navigation, a refresh, a snapshot or a render of another key
- **WHEN** while a write waits for a press the page is navigated in place or back, refreshed, stored as a snapshot, or rendered anew for another render key
- **THEN** the write is made first, once (`browser` `navigate.waitingWritePress.test.mjs`; `navigate.refresh.test.mjs`, "a Lazy write that waits for a press is made before the fetch"; `snapshot.test.mjs`, "the waiting write of the focused field, or of one a press left, is made before the store"; `urlState.renderWriteControls.test.mjs`, "a Lazy field a press left makes its write before another key's render takes it away")

#### Scenario: A slider after a typed number
- **WHEN** `40` is typed into a field, and a slider of the same signal is tapped by mouse, both bound with `Lazy` or both with `Debounce`, also where the slider's `change` comes before the press ends
- **THEN** the field, the slider and the signal hold the slider's value (`browser/e2e` `TestSliderAfterATypedNumberInTheBrowser`; `browser` `runtime.pressWrite.test.mjs`, "a slider of the signal, itself delayed, whose change comes before the press's end has the last word")

#### Scenario: A choice no handler writes
- **WHEN** a checkbox checked one way, with no handler that writes its signal, is clicked beside an outside-click handler in a block that the write renders, or the other of two such radio buttons of a signal that starts at `y`
- **THEN** it stays checked, and its form posts it (`browser/e2e` `TestUnsavedChoiceOverADelayedWriteInTheBrowser`, cases `plainBox`, `plainRadios`)

#### Scenario: A Set while the write waits
- **WHEN** a timer or a resolved promise sets the signal while a field's write waits
- **THEN** the signal shows the set value meanwhile and the field its text, and the press's end writes the typed text into both (`browser` `runtime.pressWrite.test.mjs`, "a Set of the signal while the write waits, by a timer or after an await, is replaced by the text")

#### Scenario: A control of another field of the same struct or row
- **WHEN** a write into one field of a struct, or of a row, waits, and a checkbox bound to another field of it is clicked
- **THEN** the waiting write is made first, and both values are kept (`browser` `runtime.pressWrite.test.mjs`, "a box bound to another of a struct's fields makes the waiting write first", "a box bound to another of a row's fields makes the waiting write first")

#### Scenario: A field bound anew during the press
- **WHEN** a block that holds the field renders again while its write waits, keeping the field
- **THEN** the write still waits, and lands once at the press's end (`browser` `runtime.pressWrite.test.mjs`, "a render that binds the field anew during the press takes the write over: it lands once")

#### Scenario: A choice its handler refuses
- **WHEN** a checkbox checked one way whose `on.Change` sets a message the block shows and leaves its signal false is clicked, or the other of two radio buttons of a signal at `y` whose `on.Change` sets it to `z`
- **THEN** the clicked box or radio button ends unchecked (`browser/e2e` `TestChoiceOverADelayedWriteInTheBrowser`, cases `refusedBox`, `refusedRadios`)

#### Scenario: A radio button without a name
- **WHEN** the clicked radio button and another one, checked one way by the same signal, are rendered anew by the write, the two sharing a name or having none
- **THEN** with a name the group stays as clicked, and without one the other radio button shows what the signal says (`browser` `runtime.pressWrite.test.mjs`, "a click on a radio button leaves its group as it is, and one without a name follows its signal")

#### Scenario: A control moved while the typed field keeps the focus
- **WHEN** `40` is typed into a field bound with `Lazy` or `Debounce`, the field keeps the focus and reports no `change`, and a slider of the same signal is moved to `70` with no press: a slider without a delay, one delayed as the field is, whose `change` comes, or one with an `on.Input` handler
- **THEN** the field, the slider and the signal hold `70`, the handler reads `70`, an effect reading the signal runs for `70` and not for `40`, and all stay so after the field's later `change` and its delay (`browser` `runtime.pressWrite.test.mjs`, "lazy: a slider moved while the field of its signal keeps the focus has the last word", "lazy: a slider as delayed ...", "lazy: a slider with a handler ...", and the same three of "debounce:300: ...")

#### Scenario: A finger on a slider after a typed number
- **WHEN** `40` is typed into a field bound with `Lazy` or `Debounce` and a slider of the same signal is tapped with a finger, and the field is then left
- **THEN** the focus stays in the field through the tap, and the field, the slider and the signal hold the slider's value, after the tap and after the field was left (`browser/e2e` `TestSliderUnderAFingerAfterATypedNumberInTheBrowser`)

#### Scenario: A control that gives the signal the value it has
- **WHEN** a focused `Lazy` or `Debounce` field holds unwritten text and a radio button is clicked whose value the signal already holds
- **THEN** the signal holds that value, the field shows it and the radio button is checked, also after the delay (`browser` `runtime.pressWrite.test.mjs`, "lazy: a control that gives the signal the value it has takes the focused field's text back", "debounce:300: ...")

#### Scenario: A control of another signal or row
- **WHEN** a focused `Lazy` or `Debounce` field holds unwritten text and a control of another signal, or of the same field of another row, writes
- **THEN** the field keeps its text and its signal or row its value until the field's `change`, which writes the text and leaves what the control wrote (`browser` `runtime.pressWrite.test.mjs`, "lazy: the focused field's text waits on when a control of another signal, or row, writes", "debounce:300: ...")

#### Scenario: A write that waited for a press, and newer text
- **WHEN** a `Lazy` field's write waits for a press and another field of the same signal has the focus and holds newer unwritten text as the press ends
- **THEN** the signal gets the older text, the focused field keeps the newer, and its `change` writes that into the signal and both fields (`browser` `runtime.pressWrite.test.mjs`, "a write that waited for a press leaves the newer text of the focused field")

#### Scenario: A slider of the same field of a row or a struct
- **WHEN** a text field and a slider are bound to the same field of a row, or of a struct, the text field bound with `Lazy` or `Debounce` keeps the focus with `40` unwritten, and the slider is moved to `70`
- **THEN** the row or struct and the field hold `70`, also after the field's later `change` and its delay (`browser` `runtime.pressWrite.test.mjs`, "lazy: a slider of the same field of a row, or of a struct, has the last word over the focused field's text", "debounce:300: ...")

#### Scenario: A text typed and undone, then another field of its signal
- **WHEN** a letter is typed into a `Debounce` field and deleted, the field is left without a `change`, and text is typed into a second `Debounce` field of the signal within the delay
- **THEN** the first field's write is made as it is left, so the second field keeps the typed text when the first field's delay ends, and the signal and both fields end with it (`browser` `runtime.pressWrite.test.mjs`, "debounce:300: a text typed and undone is written as its field is left, not over what is typed next"; `browser/e2e` `TestTextUndoneBeforeAnotherFieldOfItsSignalInTheBrowser`)

#### Scenario: A text typed and undone, then a submit
- **WHEN** a letter is typed into a `Lazy` field of a form and deleted, the field is left without a `change`, another `Lazy` field of the signal is typed into and reports its `change`, and the form is submitted
- **THEN** the signal and both fields hold the second field's text (`browser` `runtime.pressWrite.test.mjs`, "lazy: a text typed and undone is not written over a later one by its form's submission")

#### Scenario: The window loses the focus
- **WHEN** a `Lazy` or `Debounce` field with unwritten text gets a `blur` and stays the document's active element
- **THEN** its write goes on waiting (`browser` `runtime.pressWrite.test.mjs`, "a window that loses the focus leaves the write of its focused field waiting")

#### Scenario: A form reset with a control of the signal
- **WHEN** a `Lazy` field outside a form keeps the focus with unwritten text, and the form, holding a slider of the signal, is reset
- **THEN** the signal and the field hold the reset value, also after the field's later `change` (`browser` `runtime.pressWrite.test.mjs`, "a form reset with a control of the signal gives the focused field outside it the default")

#### Scenario: A text typed and undone in a field a press leaves
- **WHEN** a letter is typed into a `Lazy` or `Debounce` field and deleted, code sets the signal to another value, and a press on a button takes the focus from the field, which reports no `change`
- **THEN** the signal keeps the code's value while the button is pressed, and holds the field's text once the press ends (`browser` `runtime.pressWrite.test.mjs`, "a text typed and undone whose field a press leaves waits for the press, as a changed one does")

#### Scenario: A list put in another order around the typed field
- **WHEN** in a browser without `moveBefore`, text is typed into the focused `Lazy` or `Debounce` field in the last row of a block's list, the list is rendered reversed, and no handler hears an event of the move
- **THEN** the signal is not written, the field is the same element and keeps its focus, caret and text, and the text is written once the field is left (`browser` `runtime.movedField.test.mjs`, "lazy: a row moved with its field makes no write; the field left does", "debounce:20000: ..."; `browser/e2e` `TestDelayedWriteOfAMovedFieldInTheBrowser`, cases `lazy without moveBefore`, `debounce without moveBefore`)

#### Scenario: The same move with moveBefore
- **WHEN** the same list is rendered reversed in a browser with `moveBefore`
- **THEN** the field is told no `blur`, `focusout`, `change` or `focus`, keeps its focus, caret and text, and its text is written only once it is left (`browser/e2e` `TestDelayedWriteOfAMovedFieldInTheBrowser`, cases `lazy with moveBefore`, `debounce with moveBefore`)

#### Scenario: A moved field that does not get the focus back
- **WHEN** in a browser without `moveBefore`, a row a block keeps is moved with its typed `Lazy` or `Debounce` field, and the field refuses the focus after the move
- **THEN** the signal holds the typed text after the render (`browser` `runtime.movedField.test.mjs`, "lazy: a moved field that does not get the focus back is written", "debounce:20000: ...")

#### Scenario: A handler around the list hears the move
- **WHEN** in a browser without `moveBefore`, a list with the typed `Lazy` or `Debounce` field in a kept row is rendered reversed, and an element around the list has a handler for `change` or for `focusout`
- **THEN** the handler reads the typed text, the signal holds it, and the field keeps its focus (`browser` `runtime.movedField.test.mjs`, "lazy: a handler around the rows that hears the move's change reads the text typed", "lazy: ... focusout ...", and the same two of "debounce:20000: ..."); in Chrome, with `Lazy`, the handler runs once and the caret and text are kept too (`browser/e2e` `TestHandlerOfAMovedFieldsEventInTheBrowser`, `rowsChange`, `rowsFocusout`)

#### Scenario: Enter after a move
- **WHEN** a typed `Lazy` field's row is moved and Enter is pressed with nothing more typed, the field in no form and with no handler
- **THEN** without `moveBefore` nothing is written until the field is left, and with it Enter writes the text (`browser/e2e` `TestEnterInAMovedFieldInTheBrowser`, cases `without moveBefore`, `with moveBefore`)

### Requirement: Element references
`Ref(ctx)` SHALL return an `ElementRef` of the render. `{ r.Attr()... }`
spread on an element SHALL name that element, and a handler or an effect
function SHALL act on it through the methods `Focus`, `Blur`, `Select`,
`ScrollIntoView`, `Click`, `ShowModal`, `Show`, `Close`, `ShowPopover`,
`HidePopover`, `Reset`, `RequestSubmit` and `RequestFullscreen`.

#### Scenario: Focus a field
- **WHEN** a template writes `{{ field := Ref(ctx) }}`, `<input { field.Attr()... }/>` and `<button { on.Click(func() { field.Focus() })... }>` and the button is clicked
- **THEN** the input has the focus

#### Scenario: Modal dialog
- **WHEN** a handler calls `dialog.ShowModal()` for `<dialog { dialog.Attr()... }>`
- **THEN** the dialog is open as a modal

### Requirement: One element per ref
A ref SHALL name one element: a second `Attr()` of the same ref in one render
SHALL fail the render.

#### Scenario: Ref in a loop
- **WHEN** a template spreads `r.Attr()` inside a `for` over two items
- **THEN** the render fails, saying a ref names one element

### Requirement: Seeing the page's state
In development mode a template SHALL be able to show the page's signals and
derived values with their current values through `@debug.Signals()`.

#### Scenario: Counter
- **WHEN** a development page with `{{ count := State(ctx, 0) }}`, a button that adds one and `@debug.Signals()` is clicked twice
- **THEN** the list shows `0 i = 2`

### Requirement: Preventing the default action conditionally
A handler with an `Event` parameter SHALL prevent the default action of its
event exactly when it calls `e.PreventDefault()`, also on a `wheel` or
`touchmove` listener of the window or the document. On the server the call
SHALL do nothing.

#### Scenario: Enter chooses while the list is open
- **WHEN** a form's text input has a `keydown` handler that calls `e.PreventDefault()` for Enter only while the signal `open` is true, and the visitor presses Enter with `open` true
- **THEN** the form is not submitted

#### Scenario: Enter submits while the list is closed
- **WHEN** the visitor presses Enter in that input with `open` false
- **THEN** the form is submitted

### Requirement: No value attribute where Bind has no use for one
The server SHALL write no `value` attribute for `Bind` on a `textarea` or a
`select`, which have none, nor on an `input` that writes its own `value`
attribute whatever the data, which keeps that one alone. An `input` without
its own `value`, or with one only inside a conditional attribute, SHALL get
the signal's text form as its `value`.

#### Scenario: Select
- **WHEN** a page renders `<select { Bind(status)... }>` with `status` holding `active`
- **THEN** the `select` element has no `value` attribute

#### Scenario: Input with its own value
- **WHEN** a page renders `<input type="search" value="" { Bind(q)... }/>` with `q` holding `go`
- **THEN** the `input` element has exactly one `value` attribute, `value=""`

#### Scenario: Input without a value
- **WHEN** a page renders `<input type="text" { Bind(q)... }/>` with `q` holding `go`
- **THEN** the `input` element has `value="go"`

#### Scenario: Value in a conditional attribute
- **WHEN** a page renders `<input type="text" if custom { value="x" } { Bind(q)... }/>` with `custom` false and `q` holding `go`
- **THEN** the `input` element has `value="go"`

### Requirement: No second checked attribute
The server SHALL write no `checked` attribute for `Bind` of a `bool` signal
on a checkbox that writes its own `checked` attribute whatever the data, and
no `open` attribute for `Bind` on a `<details>` that writes its own `open`
attribute whatever the data.

#### Scenario: Checkbox with its own checked
- **WHEN** a page renders `<input type="checkbox" checked { Bind(news)... }/>` with `news` holding true
- **THEN** the `input` element has exactly one `checked` attribute

#### Scenario: Details with its own open
- **WHEN** a page renders `<details open { Bind(more)... }>` with `more` holding true
- **THEN** the `details` element has exactly one `open` attribute

### Requirement: Only where the element is seen
The two requirements above SHALL apply where `Bind` is spread directly on the
element in a template. A Go helper's `ref.BindRef` SHALL write `value`, or
`checked` for a `bool` signal, whatever the element it ends on. A helper for a
`<details>` SHALL wrap the binding in `ref.OpenRef`, which writes `open` in
place of `checked` and fails the render for a binding that is not of a
boolean. `Bind` passed to a component is refused (templ-integration,
forwarded attributes).

#### Scenario: Helper on a select
- **WHEN** a Go helper returns `ref.BindRef(ctx, status)` and a template spreads it on a `select`
- **THEN** the `select` has a `value` attribute; a helper for a `select` returns `ref.BindContentRef(ctx, status)` instead, which writes the marker alone

#### Scenario: Helper on a details
- **WHEN** a Go helper returns `ref.OpenRef(ref.BindRef(ctx, more))` with `more` holding true and a template spreads it on a `details`
- **THEN** the `details` element has an `open` attribute and no `checked` attribute

### Requirement: Leave handler
`on.Leave(func() { ... })`, spread on an element, SHALL run its function in
the browser when the page that holds the element is left in place, after
the listeners of `templstack:leave`, while the page's signals and elements
exist, at most once per leave. All leave handlers of the page SHALL start
together. It SHALL NOT run on the server, nor when the document goes away.

#### Scenario: Draft saved on leaving
- **WHEN** a page has a field bound to `draft` and an element with `on.Leave(func() { save.Call(draft.Get()) })`, the visitor types and clicks a link to another page
- **THEN** the server gets the call with the typed text before the other page is shown

#### Scenario: Closing the window
- **WHEN** the visitor closes the window
- **THEN** the leave handler does not run

### Requirement: Leave handlers of removed and kept elements
A leave handler SHALL belong to its element's part of the page: an element
removed before the leave (a shard rendered again without it) SHALL NOT run
it. An element kept whole (`Keep()`) is never bound, so a leave handler on
it or inside it SHALL never run; an element of the list form is bound on
each page, so its handler SHALL run when the page that bound it is left.

#### Scenario: Shard replaced the element
- **WHEN** a shard rendered again drops the element with a leave handler and the visitor then leaves the page
- **THEN** that handler does not run

### Requirement: Failures of leave handlers
A leave handler that throws or whose procedure call fails SHALL be reported
in the console as any handler failure, and SHALL NOT block, delay beyond the
limit, or cancel the navigation.

#### Scenario: Failing call
- **WHEN** a leave handler's procedure answers with status 500
- **THEN** the failure is reported and the destination is shown

### Requirement: Leaving by the page's own submit
A redirect answered to the page's own procedure call or form submission
SHALL leave the page like any navigation in place and run its leave
handlers; a handler that must not save then reads state the submitting
handler set.

#### Scenario: Publish redirects
- **WHEN** a click handler layers `publishing` with `true` and calls a procedure that redirects, and the page's leave handler saves a draft only while `publishing` is false
- **THEN** the leave handler runs and saves nothing

### Requirement: Mount handler
`on.Mount(func() { ... })`, spread on an element, SHALL run its function
in the browser once for that element, shortly after the binding that first
binds it in the document, when that binding's element references exist. Its
function MAY set signals, call procedures, call element reference methods
and read a stream with `Each`. It SHALL NOT run on the server.

#### Scenario: Focus a new row
- **WHEN** a shard rendered again adds a row whose heading has `on.Mount(func() { heading.Focus() })`
- **THEN** the heading has focus once the render is shown

### Requirement: Mount handlers of kept, new and removed elements
A mount handler SHALL NOT run again for an element that a shard's render
keeps and binds anew. A new element SHALL run it: a row a render adds among
rows with unique keys, content replaced when the update in place fails, the
elements of a page reached in place. An element removed or released before
the run SHALL NOT run it; one kept whole with `Keep()` is never bound and
SHALL never run it.

#### Scenario: Later renders keep the row
- **WHEN** a row ran its mount handler, the visitor focuses another field and the shard renders again three times keeping the row
- **THEN** the handler does not run again and the field keeps focus

#### Scenario: Unlike a once-trigger
- **WHEN** a kept element carries `on.Visible(f, on.Once)` that ran and `on.Mount(g)` that ran, and its shard renders again
- **THEN** `f` may run again when the element is in view, and `g` does not

#### Scenario: Rows without keys
- **WHEN** a shard's rows have no key and a render adds a row at the top
- **THEN** the old first node shows the added row without running the handler, and the handler runs on the last row's new node

#### Scenario: Focus after a navigation in place
- **WHEN** a link leads in place to a page whose heading has `on.Mount(func() { heading.Focus() })`
- **THEN** the heading has focus once the page is shown, under either navigation driver

### Requirement: Keyed binding
`{ BindAt(rows, key, field, options...)... }` SHALL bind a form field in
both directions to the field named `field` of the row of `rows`, a signal
of a slice of structs, whose `Key` field equals `key`: what the user enters
SHALL be written to that row's field, and later changes of it SHALL show in
the field. It SHALL take the options of `Bind` with the same effect.

#### Scenario: Typing writes the row
- **WHEN** a text input is bound with `BindAt(rows, 2, "Note")`, `rows` holds the rows of keys 1 and 2, and the user types `ok`
- **THEN** `rows` holds the row of key 2 with `Note` `ok` and the row of key 1 unchanged

#### Scenario: Handler write shows
- **WHEN** a handler sets `rows` to a slice whose row of key 2 has `Note` `new`
- **THEN** the input bound with `BindAt(rows, 2, "Note")` shows `new`

#### Scenario: Debounced keyed binding
- **WHEN** a text input is bound with `BindAt(rows, 2, "Note", Debounce(300*time.Millisecond))` and the user types `abc` quickly
- **THEN** `rows` changes once, 300 ms after the last key

### Requirement: A row is found by its key
A keyed binding SHALL find its row by the `Key` field, at every read and
every write, never by its position. When several rows have the key, the
first SHALL count, on both sides. `Key` SHALL be an `int` or a `string`,
or a named type of one.

#### Scenario: Middle row removed
- **WHEN** inputs are bound to the rows of keys 1, 2 and 3, a handler removes the row of key 2 from `rows`, and the user types `9` in the input of key 3
- **THEN** the row of key 3 holds `9` and the row of key 1 is unchanged

#### Scenario: Repeated key
- **WHEN** `rows` holds two rows of key 1 and the user types in the input bound to key 1
- **THEN** the first of the two rows changes and the second does not

### Requirement: A missing key
A keyed binding whose key is in no row of the signal SHALL show the
field's zero value, and SHALL drop what the user enters, its waiting
writes and the reset of its form, without changing the signal. In
development mode the console SHALL hold one report per binding.

#### Scenario: Row removed while its input remains
- **WHEN** a handler removes the row of key 2 from `rows` and, before the input bound to key 2 leaves the page, the user types in it
- **THEN** `rows` does not change and no row of key 2 is added

#### Scenario: Server render of a missing key
- **WHEN** a page renders `<input { BindAt(rows, 5, "Price")... }/>` with no row of key 5 and `Price` a `string`
- **THEN** the input has `value=""`

### Requirement: Field types of a keyed binding
The bound field SHALL be a field of the row of type `string`, `bool`,
`int` or `float64`, or a named type of one, other than `Key`. The pairs of
field type and element, and the parse of a number, SHALL be those of
`Bind` for a signal of the field's type.

#### Scenario: Number field
- **WHEN** a number input is bound with `BindAt(rows, 1, "Quantity")`, `Quantity` an `int` holding `3`, and the field's value becomes `4.5`
- **THEN** the row's `Quantity` still holds `3`

#### Scenario: Checkbox field
- **WHEN** a checkbox is bound with `BindAt(rows, 1, "Done")`, `Done` a `bool` holding `false`, and the user clicks it
- **THEN** the row's `Done` holds `true`

#### Scenario: String field on a number input
- **WHEN** a number input is bound with `BindAt(rows, 1, "Price")`, `Price` a `string`, and the user enters `12.5`
- **THEN** the row's `Price` holds `12.5`

### Requirement: Server rendering of a keyed binding
The server SHALL write the bound field's state from the row in the signal:
`value` with the text form of the field, or `checked` for a true `bool`,
with the exceptions of `Bind` for elements that have no `value` or write
their own. The signal's value SHALL be what the field shows, also on a
page rendered again after a failed submission.

#### Scenario: Value from the row
- **WHEN** a page renders `<input type="number" { BindAt(rows, 1, "Price")... }/>` with the row of key 1 holding `Price` `2.5`
- **THEN** the input has `value="2.5"`

#### Scenario: Page rendered again after a failed submission
- **WHEN** a form's submission fails, the page renders again, and the template seeds `rows` from the form's values (`State(ctx, amountsOf(f.Values(initial).Items))`)
- **THEN** each bound input shows the value submitted for its row

### Requirement: A keyed write replaces one row
A write of a keyed binding SHALL set the signal to a new slice equal to the
old one with only that row's field changed; a write of the value the field
already holds SHALL change nothing. Every reader of the signal SHALL see
the new slice as after any `Set`. On a shard's own state the write SHALL
send no shard request, and the next request SHALL carry the new value.

#### Scenario: Total follows typing
- **WHEN** a shard renders rows of its own state `amounts` with inputs bound by `BindAt` and a reactive text of their total, and the user types a price
- **THEN** the total changes and no shard request is sent

#### Scenario: Values travel with the next request
- **WHEN** after typing that price the shard's argument changes
- **THEN** the shard request carries `amounts` with the typed price

### Requirement: Keyed binding checked before serving
`templstack generate` SHALL fail at the call when the first argument is not
a signal of a slice of structs, the row has no `Key` field of the key's
type, or a constant field name names no field of the row, names `Key`, or
a field of another type than `Bind` takes. At render the same checks
SHALL fail the render, naming `BindAt`, for what generation could not see.
For a `BindAt` in a generic component over a row of its type parameter
(`RowField[R any](rows Signal[[]R], key int, field string)`), generation
SHALL make the same checks at EACH CALL of the component, with the row's
type the call gives it, with the same messages prefixed by the call
(`RowField(lines, l.Key, "Nope"): Line has no field "Nope"`): at a call of
a component that passes the rows on, of its package or of another, at the
constant field written at the call or in the component, and at the key of a
key type parameter. A field name the generator cannot follow is left to the
render (`reactive-structure`, "A generic component binds rows of its type
parameter"). EVERY fault of a call SHALL be reported (two bad constants of one
component at one call: both). A constant `"Key"` written in a generic
component is wrong for every row: it SHALL be reported once, at the
component, also with no caller, and not at each call.

#### Scenario: Misspelt field
- **WHEN** a template writes `{ BindAt(amounts, key, "Prize")... }` and the row type has no field `Prize`
- **THEN** generation fails with an error at the field name naming the row type

#### Scenario: Row without a key
- **WHEN** a template writes `{ BindAt(rows, 1, "Name")... }` and the row type has no field `Key`
- **THEN** generation fails with an error saying the row needs a `Key` field

#### Scenario: Field name from a variable
- **WHEN** a component calls `BindAt(rows, 1, name)` with `name` holding `Nope`, a field the row does not have
- **THEN** the render fails with an error naming `BindAt` and the field

#### Scenario: A call of a generic component, a misspelt field
- **WHEN** a template calls `@RowField(rows, 1, "Nope")`, `RowField` binding `BindAt(rows, key, col)` and `Row` having no field `Nope`
- **THEN** generation fails with an error at the field name: `RowField(rows, 1, "Nope"): Row has no field "Nope"` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A call of a generic component, the key and a field of another type
- **WHEN** a template calls `@RowField(rows, 1, "Key")` and `@RowField(rows, 1, "Tags")`, `Tags` a `[]string`
- **THEN** generation fails at each field name with the messages of `BindAt` prefixed by the call: that the `Key` field cannot be bound, and that field `"Tags"` of `Row` has type `[]string` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A call of a generic component that passes the field on
- **WHEN** `Twice` passes its rows and its field on to `RowField` and a template calls `@Twice(rows, 1, "Nope")`
- **THEN** generation fails with `Twice(rows, 1, "Nope"): Row has no field "Nope"` at the field name (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A call whose rows are not a slice of structs or have no usable key
- **WHEN** a template calls `@RowField(keyless, 1, "Note")` with rows with no `Key`, `@RowField(texts, 1, "Note")` with a `Signal[[]string]`, and `@RowField(tags, 1, "Done")` with rows whose `Key` is a `string`
- **THEN** generation fails at each call with the message of `BindAt` prefixed by the call (`Keyless needs a Key field of type int to be bound by key`, `BindAt binds a field of a row: pass a signal of a slice of structs, not Signal[[]string]`, `Tag: the Key field has type string, so the key must have type string, not int`) (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A constant field in the generic component
- **WHEN** `Fixed[R any](rows Signal[[]R], key int)` spreads `BindAt(rows, key, "Missing")` and a template calls `@Fixed(rows, 1)` with rows that have no field `Missing`
- **THEN** generation fails at the call with `Fixed(rows, 1): Row has no field "Missing"` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A call with the rows in options
- **WHEN** a template calls `@OptionField(Options[string, Row]{Rows: rows, Key: 1}, "Nope")`, `OptionField` binding `BindAt(o.Rows, o.Key, col)`
- **THEN** generation fails at the field name with `OptionField(Options[string, Row]{…}, "Nope"): Row has no field "Nope"` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: Two faults of one call
- **WHEN** `Pair[R any]` spreads `BindAt(rows, key, "Missing")` and `BindAt(rows, key, "Gone")` and a template calls `@Pair(rows, 1)`
- **THEN** generation fails at the call with both `Pair(rows, 1): Row has no field "Gone"` and `Pair(rows, 1): Row has no field "Missing"` (`internal/templgen` `TestErrors`, case `genericbindat`)

#### Scenario: A constant Key in the component
- **WHEN** `KeyField[R any]` spreads `BindAt(rows, key, "Key")` and a template calls it, and `KeyPass[R any]`, which no template calls, passes `"Key"` on to `RowField(rows, key, "Key")`
- **THEN** generation fails once at the `"Key"` in `KeyField` with `the Key field cannot be bound: writing it would move the binding to another row`, not at its call, and once at the call in `KeyPass` with the same message prefixed by `RowField(rows, key, "Key")` (`internal/templgen` `TestErrors`, case `genericbindat`)

### Requirement: Keyed binding in a Go helper
`BindAt` SHALL have forms for Go helpers in package
`github.com/yspoof/templstack/rx/ref`: `ref.BindAtRef(ctx, rows, key,
field, options...)` and `ref.BindAtContentRef` for the elements where
`Bind`'s helper is `ref.BindContentRef`. Unrewritten, `BindAt` SHALL fail
the render with a message that the call has to stand in a template.

#### Scenario: Keyed binding in a Go helper
- **WHEN** a Go helper returns `ref.BindAtRef(ctx, rows, 1, "Price")` for a spread on an input
- **THEN** the input is bound like one written with `BindAt`

### Requirement: The marker of a keyed binding
The marker of a keyed binding SHALL carry the signal as every binding
carries it, then the key in its text form and the field's name, and the
options of `Bind` after them. It SHALL NOT carry the row's position.

#### Scenario: Marker content
- **WHEN** a page renders `{ BindAt(rows, 3, "Price", Lazy)... }`
- **THEN** the marker holds the signal's entry, the key `3`, the field name `Price` and the option `lazy`, and no index

### Requirement: Keyed bindings the browser cannot apply are skipped
The browser SHALL skip a keyed binding, and report it in the console, when
the signal is not a slice of structs with a `Key` of type `int` or
`string`, the key does not read as that type, the field names no scalar
field other than `Key`, or the field's type has no binding to the element.

#### Scenario: Forged field name
- **WHEN** a marker of a keyed binding names a field that the signal's row type does not have
- **THEN** the binding is skipped and the console holds a report

### Requirement: Flash handler
`on.Flash(func(f on.FlashMessage) { ... })`, spread on an element, SHALL run
its function in the browser for each flash the runtime announces while the
element's part of the page lives, after the request's bookkeeping and after
the document's listeners of `templstack:flash`. `f.Kind` and `f.Text` SHALL be
the flash's kind and text. It SHALL NOT run on the server, nor for a flash a
page renders with `ui.Flashed`.

#### Scenario: Flash on a stay
- **WHEN** a page has `<ol { on.Flash(func(f on.FlashMessage) { last.Set(f.Kind + ":" + f.Text) })... }>` and a form submission in place answers with a stay that carries the flash `success`, `Added`
- **THEN** `last` holds `success:Added`, with no script of the page's own (proved end to end by `examples/toasts`)

#### Scenario: Flash of a procedure's result
- **WHEN** a flash handler reads `save.Pending()` and the answer of a `save` call carries a flash
- **THEN** it reads `false`

#### Scenario: Flash after a redirect
- **WHEN** a procedure sets a flash and redirects, and the destination is shown in place
- **THEN** no flash handler runs for it; the destination renders it from `ui.Flashed`

### Requirement: Failure handler
`on.Failure(func(f on.RequestFailure) { ... })`, spread on an element, SHALL
run its function for each failed request the runtime announces while the
element's part lives, after `Failed()` is set, `Pending()` ended and the
policy turn ended, and after the document's listeners of `templstack:error`.
`f.Kind`, `f.Name`, `f.Status` (an `int`, 0 without an answer, and 0 for a
`timeout` whatever arrived before it) and `f.Reason` (`status N`, `network`,
`timeout`, `malformed response`, `too large` and the others of the request's
kind) SHALL be the event's fields.

#### Scenario: Procedure answered 500
- **WHEN** a page has `{ on.Failure(func(f on.RequestFailure) { msg.Set(f.Name + " " + Format(f.Status)) })... }` and a call of `posts.remove` is answered with status 500
- **THEN** `msg` holds `posts.remove 500`

#### Scenario: No answer
- **WHEN** a shard request fails without an answer
- **THEN** the handler gets `Kind` `shard`, `Status` 0 and `Reason` `network`

#### Scenario: Form with field errors
- **WHEN** a form submission is answered 422 with field errors
- **THEN** no failure handler runs

### Requirement: What flash and failure handlers may do
The function of `on.Flash` and `on.Failure` SHALL be a handler in what it may
contain: it may read and write signals, call procedures, read streams,
navigate, and call `Reset` and `Cancel` of a form. It receives no `rx.Event`:
a function with an event parameter SHALL fail the type check, and `Dispatch`
in it SHALL be refused at generation with a message that it needs the event
of an element.

#### Scenario: Reset in a flash handler
- **WHEN** a template writes `on.Flash(func(f on.FlashMessage) { signUp.Reset() })` and a flash is announced
- **THEN** generation succeeds and the form's errors and `Failed()` are cleared

#### Scenario: Retry from the handler
- **WHEN** a failure handler for a `drop` procedure calls it again
- **THEN** `Pending()` is false when the handler starts and the new call is sent

#### Scenario: Dispatch in a flash handler
- **WHEN** a template writes `on.Flash(func(f on.FlashMessage) { Dispatch("app:toast", f.Text) })`
- **THEN** generation fails at `Dispatch` with "rx.Dispatch needs the event of an element; on.Flash and on.Failure have none"

### Requirement: Only the runtime's announcements run these handlers
Flash and failure handlers SHALL run only when the runtime announces a flash
or a failure, never through the document's events. A `templstack:flash` or
`templstack:error` that a page script dispatches, also one the runtime
dispatched before and the script keeps, SHALL reach script listeners and
SHALL NOT run a handler. A script listener SHALL NOT change what a handler
gets nor keep it from running.

#### Scenario: Forged flash
- **WHEN** a page script dispatches `templstack:flash` on the document with the detail `{ kind: "success", text: "<b>x</b>" }`
- **THEN** no flash handler runs, and a script listener of the document gets the event

#### Scenario: Replayed event
- **WHEN** a script listener keeps the runtime's `templstack:error` event and dispatches it again on the document
- **THEN** the failure handlers ran once, for the runtime's announcement

#### Scenario: Detail changed by a script
- **WHEN** a script listener of `templstack:flash` sets `e.detail.text` to `forged` and calls `e.stopImmediatePropagation()`
- **THEN** the flash handlers run and get the flash's own text

#### Scenario: Order
- **WHEN** a script listener of `templstack:flash` and a flash handler both append to a list
- **THEN** the script listener's entry comes first, every time

### Requirement: Each handler gets its own value
Each flash or failure handler SHALL get its own copy of the value. A change a
handler makes to the fields of its value SHALL NOT reach another handler nor
the event's detail.

#### Scenario: Two handlers, one changes its value
- **WHEN** the first flash handler runs `f.Text = "x"` and the second reads `f.Text`
- **THEN** the second reads the flash's own text

### Requirement: Flash and failure handlers do not feed themselves
A flash or failure caused by a procedure call or stream read that a flash or
failure handler made, also after it awaited, SHALL NOT run flash or failure
handlers. The event SHALL still reach script listeners and `Failed()` SHALL
still be set. Failures of other requests, also while such a handler awaits,
SHALL run them.

#### Scenario: Failure handler whose call fails
- **WHEN** a failure handler calls `logError`, and that call fails while the server is unreachable
- **THEN** the handler ran once, `logError.Failed()` is set, and `templstack:error` for `logError` reaches script listeners

#### Scenario: Flash handler whose call answers with a flash
- **WHEN** a flash handler calls `markSeen`, whose answer carries a flash
- **THEN** no flash handler runs for that answer's flash

#### Scenario: Unrelated failure while the handler waits
- **WHEN** a failure handler awaits a call, and meanwhile a call made by a click handler fails
- **THEN** the failure handler runs again for the click handler's failure

### Requirement: Requests a handler causes without calling them
The rule against feeding themselves SHALL cover only calls the handler makes.
A failure of a call made by an `Effect` that a handler's signal write woke,
and of a shard request asked for by a handler's signal write or by the
refresh of a handler's call, SHALL run failure handlers as any failure does.

#### Scenario: Effect chain
- **WHEN** a failure handler sets `errors`, and an `Effect` of `errors` calls `report`, which fails
- **THEN** the failure handlers run for `report`

#### Scenario: Refresh of a handler's call
- **WHEN** a failure handler's call answers with a refresh of shard `log`, and that shard's request fails
- **THEN** the failure handlers run for the shard `log`

### Requirement: Flash and failure handlers belong to their element's part
Each flash or failure handler SHALL be registered while its element's part of
the page lives. After a navigation in place only the shown page's handlers
SHALL run; a shard rendered again SHALL leave one handler per marker of its
current content. Handlers SHALL run once per announcement each, in the order
the page registered them. A handler on or in a whole kept element is never
bound.

#### Scenario: Handler in a layout
- **WHEN** a layout holds a flash handler, the visitor navigates in place to another page of the layout, and a call there answers with a flash
- **THEN** the handler runs once, that of the page shown

#### Scenario: Element kept by its attributes
- **WHEN** an element with `Keep("class")` and a flash handler is on both pages of a navigation in place, and a flash is announced after it
- **THEN** the handler runs once

#### Scenario: Whole kept element
- **WHEN** an element with `Keep()` holds a flash handler
- **THEN** no handler is registered on any page, and in development mode the console says once that bindings inside a kept element are not bound

#### Scenario: Two handlers
- **WHEN** a page holds two elements with a failure handler each and one call fails
- **THEN** each handler runs once

### Requirement: Derived value written once per render
In a page or shard answer with a signal table, a derived value that the
render's markers capture SHALL be written in full once, in the table, as
`[id, "=", REF, PAYLOAD]`, and referred to as `[id]` by every marker and by
the payloads of other derived values. The browser SHALL create one
computation for it.

#### Scenario: Derived value captured twice on a page
- **WHEN** a page's reactive text reads `total.Get()` and `double.Get()`, where `double` is derived from `total`
- **THEN** the page's table defines `total` once, both payloads refer to it by `[id]`, and the browser computes `total` once per change

#### Scenario: Chain of derived values
- **WHEN** `a` is a signal, `b` is derived from `a`, `c` from `b`, one text reads `c` and a second text reads `c + b`
- **THEN** both texts follow `a` when it changes

#### Scenario: Derived value that captures itself
- **WHEN** a table's derived entry refers, through other entries, to its own identity
- **THEN** the bindings that read it are skipped and reported, and the runtime does not loop

### Requirement: Field binding
`{ BindField(s, field, options...)... }` SHALL bind a form field in both
directions to the field named `field` of the struct held by `s`: what the
user enters SHALL be written to that field, and later changes of the
signal SHALL show in the form field. It SHALL work wherever `BindAt` works:
on a page's signal, a signal inside a shard, a shard's state and a signal
passed to a component.

#### Scenario: Typing writes the field
- **WHEN** a text input is bound with `BindField(car, "Model")`, `car` holds `{Model: "Golf", Year: 2020}`, and the user types `Polo`
- **THEN** `car` holds `{Model: "Polo", Year: 2020}`

#### Scenario: Handler write shows
- **WHEN** a handler sets `car` to a struct whose `Model` is `Up`
- **THEN** the input bound with `BindField(car, "Model")` shows `Up`

### Requirement: Field types of a field binding
The bound field SHALL be an exported field that the struct declares itself,
not an embedded one nor one promoted from it, of type `string`, `bool`,
`int` or `float64`, or a named type of one. The pairs of field type and
element, the parse of a number and the options SHALL be those of `Bind` for
a signal of the field's type.

#### Scenario: Number field of a struct
- **WHEN** a number input is bound with `BindField(car, "Year")`, `Year` an `int` holding `2020`, and the field's value becomes `20.5`
- **THEN** `Year` still holds `2020`

#### Scenario: Checkbox field of a struct
- **WHEN** a checkbox is bound with `BindField(car, "Used")`, `Used` a `bool` holding `false`, and the user clicks it
- **THEN** `Used` holds `true`

### Requirement: A field write replaces the struct
A write of a field binding SHALL set the signal to a copy of its struct
with only that field changed; a write of the value the field already holds
SHALL change nothing. Every reader of the signal SHALL see the new struct
as after any `Set`, once per write.

#### Scenario: Two fields of one signal
- **WHEN** two inputs are bound to `Model` and `Year` of `car`, a text reads `car`, and the user types in each
- **THEN** `car` holds both typed values, the text shows them, and a shard that takes `car` as its argument is rendered again once per write

### Requirement: Server rendering of a field binding
The server SHALL write the bound field's state from the struct in the
signal: `value` with the text form of the field, or `checked` for a true
`bool`, with the exceptions of `Bind` for elements that have no `value` or
write their own.

#### Scenario: Value from the struct
- **WHEN** a page renders `<input type="number" { BindField(car, "Year")... }/>` with `car` holding `Year` `2020`
- **THEN** the input has `value="2020"`

### Requirement: Field binding checked before serving
`templstack generate` SHALL fail at the call when the signal does not hold
a struct, or a constant field name names no field of the struct or a field
of another type than `Bind` takes, with `BindAt`'s messages, naming
`BindField`. At render the same checks SHALL fail the render, naming
`BindField`, for what generation could not see.

#### Scenario: Misspelt field of a struct
- **WHEN** a template writes `{ BindField(car, "Modle")... }` and the struct has no field `Modle`
- **THEN** generation fails with an error at the field name naming the struct type

#### Scenario: Signal of a scalar
- **WHEN** a template writes `{ BindField(name, "Model")... }` with `name` a `Signal[string]`
- **THEN** generation fails with an error saying that `BindField` needs a signal of a struct

#### Scenario: Struct field name from a variable
- **WHEN** a component calls `BindField(car, name)` with `name` holding `Nope`, a field the struct does not have
- **THEN** the render fails with an error naming `BindField` and the field

### Requirement: Field binding in a Go helper
`BindField` SHALL have forms for Go helpers in package
`github.com/yspoof/templstack/rx/ref`: `ref.BindFieldRef(ctx, s, field,
options...)` and `ref.BindFieldContentRef` for the elements where `Bind`'s
helper is `ref.BindContentRef`. Unrewritten, `BindField` SHALL fail the
render with a message that the call has to stand in a template.

#### Scenario: Field binding in a Go helper
- **WHEN** a Go helper returns `ref.BindFieldRef(ctx, car, "Model")` for a spread on an input
- **THEN** the input is bound like one written with `BindField`

### Requirement: The marker of a field binding
The marker of a field binding SHALL carry the signal as every binding
carries it, then the field's name in a list of one, and the options of
`Bind` after them: `[SIGNAL, [FIELD]] OPTIONS`, a form no other binding
has.

#### Scenario: Field marker content
- **WHEN** a page renders `{ BindField(car, "Model", Lazy)... }`
- **THEN** the marker holds the signal's entry, the list `["Model"]` and the option `lazy`

### Requirement: Field bindings the browser cannot apply are skipped
The browser SHALL skip a field binding, and report it in the console
without the field's name, when the signal does not hold a struct, the list
does not hold one string, the field names no scalar field of the struct,
or the field's type has no binding to the element.

#### Scenario: Forged struct field name
- **WHEN** a marker of a field binding names a field that the signal's struct does not have
- **THEN** the binding is skipped and the console holds a report

### Requirement: Details binding
`{ Bind(signal)... }` on a `<details>`, with a boolean signal, SHALL bind
its open state both ways: the server SHALL write `open` when the signal is
true, the element SHALL follow the signal, and the signal SHALL take the
open state the element has when it reports a toggle, whoever caused it (the
visitor, a named group, a script). The binding's own write SHALL set
nothing new.

#### Scenario: Visitor opens
- **WHEN** a closed `<details { Bind(open)... }>` is on a page with `@Text(open.Get())` and the visitor clicks its summary
- **THEN** the signal holds `true` and the text shows `true`

#### Scenario: Handler closes
- **WHEN** the element is open and a handler runs `open.Set(false)`
- **THEN** the element is closed and the signal holds `false`, set once

#### Scenario: Server writes open
- **WHEN** a page renders `<details { Bind(open)... }>` with `open` holding true
- **THEN** the element has the `open` attribute; with `open` false it has none

### Requirement: A bound details works as a bound checkbox
Where the signal of a bound `<details>` may come from, a signal shared by
several elements and a part of the page rendered again SHALL work as for a
bound checkbox: after a shard update the element shows the signal, which
holds the visitor's state unless the server renders another value for a
signal the visitor left alone since the request. `BindField` and `BindAt`
with a field of a boolean type SHALL bind a `<details>` the same way.

#### Scenario: Two elements on one signal
- **WHEN** two `<details>` without a `name` are bound to one signal and the visitor opens one
- **THEN** both are open

#### Scenario: Named group
- **WHEN** three `<details name="faq">` are bound to three signals, the first is open and the visitor opens the second
- **THEN** the browser closes the first, its signal holds `false` and the second's holds `true`

#### Scenario: Shard rendered again
- **WHEN** a bound `<details>` inside a shard is open because the visitor opened it, and the shard renders again with its signal true
- **THEN** the element is the same element and stays open

#### Scenario: Field of a struct
- **WHEN** a `<details { BindField(panel, "Open")... }>` is on a page and the visitor opens it
- **THEN** `panel` holds a copy of its struct with `Open` true

### Requirement: Details binding refusals
The generator SHALL refuse, at the marker, `Bind` on a `<details>` with a
signal that is not of a boolean type, and `BindField` or `BindAt` there with
a constant field name whose field is not a boolean. It SHALL refuse the
options `Lazy` and `Debounce` on a `<details>`. For a `BindAt` in a generic
component over rows of its type parameter, spread on a `<details>`, the
generator SHALL make the same check at EACH CALL of the component, with the
message of the non-generic bind prefixed by the call: for a constant field
given at the call, passed on through a component, or written in the
component.

#### Scenario: String signal on details
- **WHEN** a template writes `<details { Bind(title)... }>` with `title` a `Signal[string]`
- **THEN** generation fails with `Bind on <details> takes a bool signal: its open state`

#### Scenario: Options on details
- **WHEN** a template writes `<details { Bind(open, Lazy)... }>`
- **THEN** generation fails, saying a details element writes its signal on each toggle

#### Scenario: A generic row bind on details with a field that is no bool
- **WHEN** `Open[R any]` spreads `BindAt(rows, key, f)` on a `<details>` and a template calls `@Open(rows, 1, "Note")`, `@OpenTwice(rows, 1, "Note")` (which passes the field on to `Open`) and `@OpenNote(rows, 1)` (which spreads `BindAt(rows, key, "Note")` on its `<details>`), `Note` a string
- **THEN** generation fails at each call with `BindAt on <details> takes a bool field: its open state` prefixed by the call, as `Open(rows, 1, "Note"): ...`, and `@Open(rows, 1, "Done")` with `Done` a bool builds (`internal/templgen` `TestErrors`, case `genericbindat`)

### Requirement: Element found by its id
`ElementByID(id)` SHALL return an element reference that names the element
with that DOM id when one of its methods is called, so a handler or an
effect function SHALL be able to act on an element of another shard or
render. Every method of a ref that acts on its element SHALL work on it; on
the server they SHALL do nothing, and its `Attr()` SHALL panic, saying to
write `id="..."` on the element.

#### Scenario: Focus back to the opener of another shard
- **WHEN** a dialog in one shard has `on.Close(func() { show.Set(false); ElementByID("loadButton").Focus() })` and `<button id="loadButton">` is in another shard, and the dialog closes
- **THEN** the button has the focus

#### Scenario: Id not in the page
- **WHEN** a handler calls `ElementByID("missing").Focus()` and no element has that id
- **THEN** nothing happens and the focus stays where it was

#### Scenario: Attr on the server
- **WHEN** a render calls `ElementByID("loadButton").Attr()`
- **THEN** it panics with `rx.ElementByID: an element found by its id has no Attr; write id="..." on it`

### Requirement: Forwarded attributes checked beside Class and Style
When an element with `Class` or `Style` spreads a value whose attribute names
the generator does not see, the render SHALL fail if the value carries
`class` beside `Class` or `style` beside `Style`, names compared
case-insensitively. The message SHALL name the element and the attribute,
and say to pass the classes or styles as a parameter given to `Class` or
`Style`. A spread on an element with neither SHALL not be checked.

#### Scenario: Handler forwarded to a busy button
- **WHEN** a component writes `<button { Class("btn", "busy", busy.Get())... } { attrs... }>` and the caller passes `on.Click(fn)`
- **THEN** the button carries the class markers and the click marker, and both work

#### Scenario: Class forwarded beside Class
- **WHEN** the caller passes `templ.Attributes{"class": "x"}` or `templ.Attributes{"CLASS": "x"}` to that component
- **THEN** the render fails with a message that names `<button>` and `class`

#### Scenario: Style forwarded beside Style
- **WHEN** a component spreads `Style(...)` and its parameter, and the caller passes `templ.Attributes{"style": "color: red"}`
- **THEN** the render fails with a message that names `style`

#### Scenario: Joined attributes without class
- **WHEN** the caller passes `Join(on.Click(fn), templ.Attributes{"title": "t"})`, or `Join()`
- **THEN** the render succeeds, with the title and the click marker, or with neither

#### Scenario: Element without Class or Style
- **WHEN** a component spreads its parameter on an element without `Class` and `Style`
- **THEN** the generated code spreads the parameter as templ writes it, unchecked

### Requirement: Whether a toggled element is open
`e.Open()` SHALL be true when the event's `newState` is `open`, false for
any other `newState` text, and, for an event without a text `newState`,
the `open` property of the element the handler is on (a `<details>` in a
browser without `ToggleEvent`); false without either. A handler that does
not call it SHALL read no `open` property.

#### Scenario: Popover closed
- **WHEN** a popover's `on.Toggle(func(e Event) { if !e.Open() { closed.Set(closed.Get() + 1) } })` sees the popover shown and then hidden
- **THEN** `closed` is 1

#### Scenario: Details without ToggleEvent
- **WHEN** a `<details open>` fires a toggle event without `newState`
- **THEN** `e.Open()` is true

### Requirement: Scroll position and size of the handler's element
`e.ScrollLeft()`, `e.ScrollTop()`, `e.ScrollWidth()`, `e.ScrollHeight()`,
`e.ClientWidth()` and `e.ClientHeight()` SHALL return the element's
property of the same name, rounded to an `int`, read from the element the
handler is on the first time the run asks for one of them, then fixed for
that run; 0 for a property the element lacks.

#### Scenario: Scrolled track
- **WHEN** a track 300 pixels wide scrolled to 600.4 runs `on.ScrollEnd(func(e Event) { at.Set(e.ScrollLeft() / e.ClientWidth()) })`
- **THEN** `at` is 2

#### Scenario: Throttled scroll
- **WHEN** an `on.Scroll` handler with `on.Throttle` runs at the end of its delay
- **THEN** it reads the position the element has at that run

### Requirement: Scrolling a container to a child
`ScrollToChild(i)` SHALL scroll only its element, so that the start edge
of its element child number `i`, counted from 0, meets the start edge of
the element's client area on both axes, the right edge when its computed
direction is right to left. It SHALL leave the page's scroll alone, follow
CSS `scroll-behavior`, and do nothing for an index out of range, a child
not rendered or an element not in the page.

#### Scenario: Next slide
- **WHEN** a handler calls `track.ScrollToChild(2)` on a track of 300-pixel slides below the fold
- **THEN** the track's `scrollLeft` becomes 600 and `window.scrollY` is unchanged

#### Scenario: Right to left
- **WHEN** the track is `dir="rtl"` and the handler calls `track.ScrollToChild(1)`
- **THEN** the track's `scrollLeft` becomes -300

#### Scenario: Index out of range
- **WHEN** a handler calls `track.ScrollToChild(9)` on a track of 5 slides
- **THEN** nothing scrolls and nothing is thrown

#### Scenario: Child not rendered
- **WHEN** slide 2 has `display: none` and a handler calls `track.ScrollToChild(2)`
- **THEN** nothing scrolls

### Requirement: Dispatching from an Effect
`Dispatch` in the function of an `Effect` SHALL dispatch its event, as in a
handler, from the element the effect's marker stands in, and in an
`on.SizeChange` handler from that trigger's element, with the limits of a
handler's `Dispatch`. In the handler of a trigger (`on.SizeChange`,
`on.Mount`) and in the function of an `Effect` that is still running after an
update removed its element while it awaited, the event SHALL start where it
does for any handler: at the first node still in the document of the path the
element had when the run started (the effect's element is the one its marker
stands in); an element still connected, or moved elsewhere in the document,
dispatches itself. Such a function is still running when it awaits something
else than a procedure call, a stream, `ui.CopyText` or a resource read, or
when the update did not release the effect's part of the page. One that awaits
one of those four stops there when the removal releases that part, as for a
row removed or a block's content bound anew outside a row rendered one by one
(`browser-runtime`, "Runs the new content starts again stop at the call"), and
dispatches nothing.

#### Scenario: Event from an Effect
- **WHEN** `<main>` holds `@Effect(status.Get(), func(s string) { Dispatch("app:status", s) })` and binds `on.Event("app:status", fn)`, and `status` changes to `done`
- **THEN** the handler of `<main>` reads `done` from `e.Detail()`, and a listener of the window gets the event too

#### Scenario: An Effect whose element was replaced
- **WHEN** an `Effect`'s function awaits a plain promise and then dispatches `app:status` with `done`, and meanwhile the list item holding the effect's element is swapped out of the document, the effect's part not released
- **THEN** the event starts at the element's old parent: the list and the document hear `done` (`browser/test/dispatch.replaced.test.mjs`: `an Effect whose element was replaced during the await dispatches from its old parent`)

#### Scenario: An Effect whose element is still connected
- **WHEN** the same function awaits and nothing replaces its element
- **THEN** the element, the list and the document hear it, in that order (`browser/test/dispatch.replaced.test.mjs`: `an Effect whose element is still connected dispatches from it`)

#### Scenario: A trigger with values whose element was removed
- **WHEN** an `on.SizeChange` handler awaits and the element's row is removed from the list, and the handler then dispatches `app:sized` with `20`
- **THEN** the list and the document hear it `20` (`browser/test/dispatch.replaced.test.mjs`: `a trigger with values whose element was removed during the await dispatches from its old parent`)

#### Scenario: A trigger without values whose element was removed
- **WHEN** an `on.Mount` handler awaits and the element's parent list is removed from `main`, and the handler then dispatches `app:mounted`
- **THEN** `main` hears it (`browser/test/dispatch.replaced.test.mjs`: `a trigger without values whose element was removed during the await dispatches from its old parent`)

### Requirement: Pointer position of the event
`e.ClientX()` and `e.ClientY()` SHALL return the event's `clientX` and
`clientY`, and `e.PageX()` and `e.PageY()` its `pageX` and `pageY`, each
rounded to an `int`, read the first time the run asks for one of them, then
fixed for that run; 0 when the event has no number there. They SHALL work
in handlers of `on.Window` and `on.Document` too.

#### Scenario: Context menu
- **WHEN** a `contextmenu` event at client position 120.4, 80.6 runs `on.ContextMenu(func(e Event) { x.Set(e.ClientX()); y.Set(e.ClientY()) }, on.Prevent)`
- **THEN** `x` is 120 and `y` is 81

#### Scenario: Keyboard event
- **WHEN** a `keydown` handler reads `e.ClientX()`
- **THEN** it is 0

### Requirement: Scrolling an element into view with options
`ScrollIntoView` SHALL call the element's `scrollIntoView` with `block` the
alignment given (`nearest` without one), `inline` `nearest`, and
`behavior` `smooth` with `Smooth` unless the visitor prefers reduced
motion; otherwise it SHALL pass no `behavior`, so the CSS
`scroll-behavior` of the scrolled boxes decides.

#### Scenario: Centred and smooth
- **WHEN** a handler calls `item.ScrollIntoView(AlignCenter, Smooth)`
- **THEN** the element's `scrollIntoView` gets `{ block: "center", inline: "nearest", behavior: "smooth" }`

#### Scenario: No options
- **WHEN** a handler calls `item.ScrollIntoView()`
- **THEN** the element's `scrollIntoView` gets `{ block: "nearest", inline: "nearest" }`

#### Scenario: Reduced motion
- **WHEN** the visitor prefers reduced motion and a handler calls `item.ScrollIntoView(AlignCenter, Smooth)`
- **THEN** the element's `scrollIntoView` gets `{ block: "center", inline: "nearest" }`

### Requirement: Fullscreen
`RequestFullscreen` SHALL call the element's `requestFullscreen`, and
`ui.ExitFullscreen()` SHALL call the document's `exitFullscreen` while an
element is in fullscreen and do nothing otherwise. A refusal of the browser
(no user activation, fullscreen not allowed) SHALL leave no unhandled
rejection and SHALL not stop the handler; development mode SHALL log a
refused `RequestFullscreen` once per ref.

#### Scenario: Refused request
- **WHEN** a handler calls `stage.RequestFullscreen()` without a user activation
- **THEN** the page has no unhandled rejection and the handler's next statement runs

#### Scenario: Exit while not in fullscreen
- **WHEN** a handler calls `ui.ExitFullscreen()` with no element in fullscreen
- **THEN** nothing happens and nothing is thrown

### Requirement: Where the event started
`e.TargetMatches(selector)` SHALL be true when the event's target as the
handler's element sees it (the host of a shadow root the event came from; a
text node's parent element) or one of its ancestors matches the selector,
below the element the handler is on, which does not count; for a window or
document handler every ancestor counts. It SHALL be read the first time the
run asks and an invalid selector SHALL make the handler fail.

#### Scenario: Button inside a list
- **WHEN** a list's click handler asks `e.TargetMatches("button")` for a click on a span inside a button of the list
- **THEN** it is true

#### Scenario: The list itself
- **WHEN** the list is a `<menu class="x">` and the handler asks `e.TargetMatches(".x")` for a click on empty space of the list
- **THEN** it is false

#### Scenario: Inside a custom element
- **WHEN** a list's click handler asks `e.TargetMatches("my-item")` for a click on a button inside the open shadow root of a `<my-item>` of the list
- **THEN** it is true, and `e.TargetMatches("button")` is false

### Requirement: Going back or elsewhere
`ui.BackOr(to)` SHALL go back one entry when the browser has an earlier
entry of the page's session to go back to, and otherwise navigate to `to`
replacing the current entry, as `ui.Replace(to)`. With the Navigation API
the earlier entry SHALL be `navigation.canGoBack`, and the back SHALL be the
frame's own (`navigation.back()`); without it, an earlier entry the runtime
made in place, so that from an entry the application made the destination
is shown.

#### Scenario: Opened directly
- **WHEN** a page opened by its address calls `ui.BackOr("/list")`
- **THEN** the page `/list` replaces it

#### Scenario: Reached from the list
- **WHEN** the visitor came from `/list` by a link followed in place and the page calls `ui.BackOr("/list")`
- **THEN** the browser goes back one entry

#### Scenario: An entry of the application
- **WHEN** the first entry holds a state of the application, the visitor follows a link in place and goes back, and the page calls `ui.BackOr("/list")` without the Navigation API
- **THEN** the page `/list` replaces that entry

### Requirement: Data of the matched element
`e.TargetData(selector, name)` SHALL be the `data-NAME` attribute of the
element `e.TargetMatches(selector)` would match, "" when there is none or
it has no such attribute.

#### Scenario: Row of a delegated click
- **WHEN** a list's click handler asks `e.TargetData("li", "key")` for a click on a button inside `<li data-key="7">`
- **THEN** it is `7`

### Requirement: Pointer facts of the event
`e.PointerType()` SHALL be the event's `pointerType`, "" for an event
without one; `e.Button()` and `e.Buttons()` the event's `button` and
`buttons`, 0 for an event without them.

#### Scenario: Pen press
- **WHEN** a `pointerdown` of a pen with the tip down reaches `on.PointerDown(func(e Event) { ... })`
- **THEN** `e.PointerType()` is `pen` and `e.Buttons()` is 1

### Requirement: Popover anchored to an element
`ShowPopoverAt(anchor)` SHALL show the popover with the anchor's element as
its source where the browser takes one, and SHALL show it unanchored where
it does not or the anchor has no element in the page.

#### Scenario: Anchored
- **WHEN** a handler calls `menu.ShowPopoverAt(opener)` in a browser with the `source` option
- **THEN** the menu is open and its CSS `position-anchor: auto` places it at the opener

#### Scenario: Anchor gone
- **WHEN** the anchor's element is not in the page
- **THEN** the popover opens without a source

### Requirement: Scrolling a container to a child with options
`ScrollToChild(i, options...)` SHALL place the child at the start, centre,
end or nearest edge of the element's client area on both axes, by its
alignment, scroll only the element, and scroll smoothly with `Smooth`
unless the visitor prefers reduced motion.

#### Scenario: Centred inside a panel
- **WHEN** a handler calls `panel.ScrollToChild(5, AlignCenter)` on a panel inside a scrolled page
- **THEN** the child is centred in the panel within one pixel and the page's scroll is unchanged

### Requirement: A keyed timer
`ui.AfterKeyed(key, d, fn)` SHALL run its function once, `d` after the last
call with the key from any handler of the page; an `Effect` or a trigger its
content runs again shares the key within its part of the page. Leaving the
page or releasing the part SHALL cancel it. A keyed row of a block's `for`
bound anew whose `Effect`s' runs go on (`browser-runtime`,
"Runs the new content starts again stop at the call") is not released for them:
their keys stay with the row and their pending timers SHALL run.

#### Scenario: Three handlers, one timer
- **WHEN** `on.Wheel` and `on.KeyDown` handlers call `ui.AfterKeyed("hold", 3*time.Second, fn)` 2 s apart
- **THEN** `fn` runs once, 3 s after the second call

#### Scenario: A key shared across a re-bind
- **WHEN** one `Effect` of a row calls `ui.AfterKeyed` with a key, the row is bound anew, and another `Effect` of the row calls it with the same key before the delay ends
- **THEN** only the second function runs

### Requirement: Focusing a match inside an element
`focusFirst(selector)` SHALL focus the first element below the ref's element,
in document order, that matches the selector and can take the focus when
the call runs; `focusLast` SHALL focus the last. An element that is hidden,
disabled, or inert, or inside one that is, SHALL NOT take it. When none
can, nothing SHALL happen.

#### Scenario: First visible item
- **WHEN** a menu's first item is hidden and `focusFirst` runs
- **THEN** the second item has the focus

#### Scenario: Disabled and inert items
- **WHEN** the first matches are disabled or inside an inert element
- **THEN** the first match outside both has the focus

#### Scenario: Last item
- **WHEN** `focusLast` runs and the last match is hidden
- **THEN** the last match that is not hidden has the focus

#### Scenario: No match
- **WHEN** no match can take the focus
- **THEN** the focus stays where it was

#### Scenario: Match outside the element
- **WHEN** an element outside the ref's element matches
- **THEN** it does not take the focus

#### Scenario: Selector the browser cannot parse
- **WHEN** `focusFirst` runs with such a selector
- **THEN** the call fails and development mode logs it once

### Requirement: Open state before the toggle
`e.Open()` in an `on.BeforeToggle` handler SHALL be the state the element
goes to, true for open, as the event's `newState` says.

#### Scenario: Popover shown
- **WHEN** a popover is shown and its beforetoggle handler reads `e.Open()`
- **THEN** it is true, and false when the popover is hidden

### Requirement: Style empty at render
A `Style` without static declarations whose values are all empty SHALL
write no `style` attribute, so a strict style policy reports no violation
for it, nor for a value a handler sets later.

#### Scenario: Empty at render, set by a handler
- **WHEN** such an element's handler sets a value under a strict policy
- **THEN** the element shows it and the browser reports no violation

### Requirement: An option's value as a bound select reads it
The option a bound select marks SHALL be found by value. An option with a
`value` attribute, `value="text"` or `value={ v }` with `v` of type `string`
or `int` (or a type based on one), SHALL be compared exactly as written, with
no space stripped. The text of a constant `value` SHALL be read as the
browser reads an attribute's character references, on the server's mark, in
the browser's block and in the control alike: a reference complete with its
`;` is decoded, and a legacy named reference without the `;` (`&copy`) is
decoded unless an ASCII letter, a digit or `=` follows it, in which case it
stays as written (`value="?a=1&copy=2&amp;b"` is the text `?a=1&copy=2&b`); before the references the input stream's newlines and NULs are read as the browser's
tokenizer reads them, a CRLF and a lone CR as an LF and a NUL as U+FFFD, but not those a numeric reference writes (`&#13;`, `&#0;`). An option without a `value` attribute SHALL be compared by
its text, stripped and collapsed as HTML does. An `int` SHALL compare by its
text form. When two options hold the value, the first SHALL be marked. The
generator SHALL rewrite the options it can see inside the bound select,
also through `if`, `for`, `switch`, `<optgroup>` and the children given to a
component, so a template writes plain options.

#### Scenario: A constant value as written
- **WHEN** a select is bound to `" a "` and its options are `value="a"`, `value=" a "`, `value="a b"` and `value=""`
- **THEN** only the option `value=" a "` is marked, and bound to `""` only `value=""` is (`rx/ref` `TestOptionSelectedRefIsExact`; `browser` `boundSelect.test.mjs`, "an option with a constant value compares it as written")

#### Scenario: A reference in a constant value
- **WHEN** a select is bound to `?a=1&copy=2&b` and an option writes `value="?a=1&copy=2&amp;b"`
- **THEN** that option is marked on the server and in the browser's block, and the text read is `?a=1&copy=2&b`; `&copy=2` and `&copy2` stay as written, `&copy;` and `&copy ` give `©`, `&amp;=` gives `&=`, `&notit;` stays and `&not;it` gives `¬it` (`internal/templgen` `TestBoundSelectAttrValue`, `TestGolden` case `boundselect`, the option `legacy`; `internal/coherence/blocks` `TestBlocksCoherence`, case `BoundSelects`, the value `?a=1&copy=2&b`)

#### Scenario: Newlines and NULs in a constant value
- **WHEN** a constant `value` is `a`, a CRLF, `b`; `a`, a CR, `b`; `a`, a CR, a CRLF, `b`; `a`, a NUL, `b`; `&#13;` then a CRLF; and `&#0;`
- **THEN** the text read is `a`, an LF, `b`; `a`, an LF, `b`; `a`, two LFs, `b`; `a`, U+FFFD, `b`; a CR (the reference's) then an LF (the CRLF's); and U+FFFD (`internal/templgen` `TestBoundSelectAttrValue`)

#### Scenario: A text as HTML reads it
- **WHEN** a select is bound to `sky blue` and an option without a `value` has the text `\n sky\n\t blue `
- **THEN** that option is marked, and `red` is not (`rx/ref` `TestOptionTextRef`; `browser` `boundSelect.test.mjs`)

#### Scenario: A number
- **WHEN** a select is bound to `2` and its options hold the `int` values `1` and `2`
- **THEN** the option `2` is marked (`rx/ref` `TestOptionValueRefOutsideABoundSelect`; `browser` `boundSelect.test.mjs`)

#### Scenario: A duplicate
- **WHEN** two options of a bound select hold the bound value
- **THEN** only the first is marked, on both sides (`rx/ref` `TestOptionValueRefMarksTheFirstMatch`; `browser` `boundSelect.test.mjs`; `internal/coherence/blocks` `TestBlocksCoherence`)

#### Scenario: Options in conditions and loops
- **WHEN** a bound select holds options in an `if`, a `for`, a `switch`, an `<optgroup>`, children given to a component, and `value={ n }` of an `int`
- **THEN** each is rewritten to mark itself (`internal/templgen` `TestGolden` case `boundselect`)

### Requirement: The author writes no selected on a bound select
An option of a select bound with `Bind`, `BindAt` or `BindField` that has a
`selected` of the author's, plain, `selected="selected"`, `selected?={ … }` or
inside a conditional attribute, SHALL fail generation with `remove selected
from this option: the binding of its select marks the option whose value the
select holds`. A select that is not bound, and a `<select multiple>` with a
binding (which a binding does not take), SHALL keep the `selected` the author
writes; so does a select with a form's `Field`, which marks its options by the
rules of capability `forms` (requirements "The author's selected in a form's
select is its initial state" and "A form's multiple select shows what was
sent"). A `selected` that a spread
(`{ attrs... }`) brings cannot be seen by the generator and is not checked.

#### Scenario: Selected on a bound select
- **WHEN** an option of a bound select has `selected`, `selected?={ on }`, `selected="selected"` or `if on { selected }`
- **THEN** generation fails at each, with that message (`internal/templgen` `TestErrors` case `boundselect`)

#### Scenario: A select that is not bound
- **WHEN** an option of a select with no binding and no form's `Field`, or of a `<select multiple>` with a binding, has `selected` or `selected?={ … }`
- **THEN** the generated code keeps it as written (`internal/templgen` `TestGolden` case `boundselect`)

### Requirement: Options a component makes
`{ OptionValue(v)... }`, with `v` of type `string` or `int` (or a type based on
one), spread alone on an `<option>`, SHALL write `value` with `v`'s text form
and, inside a bound select whose value is `v` and when no option before it
held that value, `selected`. Outside a bound select it SHALL write `value`
only. The option SHALL NOT also write its own `value` or `selected`, and
`OptionValue` SHALL NOT be spread on another element. A component called
inside a select in a page the browser renders SHALL mark its options the same
way.

#### Scenario: Options of a component
- **WHEN** a component writes `<option { OptionValue(c)... }>{ c }</option>` for each choice and a bound select with the same choices places it
- **THEN** the first option that holds the bound value is marked, on the server and in a browser render, and one placed outside a select writes `value` alone (`rx/ref` `TestOptionValueRefOutsideABoundSelect`; `internal/templgen` `TestGolden` case `boundselect`; `internal/coherence/blocks` `TestBlocksCoherence`)

#### Scenario: Written beside its own attributes
- **WHEN** an option writes `OptionValue(c)` on a `<div>`, or beside `value="x"` or `selected`
- **THEN** generation fails, saying `OptionValue` is spread directly on an option, or that the option takes its value or its selected from `OptionValue` (`internal/templgen` `TestErrors` case `optionvalue`)

### Requirement: An option whose value the generator cannot follow
An option of a select with a binding or a form's `Field` (also a `<select
multiple>` with a form's `Field`: capability `forms`, requirement "A form's
multiple select shows what was sent") SHALL write its value as `value="text"`
or `value={ expr }` of type `string` or `int`, once and outside a condition, or
else have no `value` and as content one text or one `{ expr }` of such a type
that is safe to evaluate twice, because the mark evaluates it again as the
text: any expression that calls nothing, as the condition of a checkbox's
`disabled?={ cond }` (constants, identifiers, selectors, unary operators other
than a receive, binary operators, index expressions, a dereference `*p` and
conversions to a basic type, over operands that are themselves such). A call
SHALL be refused, with the way out in the message: `an option of a select with a
binding or a form's Field without a value attribute evaluates its text twice,
for its mark and as text, so the text calls nothing: write {{ t := label(c) }}
before the option and { t } as its text, or value={ … }`. A `value` of another
type SHALL be refused with `the value of an option of a select with a binding
or a form's Field has type float64: write a string or an int, whose text the
select compares: value={ int(v) } for another integer type, a string you
format for any other` (the type named as written). Anything else SHALL fail
generation, an option with other content asking for `value="text"` or
`value={ … }`. A `value={ … }` that reads state
on an option outside a block SHALL be written once, and generation SHALL warn
that it does not follow the state and advise writing the options in a block
inside the select.

#### Scenario: Values and contents refused
- **WHEN** a bound select has `value?={ on }`, `if on { value="f" }`, `value={ price }` of a `float64`, `<option>h <b>bold</b></option>`, `<option>{ price }</option>`, `<option>{ next() }</option>` or `<option>{ xs[len(xs)-1] }</option>`
- **THEN** generation fails at each: the first with `an option of a select with a binding or a form's Field writes its value as value="text" or value={ expr }`, the second with `... writes its value once, outside a condition`, the third and the fifth with `the value of an option of a select with a binding or a form's Field has type float64: write a string or an int, whose text the select compares: value={ int(v) } for another integer type, a string you format for any other`, the fourth with `... whose text is more than one text or one { expr } needs a value attribute: value="text" or value={ expr }`, the last two with the text below; and `<option>{ xs[i] }</option>` is accepted (`internal/templgen` `TestErrors` case `boundselect`, its errors at `bad.templ:14:11` to `20:13`)

#### Scenario: A text that calls something
- **WHEN** a bound select has `<option>{ next() }</option>`, `<option>{ xs[len(xs)-1] }</option>`, `<option>{ "x" + next() }</option>` or `<option>{ string(rune(len(xs))) }</option>`
- **THEN** generation fails at each with `an option of a select with a binding or a form's Field without a value attribute evaluates its text twice, for its mark and as text, so the text calls nothing: write {{ t := label(c) }} before the option and { t } as its text, or value={ … }` (`internal/templgen` `TestErrors` case `boundselect`, its errors at `bad.templ:19:13`, `20:13`, `22:13` and `23:13`)

#### Scenario: A text that is an expression without a call
- **WHEN** a bound select has options whose text is `prefix + c.Name` in a `for`, `names[i]`, `*p`, `string(cats[i].Kind)` and `prefix + "-" + names[i+1]`
- **THEN** each option is marked by its text evaluated again, in the generated code (`internal/templgen` `TestGolden`, `testdata/golden/boundselect/selects.templ` `Expressions`), and the option whose text the signal holds is the one marked selected, on the server and in the browser alike (`internal/coherence/blocks` `TestOptionTextMarks`, `TestBlocksCoherence`, the case `OptionTexts`)

#### Scenario: A reactive value
- **WHEN** an option outside a block of a bound select writes `value={ extra.Get() }`
- **THEN** generation warns that it reads state but is rendered once on the server, with `an option's value in a select with a binding or a form's Field is written once: to follow the state, write the options in a block inside the select, a for over the signal's list` (`internal/templgen` `TestWarnings` case `boundselect`)

### Requirement: Options of a block inside a bound select are not marked
An option made inside a block nested in a bound select (an `if` or a `for`
over state there) SHALL be marked on neither side, because the browser renders
the block again alone, where it sees no select; as the page starts the
binding shows the value. A select inside a block SHALL mark its own options.
Options that arrive later, from a block or a shard inside the select rendering
again, SHALL NOT make the binding write the select's value again: the update
itself shows the signal's option, as `shards` "A select keeps the visitor's
choice, else follows the server" says.

#### Scenario: A block inside the select
- **WHEN** a bound select holds an option and, in a block, an option of the same value
- **THEN** the option outside the block is marked and the block's is not, on both sides, and a select written inside the block marks its own (`rx/ref` `TestOptionValueRefInABlock`; `browser` `boundSelect.test.mjs`, "an option of a block inside a bound select is not marked"; `internal/coherence/blocks` `TestBlocksCoherence`, case `BoundSelects` and view `BoundSelectBlocks`)

### Requirement: Modifier keys of the event
`e.CtrlKey()`, `e.ShiftKey()`, `e.AltKey()` and `e.MetaKey()` SHALL be true
when the event's `ctrlKey`, `shiftKey`, `altKey` and `metaKey` is the boolean
`true`, and false otherwise: for an event without the member, for a member of
another value, and on the server. The four SHALL be read from the event once
per run of the handler, at the first call of any of them. They read the event,
not an element, so a handler of `on.Window` or `on.Document` may call them.

#### Scenario: A modified click
- **WHEN** an event with the control and shift keys held and a key event with the shift key held reach a handler
- **THEN** `e.CtrlKey()` and `e.ShiftKey()` are true for the first and `e.ShiftKey()` alone for the second, the others false, and the event's members are read once for several calls (`browser/test/handlers.test.mjs`)

#### Scenario: An event without modifier keys, and a forged one
- **WHEN** an event without the members, and one whose `ctrlKey` is `"yes"`, `1`, an object or an array, reach a handler
- **THEN** each of the four is false (`browser/test/handlers.test.mjs`)

#### Scenario: On the server
- **WHEN** the four methods are called on the server's `Event`
- **THEN** each is false (`rx` `TestEventModifiersOnTheServer`)

### Requirement: Derived value over a form
The expression of a `Derived` SHALL be able to read `Error`, `Failed`,
`Pending` and `Values` of a form or of a form instance, and the render SHALL
NOT fail for it. The derived value's captures SHALL carry the form as a
marker's do, with the errors of the failed submission the render shows, also
when a second derived value reads the first. The server and the browser SHALL
render it alike, on a fresh page and after a failed submission of the form or
of the instance, `Values` in the browser reading the submitted input that the
page's table carries. In the browser it SHALL follow the form's errors,
pending and failed state in place, with and without a signal table.

A span that shows a derived value computed from a form whose outcome the page
shows SHALL count in the frame digest, also when the outcome holds no errors.
The outcome of another instance SHALL NOT make it count.

#### Scenario: Derived value that reads a form's error
- **WHEN** a template writes `{{ d := Derived(ctx, signup.Error("Email")) }}`, shows a second derived value over `d`, and renders fresh or for a failed submission, of the form or of the instance `signup.At("7")`
- **THEN** the render succeeds and the capture is `["NAME",ERRORS]` or `["NAME","7",ERRORS]`, `ERRORS` being empty unless the shown submission is that instance's

#### Scenario: Block rendered in the browser
- **WHEN** a block shows values derived from `Error`, `Failed` and `Values` of a form and of an instance, and the browser renders it from the block's captures, fresh, after the form failed and after the instance failed
- **THEN** its markup is the server's

#### Scenario: Page view
- **WHEN** a page with such derived values renders fresh, after a failed submission of the form and after one of the instance
- **THEN** the view renders what the server rendered

#### Scenario: Submission in place
- **WHEN** derived values over `Error` and over `Pending` and `Failed` are shown, inline or from the signal table, for a form or for an instance, and it is submitted by the runtime
- **THEN** they show the pending state, then the errors of a 422 answer; an edit of the field clears its error; a request answered 500 shows `status 500`

#### Scenario: Values of the shown submission
- **WHEN** the page's table carries the input of a failed submission of the instance and a derived value reads its `Values`
- **THEN** the derived value is computed from that input

#### Scenario: Submitted value counts in the frame
- **WHEN** a layout shows, beside URL state or live state, a derived value over a form's `Values`, and two failed submissions of that form differ in the value sent
- **THEN** the two frame digests differ

#### Scenario: Form without an outcome
- **WHEN** a layout shows such a derived value beside URL state, no submission failed, and two requests differ in the URL state alone
- **THEN** the two frame digests are equal

#### Scenario: Outcome without errors and another instance
- **WHEN** a span shows a derived value over URL state and a form instance, and the page shows that instance's outcome, with or without errors
- **THEN** the span counts in the frame digest, and a span over another instance of the form does not

### Requirement: Reading a detail against a type
`DetailOf(e, fallback)` SHALL return the event's detail as a value of the
fallback's type when its JSON text matches that type exactly, keyed by Go field
names with every field present and no other, and SHALL otherwise return the
fallback whole, also when the detail holds anywhere a value without a JSON form
(NaN, an infinity, `undefined`, a function or a symbol), whatever the type, or
the text of NaN or of an infinity where a float64 is declared. No report is
made.

For a string or a pointer to a string the detail SHALL be the text itself when
it is a text, of any length. For every other type the detail SHALL be read
through its JSON text, taken when the handler calls `DetailOf`, and only the
data parsed from that text SHALL be matched: a struct is an object keyed by its
Go field names, every field present and no other, in any order; a slice is an
array, never `null`; a pointer inside it takes `null` for nil, or the value; a
bool is a boolean; an int is a whole number up to 2^53-1 either way, or its
canonical decimal text inside 64 bits; a float64 is a finite number or its
text. An event without a detail or with `null`, a detail with no JSON text (a
cycle, a `BigInt`, a getter or a `toJSON` that throws) and one whose JSON text
is over 65536 UTF-16 units SHALL give `fallback`.

What `DetailOf` returned SHALL NOT change when the script changes its object
afterwards. On the server `DetailOf` SHALL return `fallback`.

#### Scenario: A struct that fits
- **WHEN** a script dispatches `app:state` with `{ State: "paired", Peer: "Galaxy de Ana", LAN: true, Code: "4821" }` and a window handler reads it with `DetailOf` as a struct of those four fields
- **THEN** the handler gets the struct with those values (`browser/test/detail.test.mjs`: `a detail that fits its type is the Go value`; `browser/e2e` `TestStructuredDetailsInTheBrowser`)

#### Scenario: Numbers, slices and pointers at any depth
- **WHEN** the detail `{ N: 3, R: 0.5, S: [{ T: "a" }, { T: "b" }], P: 4, Q: null }` is read as a struct of an int, a float64, a slice of structs, an `*int` and a `*string`
- **THEN** the value holds those numbers and texts, `P` points to 4 and `Q` is nil (`detail.test.mjs`: `a detail that fits its type is the Go value`)

#### Scenario: A class instance in another order
- **WHEN** the detail is an instance of a script's class whose own fields are the struct's, set in another order
- **THEN** it reads as the struct (`detail.test.mjs`: `a detail that fits its type is the Go value`)

#### Scenario: A detail that differs
- **WHEN** the detail lacks a field, has one more, has its keys in lower case, holds `"true"` for a bool or `undefined` for a field, or is an array, the struct's JSON as a text, a number, a function, a symbol, `null`, `undefined` or absent
- **THEN** `DetailOf` returns `fallback` itself (`detail.test.mjs`: `a detail that differs anywhere gives the fallback itself`; `TestStructuredDetailsInTheBrowser` for a wrong type and missing fields)

#### Scenario: A detail without JSON text
- **WHEN** the detail holds itself, a getter that throws, a `toJSON` that throws or a `BigInt`
- **THEN** `DetailOf` returns `fallback` and the handler does not fail (`detail.test.mjs`: `a detail that differs anywhere gives the fallback itself`)

#### Scenario: A value without a JSON form
- **WHEN** the detail is, or holds in a slice or a struct, NaN, an infinity, `new Number(NaN)`, `undefined`, a function, a symbol or a `toJSON` giving `undefined`, or is an array with a hole, and it is read as a type of pointers
- **THEN** `DetailOf` returns `fallback`, while `[null, 1]` reads as nil and 1 (`detail.test.mjs`: `a value without a JSON form gives the fallback, for a pointer too`)

#### Scenario: The text of a float64 that is not finite
- **WHEN** the detail, or a float64 field, is `"NaN"`, `"Infinity"` or `"-Infinity"`
- **THEN** `DetailOf` returns `fallback`, while a string field holds the word, `"1.5"` reads 1.5 and `"-0"` reads -0 (`detail.test.mjs`: `a float64 is finite, also as a text`)

#### Scenario: A Proxy
- **WHEN** the detail is a Proxy of a fitting object, and then a revoked Proxy
- **THEN** the first reads as a plain struct that is no Proxy and the second gives `fallback` (`detail.test.mjs`: `a detail of another shape or behaviour is read as its JSON, or not at all`)

#### Scenario: toJSON
- **WHEN** the detail has a `toJSON` that returns a fitting object, and then a fitting object's `toJSON` returns `1`
- **THEN** the first reads as that object and the second gives `fallback` (the same test)

#### Scenario: Other shapes
- **WHEN** the detail has an own `constructor` beside the fields, holds `0` or `1` for a bool, or is an object with numbered keys where a slice is declared
- **THEN** `DetailOf` returns `fallback` (the same test)

#### Scenario: A detail getter
- **WHEN** the event's `detail` is a getter that gives another value each time, and a handler reads it twice
- **THEN** both reads give the first value and the getter ran once (`detail.test.mjs`: `a handler sees one detail, whatever the event's getter gives next`)

#### Scenario: A click's detail
- **WHEN** a handler of a click whose `detail` is `2` reads it as an int and as a struct
- **THEN** the int is 2, the struct read gives `fallback` and `e.Detail()` is empty (`detail.test.mjs`: `a click's detail reads as an int, and as no struct`)

#### Scenario: A field named as a prototype
- **WHEN** the detail was parsed from JSON with a `__proto__` key, in place of a field or beside all of them
- **THEN** `DetailOf` returns `fallback` and no prototype changes (`detail.test.mjs`: `a detail that differs anywhere gives the fallback itself`)

#### Scenario: The forms of an int
- **WHEN** the detail, or a struct's int field, is `5`, `-0`, `"5"`, `"9223372036854775807"` or `9007199254740991`
- **THEN** it reads as 5, 0, 5, the largest int and 2^53-1, while `9007199254740992`, `1.5`, `"05"`, `"9223372036854775808"`, `""`, `NaN` and `true` give the fallback (`detail.test.mjs`: `an int is a safe whole number, or its decimal text`)

#### Scenario: A string
- **WHEN** `DetailOf(e, "")` reads a text over 65536 units, a lone surrogate, a number, an object or an event with `null`
- **THEN** it returns what `e.Detail()` returns (`detail.test.mjs`: `DetailOf of a string is e.Detail(), of any length`)

#### Scenario: The limit of the JSON text
- **WHEN** a slice of one string is read and the detail's JSON text is 65536 units long, then one more
- **THEN** the first reads and the second gives the fallback (`detail.test.mjs`: `a detail is read up to the limit of its JSON text`)

#### Scenario: The script changes its object later
- **WHEN** a script changes a field and a list of the detail object after `DetailOf` read it
- **THEN** the value read is unchanged (`detail.test.mjs`: `what DetailOf returns does not follow the script's object`)

#### Scenario: On the server
- **WHEN** server code calls `DetailOf(e, fallback)`
- **THEN** it returns `fallback` (`rx` `TestDetailOfOnTheServer`)

### Requirement: A structured detail is dispatched as plain data
`Dispatch` of a value that is not a text SHALL give the event new plain data of
its own as detail: a struct an object keyed by its Go field names, a slice an
array, an int a number, a bool and a float64 themselves, a pointer its value
and a nil pointer `null`. What a listener changes in it SHALL change nothing of
the handler's value. An int beyond 2^53-1 either way, at any depth, SHALL make
the handler fail at the call, and SHALL NOT be sent as a text. `DetailOf` of
the same type SHALL read back what `Dispatch` sent, except that a detail holding
NaN or an infinity gives the fallback, as does a nil pointer that is the whole
detail, and `-0` comes back as `0`.

#### Scenario: A plain object
- **WHEN** a handler dispatches a struct with an int, a float64, a bool, a nil pointer and a slice of structs
- **THEN** the listener gets plain objects and an array with the Go field names, numbers and `null`, a new one for each event, and changing it leaves the handler's value as it was (`browser/test/detail.test.mjs`: `rx.Dispatch of a structured value sends plain data of its own`)

#### Scenario: A page's script hears it
- **WHEN** a button's handler dispatches `app:track` with a struct of an int, a nil `*string` and a slice of strings, and a script listens on the document
- **THEN** the script reads `{"ID":7,"Title":null,"Tags":["a","é"]}` (`browser/e2e` `TestStructuredDetailsInTheBrowser`)

#### Scenario: Read back by another handler
- **WHEN** one handler dispatches a struct and a window handler reads it with `DetailOf` as the same type
- **THEN** its signal holds an equal struct (`detail.test.mjs`: `a dispatched struct comes back equal through DetailOf`)

#### Scenario: An int a number cannot hold
- **WHEN** a handler dispatches a struct whose slice holds 2^53
- **THEN** the call fails with `rx.Dispatch of app:x: the int 9007199254740992 is beyond 2^53-1, which a JavaScript number cannot hold; send it as a string` (`detail.test.mjs`: `rx.Dispatch fails for an int a number cannot hold, and never sends it as a text`)

#### Scenario: On the server
- **WHEN** server code calls `Dispatch("app:state", v)` with `v` a struct
- **THEN** it panics and the message names `rx.Dispatch` (`rx` `TestDispatchOfAStructOnTheServerPanics`)

### Requirement: Detail types are checked at generation
The type of `DetailOf` and of the detail of `Dispatch` SHALL be one that
travels to the browser: a bool, int, float64 or string, a pointer to one, or a
struct or a slice of such values. `templstack generate` SHALL refuse any other
type, naming the call and the type, and SHALL refuse more than one detail, a
slice of details included.

#### Scenario: Types that travel
- **WHEN** handlers call `DetailOf` with a struct, a nested struct, a slice, a nil slice, a string and an int, and `Dispatch` with a struct, a slice, an int, a float64, a bool and a `*string`, in an `Effect`'s function too
- **THEN** generation succeeds (`internal/transpile` `TestDetailSources`)

#### Scenario: A detail type refused
- **WHEN** a handler dispatches a `map[string]int`, a `func()`, an `any`, a `nil`, an `int64` or a struct with an unexported field
- **THEN** generation fails with `rx.Dispatch with a detail of type` and the type, as `rx.Dispatch with a detail of type map[string]int is not supported`; for `int64` it adds `use int and convert at the boundary`, and for the struct it names the unexported field (`internal/transpile` `TestRejected`)

#### Scenario: A type of DetailOf refused
- **WHEN** a handler calls `DetailOf` of a `map[string]int`, a `func()`, an `any`, an `int64`, a struct with an unexported field or a pointer to a struct
- **THEN** generation fails with `rx.DetailOf of type` and the type, as `rx.DetailOf of type *rejected.User is not supported` (`internal/transpile` `TestRejected`)

#### Scenario: More than one detail
- **WHEN** a handler calls `Dispatch("app:x", "a", "b")` or spreads a slice into the detail
- **THEN** generation fails with a message holding `at most one detail` (`internal/transpile` `TestRejected`)
