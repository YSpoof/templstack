# Proposal

## Why

`templstack generate` wrote `templstack_forms_templ.go` in every package with
forms: a file named like templ's output with no `.templ` beside it. templ's
own command deletes such a file as orphaned, so one stray `templ generate`
breaks the start-up checks, and an application's check that every
`_templ.go` has its template needs an exception for it.

## What Changes

- The forms file is `forms_templstack.go`, named like the other generated
  files (`routes_templstack.go`, `links_templstack.go`,
  `styles_templstack.go`); its content is unchanged.
- One `templstack generate` moves an application: the stale sweep removes a
  `templstack_forms_templ.go` with templ's header and no template in every
  package, and no generated forms file on disk takes part in the run's type
  checks. A hand-written file of the old name stays.
- A hand-written `forms_templstack.go` where the generator writes one is
  refused instead of overwritten; a template may be named
  `templstack_forms.templ` again.
- The development loop ignores writes of the new file.

## Impact

`internal/templgen` (`FormsFile`, the type checks' file rules, the refusal),
`cmd/templstack` (the sweep, the walk, the loop's generated names), comments
in `ui/gen`, every generated tree and golden tree of the repository,
`docs/reference.md`, `docs/dev.md`, `docs/migration.md`, `docs/pageviews.md`.
