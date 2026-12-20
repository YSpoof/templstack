// A navigation in place that keeps the live connection, whose destination
// was rendered before a frame the old region took (live-frames): the
// region's new instance joins with the generation of its render and asks
// once for the frame's; one rendered at the frame's asks nothing.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { opened } from "./liveFake.mjs";
import { layout, settle, setup } from "./navigateRegionFake.mjs";

const feed = "app.feed";
let rendered = 7; // the generation the server renders the region's feed with

const feedPage = () => ({ region: [comment(`ts# ${feed} 0.1 live=${rendered} []`), h("p", { id: "feed" }, "feed"), comment("/ts#")] });
const feedRequests = (s) => s.requests.filter((r) => String(r.url).endsWith(`/_templstack/shard/${feed}`));

for (const [at, asked] of [
  [7, 1],
  [8, 0],
]) {
  test(`a region rendered at ${at} after a frame of 8 the old region took asks ${asked} more`, async (t) => {
    rendered = 7;
    const s = await setup(t, { extra: feedPage, holdShard: true });
    await opened(s.live[0], [feed]);
    s.live[0].send(`${JSON.stringify(["refresh", feed, 8])}\n`);
    await settle();
    assert.equal(feedRequests(s).length, 1, "the old region's request");
    rendered = at;
    s.click("to/b");
    await settle();
    assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
    assert.equal(feedRequests(s).length, 1 + asked);
    assert.equal(s.live.length, 1, "the connection is kept");
    assert.equal(s.names.length, 0, "its names stay");
    layout.holdShard = false;
  });
}
