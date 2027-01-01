// The redirects of a shard and of a resource whose place another navigation
// took: their pending state stays until that one ended, as a call's and a
// submission's (redirectSuperseded.test.mjs), and a polled shard polls on
// after it. And a page restored from the back-forward cache leaves nothing
// pending.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as aTurn } from "node:timers/promises";
import * as $ from "../expr.js";
import { comment, h, on, testBuild } from "./fakeDom.mjs";
import { response } from "./formFake.mjs";
import { start } from "./testStart.mjs";
import { quiet, setup } from "./navigateHistoryFake.mjs";

const flush = async () => {
  for (let i = 0; i < 16; i++) await aTurn();
};

const table = {
  c: [
    [(part) => (part.pending() ? "busy" : "idle"), "h"], // c.0, the shard's state
    [(part) => (part.pending() ? "busy" : "idle"), "q"], // c.1, the resource's
    [(part) => (part.pending() ? "busy" : "idle"), "p"], // c.2, the call's
    [(q) => () => { q.refresh(); }, "q"], // c.3
    [(save) => async () => { await save.call(); }, "p"], // c.4
    [(q) => q.get(), "q"], // c.5
  ],
};
const text = (ref, payload, shown = "idle") => h("p", { id: ref }, comment(`ts$ ${ref} ${JSON.stringify(payload)}`), shown, comment("/ts$"));

const toB = () => response(204, { "X-Templstack-Redirect": "/b" });

// arrange shows /a under the History driver with nodes bound, every request
// of a part answered with a redirect to /b, whose page never comes, as any
// other page's until answer(path). asked counts the parts' requests.
const arrange = async (t, nodes, signalTable = null) => {
  quiet(t);
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const s = await setup(t, "/a", { answer: () => null });
  for (const node of nodes) s.doc.body.appendChild(node);
  if (signalTable !== null) s.doc.body.appendChild(comment(`ts= ${JSON.stringify(signalTable)}`));
  const asked = [];
  const fetch = async (url) => (asked.push(new URL(url).pathname), toB());
  const owner = start(s.doc.body, table, { fetch, loadFetch: fetch });
  await flush();
  const under = (path) => s.requests.findLast((r) => new URL(r.url).pathname === path && !r.aborted);
  const texts = new Map(["c.0", "c.1", "c.2"].map((ref) => [ref, s.doc.getElementById(ref)]));
  return { ...s, owner, asked, under, state: (ref) => texts.get(ref).textContent };
};

// superseded has another redirect take the place of the one to /b.
const superseded = async (s, ref) => {
  assert.ok(s.under("/b"), "the destination is being fetched");
  assert.equal(s.state(ref), "busy");
  $.follow("/c", { replace: true, external: true, redirect: true });
  await flush();
  assert.deepEqual([s.under("/b"), s.state(ref)], [undefined, "busy"], "until the other navigation ends");
};

// refused ends the navigation to /c with the page staying on screen.
const refused = async (s) => {
  s.under("/c").respond(204, "", "", "", { "X-Templstack-Redirect": "//evil.test/", "X-Templstack-Page": testBuild });
  await flush();
};

test("a shard whose redirect is superseded stays pending until the other navigation ended, then polls on", async (t) => {
  const s = await arrange(t, [text("c.0", ["s.list"]), h("div", {}, comment('ts# s.list 1 every=5000 [[0,"t","a"]]'), h("i", {}, "old"), comment("/ts#"))]);
  s.owner.signals.get("0").set("b");
  await flush();
  t.mock.timers.tick(0); // the request leaves in a task of its own
  await flush();
  assert.equal(s.asked.length, 1);
  await superseded(s, "c.0");
  t.mock.timers.tick(20_000);
  await flush();
  assert.deepEqual([s.asked.length, s.state("c.0")], [1, "busy"], "no poll meanwhile");
  await refused(s);
  assert.equal(s.state("c.0"), "idle");
  t.mock.timers.tick(20_000);
  await flush();
  assert.equal(s.asked.length, 2);
});

test("a resource whose redirect is superseded stays pending until the other navigation ended", async (t) => {
  const s = await arrange(t, [text("c.1", ["stats"]), text("c.5", ["stats"], "one"), h("button", on("click", "c.3", ["stats"]))], { r: [["stats", [], "t", "one"]] });
  s.doc.querySelector("button").dispatch("click");
  await flush();
  assert.deepEqual(s.asked, ["/_templstack/resource/stats"], "the refresh alone");
  await superseded(s, "c.1");
  await refused(s);
  assert.equal(s.state("c.1"), "idle");
});

// The visitor leaves the page while the call waits, and comes back.
test("a call that waits for the navigation that took its redirect's place ends when the page is restored from the back-forward cache", async (t) => {
  const s = await arrange(t, [text("c.2", ["app.save"]), h("button", on("click", "c.4", ["app.save"]))]);
  s.doc.querySelector("button").dispatch("click");
  await flush();
  await superseded(s, "c.2");
  s.window.fire("pagehide", { persisted: true });
  await flush();
  s.window.fire("pageshow", { persisted: true });
  await flush();
  assert.equal(s.state("c.2"), "idle");
});
