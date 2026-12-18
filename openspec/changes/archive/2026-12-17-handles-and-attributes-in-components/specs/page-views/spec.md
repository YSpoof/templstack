# Spec Delta

## ADDED Requirements

### Requirement: A view whose component reads a resource of its package navigates through the server
A page whose view renders a component that reads a resource declared as a package
variable of the component's package, which the reads of the page's function do
not list because only the rendering finds it, SHALL have a view whose navigation
goes through the server: its verdict SHALL say `renders a component that reads
R, a resource of its package, which only rendering finds (at FILE:L:C)`. A page
whose view renders a component of a package behind middleware that guards code,
that is not the code group of the page's view, SHALL have no view, as for any
guarded callee. A component that reads a form of its package SHALL be rendered
by the view as a form the page writes itself: a view navigation answers only
where the form's package placed it.

#### Scenario: A resource read in a component
- **WHEN** `Feed`'s component reads the resource `count` of its package
- **THEN** `Feed` has a view and the verdict `navigation=renders a component that reads count, a resource of its package, which only rendering finds (at feed.templ:10:3)`, and `Home`, which reads a procedure, has no stop and no reason to navigate through the server

#### Scenario: A guarded callee
- **WHEN** a public page's view calls `admin/kit.Busy`, which reads `admin`'s procedure
- **THEN** the page has no view and its stop is `calls kit.Busy, whose expressions are behind the middleware of PKGPATH/admin, which is not the code group of the page's view (at public.templ:10:3)`
