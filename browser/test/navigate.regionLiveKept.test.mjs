// Live names in place × a layout's kept live shard (live-names-in-place with
// live-frames): a region swap whose new page listens to other server
// events changes the connection's names once, and a kept layout live shard
// whose generation the destination names anew asks once. The swap's own
// compare (region.js refreshKept) runs first, at the bind, and the
// instance then holds the destination's generation, which the names
// update lists: the server, whose generation for the shard is that one,
// marks no refresh for it (ui/livenames.go swap), so no second request.
import { test } from "node:test";
import assert from "node:assert/strict";
import { h } from "./fakeDom.mjs";
import { connId, opened } from "./liveFake.mjs";
import { layout, settle, setup, text } from "./navigateRegionFake.mjs";

const shardRequests = (s) => s.requests.filter((r) => String(r.url).includes("/_templstack/shard/"));
const line = (frame) => `${JSON.stringify(frame)}\n`;

// events is the server event each page's region listens to.
const events = { "/a": "app:one", "/b": "app:two" };
const listening = (path) => ({ region: [h("div", { id: "listener", "data-ts-e2.3": `w ${events[path]}/server ${JSON.stringify(["region"])}` })] });

for (const missed of [false, true]) {
  test(`a region swap to other server events with a kept layout live shard ${missed ? "that missed a frame" : "of the destination's generation"}: one names update, ${missed ? "one request" : "no request"}`, async (t) => {
    const s = await setup(t, { liveMenu: true, liveGen: 5, visitor: "v1", extra: listening });
    await opened(s.live[0], ["app.menu"], ["app:one"]);
    if (missed) Object.assign(layout, { liveGen: 9, menu: "out" }); // invalidated; the connection missed it
    s.click("to/b");
    await settle();
    assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
    assert.equal(s.live.length, 1, "no new connection");
    assert.equal(s.names.length, 1, "one names update");
    const { token, ...update } = s.names[0].body;
    assert.deepEqual(update, { conn: connId, shards: { "app.menu": missed ? 9 : 5 }, events: ["app:two"] }, "the generation the swap left the instance with");
    assert.equal(shardRequests(s).length, missed ? 1 : 0);
    s.names[0].respond(204);
    s.live[0].send(line(["names", ["app.menu"], ["app:two"], 30000, token]));
    await settle();
    assert.equal(shardRequests(s).length, missed ? 1 : 0, "nothing more after the names frame");
    assert.equal(text(s.doc, "menu"), missed ? "signed out" : "signed in");
    assert.equal(s.names.length, 1);
  });
}
