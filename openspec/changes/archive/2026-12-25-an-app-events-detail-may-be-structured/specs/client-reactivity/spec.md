## ADDED Requirements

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

## MODIFIED Requirements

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
