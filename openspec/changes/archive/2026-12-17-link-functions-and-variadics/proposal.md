# Proposal

## Why

A page whose template wrote a typed link (`links.PostsPost(p.ID)`,
`links.Files(parts...)`) stayed on the server: the link functions of the links
file are Go functions of another package, and they end with a variadic rest
parameter, call `strings.ContainsAny` and `strings.TrimPrefix`, and `panic` with
a string for a value the page refuses. None of these could be translated, so a
page with a link could not be rendered by the browser.

## What Changes

- The translator accepts a variadic function or method of the module (a
  parameter of a value type at its end), as the called function it is: none, one
  or many values, a slice with `...`, passing the values on, a method, a method
  expression. Its body sees one slice, nil for no values. It refuses a variadic
  parameter that appends to itself, a variadic parameter of a type that does not
  travel, a variadic function literal and a variadic shared function.
- `panic` of a string translates: the browser throws a panic with the same
  message; a panic of another type is refused. A call that may panic keeps its
  order among the effects of an expression.
- `strings.ContainsAny` and `strings.TrimPrefix` translate.
- The generated link functions run in the browser for `string`, `int` and rest
  parameters, with the same URLs and panics; links whose parameter has a type of
  the application, and optional links (`*string`), are refused with what to
  write.
- The panics of the generated links show the offending value escaped
  (`parameter user is "a%2Fb" (escaped), which names no page`), so that Go and
  the browser write alike.

## Capabilities

### Modified Capabilities

- `expression-translation`: variadic functions and methods, `panic` of a string,
  `strings.ContainsAny` and `strings.TrimPrefix`, typed links in an expression.
- `routing`: the text of the links' panics.

## Out of scope

Links with a parameter of a type of the application, optional links, variadic
function literals, function values and shared functions.
