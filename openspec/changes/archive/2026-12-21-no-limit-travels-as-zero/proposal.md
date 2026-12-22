# Proposal

## Why

A defect, found when a page declared a procedure with `ui.TimeLimit(ui.NoLimit)`:
the limit travelled as the bare number `-1` in the page's signal table. Where an
HTML comment carries the table, the escaper (`CommentEscaper`) replaces every
`-` with `\u002d`, which is valid only inside a JSON string, so the comment held
`["room.transfer","drop",\u002d1]`: not JSON. The page did not bind and the test
client (`uitest`) could not read the table. A form declared with `ui.NoLimit`
broke the same way, in its marker and in its descriptor. The shard word and the
resource word (`limit=0`) were not affected: they are strings.

## What Changes

- No payload writer emits a negative bare number. On the wire "no limit" is `0`
  for a procedure's entry, a form's marker and a form's descriptor, as a
  shard's and a resource's `limit=0` already were; the default travels as
  nothing; a declared limit is its whole milliseconds from 1 to 2^31-1. Both
  sides refuse a negative number, a fraction and a number above 2^31-1 as
  malformed; a wire `0` arms no timer. Inside Go `-1` still means none and `0`
  the default (`render.WireLimit` converts at the boundary); inside the runtime
  `noTimeLimit` stays `-1` and `wordLimit` reads every limit from the wire.
- `procedures` MODIFIED "A procedure declares its time limit" (the limits travel
  as `180000`, `0` and `1`; `ui.NoLimit` is still an untyped `-1` in Go) and
  "The time limit reaches the browser in the payload" (`0` for `ui.NoLimit`; the
  entry is JSON in a table comment).
- `forms` MODIFIED "A form declares its time limit": the eighth member of the
  marker and of the descriptor is `0` for `ui.NoLimit`, a negative one is
  refused on both sides, `0` is read as no limit.
- `browser-runtime` MODIFIED "Procedure entries are checked" (a limit of `0` is
  valid, below 0 is malformed), "A procedure call has a time limit" and "A form
  submission in place has a time limit" (a wire `0` sets no timer).
- `page-rendering` ADDED "A payload in an HTML comment is JSON after unescaping":
  no writer emits a negative bare number, so the escaping of `-`, `<`, `>` and
  `&` only falls inside strings.

The shard start comment's `limit=-1`, the resource word `limit=-1`, and a
negative `limit` word stay refused, as they were. The `limit` option words of a
shard and a resource, and `ui.NoLimit` as `ui.StreamLimits` members, are not
changed.

## Impact

`internal/render/payload.go` (`WireLimit`, `procEntry`), `internal/render/formdesc.go`
(`FormDescriptor.Marker`, `Wire`, the descriptor reader), `ui/timelimit.go`
(`limitWords`), `browser/policy.js` (`isTimeLimit`, `wordLimit`),
`browser/signalTable.js` (`isDescriptorLimit`), `browser/form.js`,
`browser/testdata/procedures.json` (`timeLimits`),
`internal/coherence/pages/view/data.go`, `formsdata.go`. Specification only: no
code is changed here.
