// Live names, resources and blocks across a region swap (live-names-in-place
// with add-resources and add-reactive-structure): the new page listens to
// other server events, reads a resource and shows a block over it. The swap
// changes the open connection's names in place, with one update and no new
// connection, and the page's table fills the resource: no request.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { reactive } from "./testStart.mjs";
import { connId, opened } from "./liveFake.mjs";
import { settle, setup, table } from "./navigateRegionFake.mjs";

const posts = "posts.list";

table.e9 = [
  [(n) => () => { n.set(n.get() + 1n); }, "s"], // e9.0: a server event's window handler counts in n
  // e9.1: for _, p := range posts.Get(ctx, set) { <li>{ p }</li> }
  [(q, set) => (b) => q.get(set).map((p) => `<li>${b.esc(p)}</li>`).join(""), ["q", "t"]],
];

// events is the server event each page's region listens to.
const events = { "/a": "app:one", "/b": "app:two" };

// livePages: each region listens to its own server event and shows the
// count of those heard (signal "0:7"); /b's region also
// shows the block e9.1 over posts at "b", whose set the page's table holds.
const livePages = (path) => {
  const listener = h("div", { id: "listener", "data-ts-e9.0": `w ${events[path]}/server ${JSON.stringify([["0:7", "i", "0"]])}` }, h("p", { id: "heard" }, ...reactive("e2.0", [["0:7", "i", "0"]], "0")));
  if (path !== "/b") return { region: [listener] };
  const block = h("ul", { id: "posts" }, comment(`ts% e9.1 ${JSON.stringify([posts, "b"])}`), h("li", {}, "x"), h("li", {}, "y"), comment("/ts%"));
  return { layout: [comment(`ts= ${JSON.stringify({ r: [[posts, ["b"], "[t]", ["x", "y"]]] })}`)], region: [listener, block] };
};

const line = (frame) => `${JSON.stringify(frame)}\n`;

test("a region swap to other server events, a resource and a block: one names update, no new connection, no resource request", async (t) => {
  const s = await setup(t, { extra: livePages });
  assert.equal(s.live.length, 1);
  await opened(s.live[0], [], ["app:one"]);
  assert.equal(s.doc.documentElement.getAttribute("data-templstack-live"), "open");
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(s.live.length, 1, "no new connection");
  assert.equal(s.names.length, 1, "one names update");
  const { token, ...update } = s.names[0].body;
  assert.deepEqual(update, { conn: connId, shards: {}, events: ["app:two"] });
  s.names[0].respond(204);
  s.live[0].send(line(["names", [], ["app:two"], 30000, token]));
  await settle();
  assert.equal(s.doc.documentElement.getAttribute("data-templstack-live"), "open");
  assert.equal(s.requests.filter((r) => String(r.url).includes("/_templstack/resource/")).length, 0, "the resource is filled from the page");
  assert.deepEqual(s.doc.getElementById("posts").querySelectorAll("li").map((li) => li.textContent), ["x", "y"]);
  s.live[0].send(line(["event", "app:two", ""]));
  await settle();
  assert.equal(s.doc.getElementById("heard").textContent, "1", "the new page's event arrives on the same connection");
  assert.equal(s.live.length, 1);
  assert.equal(s.names.length, 1);
});
