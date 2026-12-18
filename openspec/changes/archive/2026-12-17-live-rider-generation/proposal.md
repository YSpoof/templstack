# Proposal

## Why

A mutation that invalidated a live resource and carried its reads
(`resources-ride-in-mutation-answers`) still cost the clicking page a second
request: the invalidation's frame reached the page, which asked for the
resource it had just received. The riders were also dropped when the frame's
request was newer. The answer did not say which generation its items were
read at, so the page could not tell the frame was no news.

## What Changes

- The answer of a call and the stay of a form carry, beside `resources`, the
  member `live`: `[[NAME, GEN]...]`, the generation for the caller's
  audience of each live resource whose reads ride, read before the reads run
  (so a change during the runs is told by a frame). Without a live rider the
  answer is unchanged.
- The browser reads the member (`takeLive`, malformed fails the call and
  lands nothing) and a rider that lands makes its name hold the answer's
  generation, as after a fill with member `l`: a frame of that generation
  asks nothing, a newer one asks once.
- A frame for a resource a mutation rides, while the call or the submission
  is under way, waits for its answer: the generation settles it, else the
  page asks once for every set it shows, the landed ones too. A call or a
  submission that fails releases it: one quiet request.
- A live refresh of the same generation no longer makes a rider older than
  it; a refresh of the page's own still wins over a rider that left before
  it.
- `examples/live_resource`: the clicking tab asks nothing.

## Capabilities

### Modified Capabilities

- `single-flight`: the answer's member `live`.
- `live-resources`: riders and frames.

## Out of scope

A frame for a resource that is not live, riders of several audiences in one
answer, and the generation of shards' riders (their entries carry none).
