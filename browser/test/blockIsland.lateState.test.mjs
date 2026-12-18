// A binding of a shard handle's Pending() or Failed() that binds after its
// island's request state changed shows the state at bind time and follows
// it afterwards (docs/shards.md "Pending and Failed"): a binding placed after
// the island, whose load starts before the binding's first run, and a block
// that opens later, after a load, a failed load or a refresh. The state is
// per page and per shard name: with two placements of app.cards the handle
// reads Pending() while either loads and the last failure.
import { test } from "node:test";
import assert from "node:assert/strict";
import { FakeIntersectionObserver } from "./fakeObservers.mjs";
import { settle, setup, table, text } from "./navigateViewFake.mjs";
import { layout } from "./navigateRegionFake.mjs";
import * as viewIslands from "./viewIslands.mjs";
import { reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { shard } from "./liveFake.mjs";

table.e6 = [[(s) => s.failed(), ["h"]]]; // e6.0: app.cards' Failed() (viewIslands)
table.e8 = [
  [(s) => (s.pending() ? "busy" : "idle"), ["h"]], // e8.0: Pending()
  [(s) => s.failed(), ["h"]], // e8.1: Failed()
  // e8.2: if open.Get() { <p id="late">{ Pending }</p><p id="lateFailed">{ Failed() }</p> }
  [(open, s) => (b) => (open.get() ? `<p id="late">${b.text("e8.0", [s])}</p><p id="lateFailed">${b.text("e8.1", [s])}</p>` : ""), ["sb", "h"]],
  [(open) => () => open.set(true), ["sb"]], // e8.3: open the block
  [(s) => () => s.refresh(), ["h"]], // e8.4: refresh app.cards
];

// viewIslands with app.cards' Pending() and Failed() after its islands, a
// block that opens on a click and a refresh button.
const [islands] = viewIslands.default;
const lateIslands = {
  ...viewIslands,
  default: [
    (c0, c1) => (b) => {
      let o = islands(c0, c1)(b);
      const v_open = b.state("b", false);
      o += `<p id="after">${b.text("e8.0", [c1])}</p><p id="afterFailed">${b.text("e8.1", [c1])}</p>`;
      o += `<button id="open"${b.on("e", "click", "e8.3", [v_open])}></button>`;
      o += `<button id="refresh"${b.on("e", "click", "e8.4", [c1])}></button>`;
      return o + b.block("e8.2", [v_open, c1]);
    },
    ["t", "h"],
  ],
};

const withObserver = (t) => {
  globalThis.IntersectionObserver = FakeIntersectionObserver;
  FakeIntersectionObserver.instances = [];
  t.after(() => delete globalThis.IntersectionObserver);
};

const held = (s, from) => s.requests.slice(from).filter((r) => String(r.url).includes("/_templstack/shard/app.cards"));

const shown = (s, ...ids) => ids.map((id) => text(s.doc, id));

const click = async (s, id) => {
  s.doc.getElementById(id).dispatch("click");
  await settle();
};

test("a Pending() bound after its island's load started shows busy, then idle when the loads end", async (t) => {
  withObserver(t);
  const s = await setup(t, { module: lateIslands, holdShard: true });
  const from = s.requests.length;
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  const [first, second] = held(s, from);
  assert.deepEqual(shown(s, "after", "afterFailed"), ["busy", ""]);
  await click(s, "open"); // a block that opens during the loads
  assert.deepEqual(shown(s, "late", "lateFailed"), ["busy", ""]);
  first.respond(500, "text/plain", "failed");
  await settle();
  assert.deepEqual(shown(s, "after", "late"), ["busy", "busy"], "the second placement still loads");
  assert.deepEqual(shown(s, "afterFailed", "lateFailed"), ["status 500", "status 500"]);
  second.respond(500, "text/plain", "failed");
  await settle();
  assert.deepEqual(shown(s, "after", "late", "islandFailed"), ["idle", "idle", "status 500"]);
});

test("on a server page, a Pending() after a deferred shard shows busy while it loads", async () => {
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(shard("results", "1", ["defer"], [[0, "t", "go"]], "loading"), "|", ...reactive("b.0", ["results"], "idle"));
  doc.fragments.set("<p>x</p>", () => [h("p", {}, "x")]);
  start(doc, { b: [[(s) => (s.pending() ? "busy" : "idle"), "h"]] }, { fetch });
  await settle();
  assert.equal(doc.textContent, "loading|busy");
  requests[0].respond(200, "text/html", "<p>x</p>");
  await settle();
  assert.equal(doc.textContent, "x|idle");
});

test("a block that opens after the island loaded shows idle; a refresh then turns it busy and back", async (t) => {
  withObserver(t);
  const s = await setup(t, { module: lateIslands });
  s.click("to/a");
  await settle();
  assert.deepEqual(shown(s, "after", "afterFailed"), ["idle", ""]);
  await click(s, "open");
  assert.deepEqual(shown(s, "late", "lateFailed"), ["idle", ""]);
  layout.holdShard = true;
  const from = s.requests.length;
  await click(s, "refresh");
  const answers = held(s, from);
  assert.ok(answers.length > 0);
  assert.deepEqual(shown(s, "after", "late"), ["busy", "busy"]);
  for (const r of answers) r.respond(500, "text/plain", "failed");
  await settle();
  assert.deepEqual(shown(s, "after", "late", "lateFailed"), ["idle", "idle", "status 500"]);
});

test("a block that opens after a failed load shows Failed() and idle", async (t) => {
  withObserver(t);
  const s = await setup(t, { module: lateIslands, shardStatus: 500 });
  s.click("to/a");
  await settle();
  await click(s, "open");
  assert.deepEqual(shown(s, "late", "lateFailed", "after", "afterFailed"), ["idle", "status 500", "idle", "status 500"]);
});

test("a block that opens after a refresh started shows busy, then idle when it ends", async (t) => {
  withObserver(t);
  const s = await setup(t, { module: lateIslands });
  s.click("to/a");
  await settle();
  layout.holdShard = true;
  const from = s.requests.length;
  await click(s, "refresh");
  await click(s, "open");
  assert.deepEqual(shown(s, "late", "lateFailed"), ["busy", ""]);
  for (const r of held(s, from)) r.respond(500, "text/plain", "failed");
  await settle();
  assert.deepEqual(shown(s, "late", "lateFailed"), ["idle", "status 500"]);
});
