# Design

## Context

`BindAt(rows, key, "Field")` (`add-keyed-bind`) binds a form field to one
field of one row of a slice signal. Its layers: the marker function
`rx.BindAt` (`rx/binding.go`), its generated forms `ref.BindAtRef` and
`ref.BindAtContentRef` (`rx/ref/bindat.go`), the generator's checks
(`internal/templgen/bindat.go`, called from `rewrite.go`), and the browser's
view over the row (`browser/keyedModel.js`), which `browser/model.js` binds
like a signal. `BindField(s, "Field")` is the same binding without the row
lookup: the struct is the signal's value itself.

## Goals / Non-Goals

Goals: one function, `rx.BindField`, whose rules, messages and render are
`BindAt`'s wherever the two differ only by the row lookup; shared code, not
a copy.

Non-goals: nested paths, embedded or promoted fields (`BindAt` refuses
them), `BindGroup` of a field, bindings of derived values, any other new
public API.

## Decisions

1. **Surface.** `func BindField[T any](s Signal[T], field string, options
   ...BindOption) templ.Attributer`. Go cannot constrain `T` to structs: the
   generator checks it where the type is known, `ref.BindFieldRef` at render.
2. **Field rule.** The field is found as `BindAt` finds a row's field: an
   exported field the struct declares itself (`ownField` in `rx/ref`,
   `structField` in templgen), of a type `bindable` accepts. On the wire a
   struct field is named by its Go name (a value's struct type may carry no
   tags), so the marker carries the Go name, as `BindAt`'s does.
3. **Shared Go code.** `rx/ref/bindat.go` gets `scalarField(call, t,
   field)`, the field checks and their panics, which `rowField` calls after
   its `Key` checks, and `fieldAttrs`/`fieldContent`, the attributes of a
   bound field value and its marker, which `BindAtRef`, `BindAtContentRef`,
   `BindFieldRef` and `BindFieldContentRef` all return. `BindAt`'s messages
   stay byte for byte: the call's name is a parameter. `rx/ref/bindfield.go`
   holds the two new forms and the struct check.
4. **Shared generator code.** `internal/templgen/bindat.go` gets
   `boundField(fn, arg, owner, st, name)`, the field lookup and its two
   errors with the call's name in the type error; `bindAt` calls it after its
   `Key` check, and `bindField` after checking that the signal holds a
   struct. `rewrite.go` treats both forms alike: one branch for a call that
   names a field, with the index of its first option (3 for `BindAt`, 2 for
   `BindField`).
5. **Marker.** `data-ts-model="TOKEN [SIGNAL, [FIELD]] OPTIONS"`. `model.js`
   tells `[SIGNAL]`, `[SIGNAL, VALUE]` (radio) and `[SIGNAL, KEY, FIELD]`
   apart by length; a radio's value is a string, so a list of one string in
   the second place cannot be taken for any of them. Go writes it by
   capturing `[]string{field}`, which the payload writes as a JSON array.
6. **Browser view.** `keyedModel.js` (no new module, so no new embedded file
   and no change to the imports table) gets `fieldTarget`: it checks the
   payload, then returns a view `{source, get, value, set}` whose `set`
   writes `Object.freeze({...value, [field]: next})` unless the field
   already holds `next`. Views are shared per signal and field and counted
   by owners, by the same bookkeeping as the keyed views (`sharedView`),
   because `model.js` keys its followers and clicks by the view. The view
   member that names the signal holding optimistic layers is renamed from
   `slice` to `source`, since a field view's source holds a struct.
7. **Example.** `examples/fields` gets a struct signal with two bound fields
   and a summary that reads it: the smallest example about bindings.

## Risks / Trade-offs

- An application that reads the field binding's struct in a shard argument
  sends the whole struct with each request; the same holds for any struct
  signal.
- `T any` accepts any signal in Go code outside a template; the render
  panics with a message naming `BindField`, as `BindAt` does for rows that
  are no structs.

## Migration Plan

None: an addition.
