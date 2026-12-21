# Proposal

## Why

Four built behaviours had no specification:

- A link or GET form to the address of the current history entry replaces it,
  whether the runtime or the application made the entry, under both drivers.
  The archived change `2026-12-21-same-address-links-are-tested` wrote the
  application's own entry as a known difference between the drivers (the
  History driver added an entry); that difference is gone.
- A navigation in place whose preparation hangs (an answer that never comes, a
  view or code module that never loads) waited for ever; it now loads as a
  document after 30 seconds.
- A code module that a middleware refuses (a gate) reloaded the page at
  start-up, and the reload met the gate again; it now shows the page
  unbound with one error that names the module and the way out.
- `ui.FormName(r)` lets a gate that admits a public page by its path admit only
  that page's own forms.

## What Changes

- `url-state` MODIFIED "Query pairs are compared by key": a link or GET form to
  the address of the current entry replaces it, the application's own entry
  too, under both drivers; the replacement keeps none of the entry's state and
  keeps its place; a pending back and the note of an address; the known
  difference is removed.
- `client-navigation` MODIFIED "Link to the page already shown" (the
  application's entry), MODIFIED "History state is not destroyed" (the
  replacement writes the mark alone), ADDED "A navigation in place has a time
  limit".
- `browser-runtime` MODIFIED "A start-up module that fails to load reloads
  once": the two probes of a code module that failed at start-up.
- `guarded-code` MODIFIED "A section's code that fails to load": the start-up
  case points at the probes.
- `page-rendering` MODIFIED "Missing hashed names are never cached": the 404
  carries the server's build in `X-Templstack-Page`.
- `forms` ADDED "A gate tells the form a POST addresses": `ui.FormName`.

## Impact

Specification only: no code, no docs are changed here. Behaviour with no test
is not written as a scenario (see the report of this change's author).
