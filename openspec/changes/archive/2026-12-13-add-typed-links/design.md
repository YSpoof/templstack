# Design

## Context

`internal/routes` reads a route tree's syntax and writes
`routes_templstack.go` with `Handler()` into the root package;
`internal/templgen` feeds it the Go of the templates, and `cmd/templstack`
orders, checks and writes every package of a run. See proposal.md for why
typed links are wanted. The six decisions below were made by the user; the
rest of this document adds what building them needed.

## Goals / Non-Goals

**Goals:** a link function per page whose signature follows the page, so a
broken link is a build error; links that the generated handler serves with
the same parameter values.

**Non-Goals:** query strings and fragments; a route table; links checked at
run time against the handler.

## Decisions

### 1. Opt-in by a directive on a package of its own

`//templstack:links` above the package clause of a package of the tree that
holds no pages asks for the links; the generator writes
`links_templstack.go` there. It is read like `//templstack:group`: any comment
above the package clause, so it works in a `.templ` file too. The directory
adds no route of its own: it holds no marked function. Directories below it
are ordinary directories of the tree, with its segment.

One links package per tree. A second one, a marked function (page, layout,
error page or endpoint) or `//templstack:param` in it, and the directive in
the root package are errors with positions.

Why: a tree that does not ask for links generates exactly what it did
before, and the user chooses the package's name and place. Alternatives: a
flag of `templstack generate` (invisible in the source, and every caller
must pass it) or always generating into a fixed directory (writes files
nobody asked for).

### 2. The links package imports no package that holds pages

Every page package, and the root, imports the links package to use it, and
the root imports every package that holds a marked function. So the
generated file never imports such a package (a *route package*: the root,
or any package of the tree with a page, layout, error page or endpoint).

A parameter whose named type is declared in a route package is taken
through a type parameter constrained to `encoding.TextMarshaler` and one for
its pointer, `templstackPointer[T]` (`*T` and `encoding.TextUnmarshaler`):
`func TagsTag[T encoding.TextMarshaler, P templstackPointer[T]](name T) templ.SafeURL`.
Callers write neither; both are inferred from the value. Its value is
written with `MarshalText` and read back with `UnmarshalText` (decision 5),
so such a type needs both; the compiler says so at the caller. A type declared in the
links package itself is named without an import. Any other type is imported
and named, and the file instantiates its writer with each such type at
package level (`_ = templstackText[templstackt1.Color]`), so a type whose
value lacks `MarshalText` is a compile error in the links package, which
`templstack generate` type-checks.

Cycles: before importing a type's package, the generator follows its
imports, through the syntax of the tree's packages (the root counting as
importing every route package, as its generated handler does) and, for packages of the
module outside the tree, through the imports that the caller reports
(`Config.Imports`; `internal/templgen` reads them from the Go files and
templates on disk). A package that reaches the links package is an error at
the parameter, naming the path of imports, instead of a file that does not
build. Packages of other modules cannot import the application's links
package and are not followed.

Alternative: every named type through a type parameter. Rejected by the
user's decision: a type that can be named should be, so a link to a
`kinds.Color` page takes a `kinds.Color`.

### 3. Names from the page's place and function

The function's name is the directory path in CamelCase followed by the
page function's name. Each directory element is split at characters other
than letters and digits, and each part starts with an upper-case letter
(`release_notes` gives `ReleaseNotes`). A parameter directory gives its
parameter's name, a group nothing. A page of the root directory has its
function's name alone, with its first letter in upper case (the root's
page `home` gives `Home`). Endpoints that answer `GET` (listed, or no
method list, which answers every method) get a function the same way.

Two pages with one name are an error at the second, naming both. A name
that is not an exported Go identifier (a directory that starts with a
digit, a letter without case) is an error at the page. The links package
may not declare a name the generated file declares, a standard package
name it imports (`encoding`, `strconv`, `strings`, `url`), or a name
starting with `templstack`. The component package and the packages of
parameter types are imported under names starting with `templstack`, as in
the route handler, so they cannot meet the package's names.

Why: the name says where the page is, stays stable while files move
within a directory, and reads like the URL.

### 4. Parameters in URL order with the page's types

Directory parameters first, then the file's parameter, then the optional or
rest parameter, each under its name in the page: `int`, `string`, the named
type or the type parameter; an optional parameter as `*T`, nil leaving the
segment out; a rest parameter as `...string`, none leaving it out. A
directory parameter that the page does not take is still a parameter of the
link, as the URL needs its value. Type parameters are named `T`, `T2`, ...,
each followed by its pointer `P`, `P2`, ..., skipping a parameter's name.

### 5. `templ.SafeURL`, escaped, panicking on refused values

The result is the component package's `SafeURL` (`templ.SafeURL` by
default), a path that starts with `/`, so `<a href={ links.PostsPost(7) }>`
needs no sanitising. Static segments are escaped at generation, values
with `url.PathEscape` at run time. The function returns only a URL that the tree's handler serves with the
page it names and the same values; otherwise it panics, with a message that
names the function and the parameter:

- `string` and each rest value: empty, `.`, `..`, or holding `/`, `\` or NUL
  (as `templstackString` and `templstackRest` refuse them, and an empty
  segment matches no pattern);
- a named type: `MarshalText` fails, or gives an empty text, `.` or `..`,
  or a text that the type's `UnmarshalText` refuses (read into a fresh
  value through the pointer type parameter, as the handler reads it). A
  text may hold `/` or `\`: the handler's `templstackText` refuses only `.`
  and `..` before `UnmarshalText`;
- a URL that a more specific route serves: http.ServeMux prefers it, and
  the route check allows such siblings (`/{slug}` beside `/docs`,
  `/files/{path...}` beside `/files/new`). At generation each link gets the
  routes whose `GET` patterns are more specific than its own, by the
  relation the conflict check computes, with the parameter whose value
  reaches them; the function matches the URL it built against them. A
  route that one of them serves at every URL gets no link;
- a path whose decoded form starts with the segment `_templstack`, which
  the handler gives to the browser files, for a link whose first segment
  is a parameter;
- `int`: never; `strconv.Itoa` gives the canonical form the handler wants.

A pair whose `UnmarshalText` accepts the text but reads another value is
not caught: `T` need not be comparable, and comparing by reflection would
refuse types such as `time.Time` whose round trip drops hidden state.

The doc comment of each function with such a parameter says when it
panics. Why panic: a link that the handler refuses is a bug in the caller,
and an error result would make every link two lines in a template.

A stored value a user chose is not a caller's bug, and one refused row would
make every page that links to it fail (security audit, finding 4). Every
link with parameters gets a companion, `NameOK(params) (templ.SafeURL,
bool)`, to test a value before it is stored. It calls the link through
`templstackOK`, which recovers only the link's own refusals (string panics
that start with "Name: parameter "), so the checks are one code and cannot
drift; the panic values of the links stay strings, as callers recover them.
A companion's name taken by a page or declared in the links package is an
error at generation.

### 6. Written like the route handler

The file starts with `// Code generated by templstack from the route tree.
DO NOT EDIT.`, is formatted with `go/format` and is deterministic.
`templstack generate` writes it with the tree, whole or not at all, and
removes a `links_templstack.go` that starts with that header from any
directory of the run that is not the tree's links package any more, so a
hand-written file of that name stays. Whether a directory is the links
package is decided by one rule, `routes.AsksForLinks` on the parsed
comments, both in discovery and in the checks that decide whether a
generated links file on disk takes part.

The links are computed from syntax, before the packages that import the
links package are type-checked: the command computes the tree's output
first, gives the new file to the checks of the importers
(`Generator.Provide`), and adds the links directory to the run even when it
holds no template. The root's check computes the output again (from
syntax only, so cheaply); the first computation prints no error, so a route
error is reported once, at the root. The links package is type-checked
with the new file, with or without templates, so a type without
`MarshalText` is reported at generation.

## Risks / Trade-offs

- [A type from a route package is taken as any `encoding.TextMarshaler`
  whose pointer is an `encoding.TextUnmarshaler`] →
  the link still compiles when given another type of that kind; the
  documentation says so, and moving the type into a package without pages
  gives the named type.
- [Imports of packages outside the module are not followed] → they cannot
  import the application's module without a module cycle.
- [Panics at run time] → only for values the page would answer 404 to;
  the doc comment of each function names them.

## Migration Plan

None: nothing changes for trees without the directive.
