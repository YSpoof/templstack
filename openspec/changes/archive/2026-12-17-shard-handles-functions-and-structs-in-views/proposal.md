# Proposal

## Why

Four everyday shapes kept a page, or every block and view that called them, on
the server: a shard's `Pending`, `Failed` or `Refresh` read in a view or in a
component's form; a function given to a component (`@Pager(5, page, pageLink)`);
a struct of values and components written at a call (`@Modal(ModalOptions{...})`);
a component that reads a procedure, a stream or a shard another package exports.
A binding by a constant name (`BindField(s, "Text")`) made the unread-field
warning wrong, and a generic field helper over a `ui.Form[T]` stopped for what it
reads of the form. Each page that held one waited for the universal rule's
migration marks (`todo:`).

## What Changes

- A view or a component's form holds a shard's handle (`Refresh` in a handler,
  `Pending` and `Failed` read, the handle passed to a component) by the shard's
  name, which its declaration gives; a shard whose declaration the generator
  cannot read stops the view.
- A function of the module, a function literal or a function parameter passed
  on is accepted as an argument of a component's parameter of a function type;
  it never reaches a wire path (a block's captures, a view's parameters and
  handles, a marker's expression), which stops the block or the view.
- A `csr=false` page refuses a component value or attributes it cannot check
  (a package variable, a struct field, a parameter).
- A component reads another package's exported procedure, stream, form,
  resource or shard; its callers pass it through an import of the package of
  their own.
- A struct of values and components written at a component's call builds; its
  other uses stop with a message that names the rewrite.
- The constant paths of `BindField` and `BindAt` count as reads of the fields
  they name.
- A generic component reads `Error`, `ErrorFor`, `Pending`, `Failed` and
  `Attrs` of a `ui.Form[T]`; `Values` and `Field` stop.

## Capabilities

### Modified Capabilities

- `reactive-structure`: shard handles in a component's form, function values as
  component arguments, exported handles of another package, structs of
  components built at the call, generic components over a form.
- `page-views`: a view holds shard handles.
- `page-modes`: a `csr=false` page and component values and attributes it cannot
  check.
- `resources`: bindings by a constant name read the fields.

## Out of scope

A shard made by a function, a function value that crosses the wire, a struct of
components built elsewhere than at the call.
