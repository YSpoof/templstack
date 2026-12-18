# Proposal

## Why

A page that wrote the address of a file of a set (`static.URL("logo.png")`,
`assets.Static.URL("app.css")`) stayed on the server: the address depends on
the content of the whole set, read at run time, and no browser code knew it.
Images, stylesheets and links to files are everyday template content, so
`examples/files` and every page with a logo could not be rendered by the
browser.

## What Changes

- `SET.URL("constant")`, `SET` a package-level `*ui.FileSet`, translates to
  `$.file(ID)`: no capture, not reactive. The browser's `$.files(TABLE)` records
  addresses by identity; `$.file(ID)` reads one and throws for an identity no
  module registered.
- The generated file that writes such a call registers the pair from `init`
  (`templstackui.RegisterFile(ID, SET, "name", "FILE:L:C")`) when its browser code
  names it: its table, its pages' views or the form of one of its components.
  Registration panics at start-up, naming the template's position, for a file
  the set does not have, a set still `nil`, and an identity that names another
  file.
- The server writes the addresses into the modules whose code names them: an
  expression table (`exprs.js`), a view's module, a guarded package's code
  module. Each lists the files its own code names and no other; a module whose
  code names none is served as before.
- The stops: a name that is not a constant, the call inside a called function,
  a set that is not a package variable.

## Capabilities

### Modified Capabilities

- `expression-translation`: the file URL as `$.file(ID)`.
- `reactive-structure`: blocks, views and components that write a file's URL,
  the registration, the stops.
- `application-files`: the addresses the modules carry, the start-up panics.

## Out of scope

A file named by a value that is not a constant; the URL of a set held in a local
or a parameter.
