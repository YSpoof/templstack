// A write of a render key on a page its view renders (docs/urlstatewrites.md,
// "Writing a render key"): the view renders the page again, with one page
// data request and no page asked for, its States kept; what ran ahead
// stays. A view that fails leaves the render to the server.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { follow } from "../expr.js";
import { bound, byField } from "../writer.js";
import { queryWriteDelay, queryWriteGap, stateSignals } from "../urlState.js";
import { keepView, shown } from "./keepStatePages.mjs";
import { settle, setup } from "./navigateViewFake.mjs";
import { clock } from "./taskEnd.mjs";

const arrange = async (t, options = {}) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const s = await setup(t, { module: keepView, ...options });
  await follow("/a?page=1");
  await settle();
  const wait = async (ms) => {
    await settle();
    mock.timers.tick(ms);
    await settle();
  };
  const asked = s.methods().length;
  return { ...s, wait, asked: () => s.methods().slice(asked), signal: (key) => stateSignals(s.doc, "q").get(key).signal, search: () => new URL(s.window.location.href).search };
};

test("a write renders the page again by its view: one data request, no page, its States kept", async (t) => {
  const s = await arrange(t);
  s.doc.getElementById("stInc").dispatch("click");
  await settle();
  s.signal("page").set(2n);
  await s.wait(queryWriteDelay);
  assert.deepEqual([s.search(), s.asked(), shown(s.doc), s.renders.at(-1)], ["?page=2", ["POST /a"], "1 false  2", "browser"]);
  await s.wait(5000);
  assert.equal(s.asked().length, 1);
});

test("what ran ahead of a view's render stays and is rendered next", async (t) => {
  let hold = false;
  const s = await arrange(t, { post: () => (hold ? null : undefined) });
  hold = true;
  byField(bound, () => s.signal("q").set("a"));
  await s.wait(queryWriteDelay);
  byField(bound, () => s.signal("q").set("abc"));
  await settle();
  hold = false;
  s.requests.at(-1).respond(200, "text/html", "view /a", "", { "X-Templstack-Page": "build1", "X-Templstack-View": "1" });
  await settle();
  assert.deepEqual([s.search(), s.signal("q").value(), shown(s.doc)], ["?q=a", "abc", "0 false a 1"]);
  await s.wait(queryWriteGap);
  assert.deepEqual([s.search(), s.asked(), shown(s.doc)], ["?q=abc", ["POST /a", "POST /a"], "0 false abc 1"]);
});

test("a view that fails leaves a write's render to the server", async (t) => {
  let fail = false;
  const [fn, types] = keepView.default;
  const view = (...captures) => (b) => {
    if (fail) throw new Error("no view");
    return fn(...captures)(b);
  };
  const s = await arrange(t, { module: { ...keepView, default: [view, types] }, answer: (path, r) => [200, "text/html", path + new URL(r.url).search] });
  t.mock.method(console, "error", () => {});
  t.mock.method(console, "warn", () => {});
  fail = true;
  byField(bound, () => s.signal("q").set("a"));
  await s.wait(queryWriteDelay);
  await s.wait(0);
  assert.deepEqual([s.search(), s.asked(), s.renders.at(-1), s.doc.querySelector("h1").textContent, s.window.loads], ["?q=a", ["POST /a", "GET /a"], "server", "/a?q=a", []]);
});

// The view's snapshot, about := Snapshot(ctx, "about", "about "+q.Get()), is
// told as a server's table tells it (blockIsland.js snapshots).
const withSnapshot = (seed) => {
  const [fn, types] = keepView.default;
  const view = (...captures) => (b) => fn(...captures)(b) + (b.snapshot("about", "t", seed(b)), "");
  return { ...keepView, default: [view, types] };
};
for (const [what, seed, edited, want] of [
  ["rendered with another value, takes it when not edited", (q) => `about ${q}`, false, ["a", "about a"]],
  ["rendered with another value, holds the render back when edited", (q) => `about ${q}`, true, ["", "mine"]],
  ["rendered with the same value, stays when edited", () => "about", true, ["a", "mine"]],
]) {
  test(`a snapshot of a view ${what}`, async (t) => {
    let q = "";
    const s = await arrange(t, { module: withSnapshot(() => seed(q)) });
    const about = () => stateSignals(s.doc, "s").get("about").signal;
    if (edited) about().set("mine");
    await settle();
    q = "a";
    byField(bound, () => s.signal("q").set("a"));
    await s.wait(queryWriteDelay);
    assert.deepEqual([s.search(), s.doc.getElementById("stDraft").textContent, about().value()], ["?q=a", ...want]);
  });
}
