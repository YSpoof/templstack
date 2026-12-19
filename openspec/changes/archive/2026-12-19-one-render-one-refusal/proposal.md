# Proposal

## Why

An application's tests found two answers that differ where they should not.
A live shard whose rows place a form rendered, inside the form's own stay
answer, `action="/?_form=NAME"` (the page's address, the submission's
request), where its own shard request writes `action="?_form=NAME"`: the
digests differed, so the shard request a live change notice makes after
every action answered 200 with the whole region instead of 204. And a
cross-site unsafe request got Go's text without `Cache-Control` at a page,
an endpoint or a path that names nothing, and `403 forbidden: cross-site
request` with `no-store` at a form post address, a page data request and
the framework's endpoints (or `X-Templstack-Request: 1 is required` without
the runtime's header): the answer told those kinds of address apart.

## What Changes

- A shard rendered again writes a form's action `?_form=NAME` whichever
  answer carries it, its own or a procedure's or form's it rides in: one
  content, one digest. A page's first render keeps the page's address (a
  document's form post keeps the page's query); the page reports no digest,
  so the first shard request always brings the content.
- One function refuses a request from another site or origin everywhere,
  with one answer: `403`, `403 forbidden: cross-site request`, `text/plain`,
  `nosniff`, `Cache-Control: no-store`; the framework's endpoints check the
  site and origin before `X-Templstack-Request`. The development event
  stream writes the same answer. One check too: an unsafe request with an
  empty `Sec-Fetch-Site`, which the framework's endpoints refused and a
  route tree's addresses let through, is refused at both.

## Impact

`rx/ref/form.go`, `ui/endpoint.go`, `ui/route.go`, `ui/formserve.go`,
`ui/dev.go`, `docs/forms.md`, `docs/shards.md`, `docs/securityanswers.md`.
No document bytes change.
