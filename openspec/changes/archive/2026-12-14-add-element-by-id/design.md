# Design

## Context

A ref (`Ref(ctx)`) is numbered like a signal, scoped to its render and
shard instance, and reaches a handler as a capture of type `r` decoded with
the page context (`browser/wire.js`). A handler cannot name an element of
another render. Translated code reaches the runtime only through its
captures and through `$`, the namespace of `browser/expr.js`, which has no
page context.

## Goals / Non-Goals

**Goals:** act on an element of another shard or render from a handler or an
effect function, with the methods of a ref, and nothing else of the element.

**Non-Goals:** ids computed at run time; reading from the element; holding
the found element in a variable.

## Decisions

### 1. `ElementByID(id string) ElementRef`

It returns an `ElementRef` so that every method of a ref is there with no
second list. On the server the methods do nothing, as a ref's. `Attr()`
panics: the element names itself with `id="..."`. Rejected: a new type with
its own twelve methods (a copy of the list) and a method on `ElementRef`.

### 2. The id is template text

The generator accepts only a constant string, of at least one character and
no space (an id with a space can never match an `id` attribute). It reaches
the JavaScript through the string literal translation, quoted and escaped,
never through a payload: a visitor's value can never choose the element. The
call must be the receiver of a method call written at once; a variable, a
capture or an argument is refused, so the result never travels.

### 3. Translation: `$.byID("loadButton").focus()`

`$` is the namespace of `browser/expr.js`; one line re-exports `byID` from
`browser/refs.js`, as `dispatch` is re-exported. No capture is added. Like a
ref's method call it acts on the page, so it is refused outside a handler or
an effect function and in a package function (pure, as navigation is).

### 4. Runtime: the page document, looked up at each call

`byID(id)` returns the object of the ref methods over the shared method
table, whose element is `getElementById(id)` of the global `document` at
each call. The runtime keeps one document per tab: client navigation adopts
the new body into it (`navigatePage.js`), so the global document is the
page's. Two elements with one id: `getElementById` returns the first in
document order. An absent or unconnected element does nothing; development
mode (`readDev` of the document, from `browser/bind.js`) logs it once per id
and method, through the same `say` as a ref's missing method. The import of
`bind.js` by `refs.js` closes a cycle that is safe: both use the other's
exports only when called, never while the modules load. Refs keep their
behaviour: silent when their element is absent.

### 5. Server code outside handlers

The generator refuses an `ElementByID` call in a template's Go code that is
not inside a function literal or a translated marker call, with the message
of acting on an element outside a handler, or the one for using its result
otherwise. Inside a function literal the translation checks it when a
handler reaches it.

## Risks / Trade-offs

- An id that is in no page is a typo the generator cannot see: development
  mode logs it at the first call.
- The global `document` makes node tests set `globalThis.document` for the
  id form.
