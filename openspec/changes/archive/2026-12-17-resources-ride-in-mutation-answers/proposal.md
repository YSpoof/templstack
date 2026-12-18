# Proposal

## Why

A mutation that refreshed a resource always cost a second round trip: the
answer named the resource and the browser asked again, one request per
name. Shards already ride in the answer (single flight); resources did not,
so a page that mixed both paid one trip for the shard and another for the
resource.

## What Changes

- `ui.Refreshes` takes resources as well as shards (`ui.Refreshable`). The
  procedure's payload entry and the form's marker carry the declared
  resources after the shards.
- The browser sends, with a call or a submission in place, the sets of
  arguments of each declared resource the page shows, at most 32 (call body
  member `resources`, form pair `_resources`).
- The server checks the reads before the function runs; after a successful
  function, the reads of each resource it refreshed with `cx.Refresh` run as
  a batch of that resource's endpoint calls, behind its own middleware, and
  the answer carries one item per read (`"resources"` in a call's answer
  and in a form's stay answer).
- The browser lands the items in the page's cache before the code after the
  awaited call goes on; a `null` item, a set beyond the bound and a resource
  the function did not refresh are asked for as before.

## Capabilities

### Modified Capabilities

- `single-flight`: "Declaring the shards a mutation refreshes", "The
  declaration reaches the browser", "Requests that carry instances are
  checked", "Submissions that carry instances are checked"; added
  requirements for the resources that ride.
- `resources`: "Resources after a mutation".

## Out of scope

Resources that depend on other reads, riding in a page's own navigation,
resources riding when the mutation signs a visitor in or out (such a
procedure or form must not declare resources: the reads run for the visitor
as the request entered the mutation's middleware), a page mounted by hand
with `ui.Page`.
