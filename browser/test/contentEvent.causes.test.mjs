// templstack:content of causes ready, navigate and shard: one event after
// the event of the same moment (templstack:ready, templstack:navigate,
// templstack:shard), on the document, listing the elements a script sets
// up: the body, the swapped region's top-level elements or the body, the
// shard's top-level elements. A view navigation is a navigate alone, never
// also a block.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { boot as bootWith } from "../runtime.js";
import { runtimeUrl } from "../bind.js";
import { between } from "../rerender.js";
import { regionOf } from "../region.js";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";
import { shard } from "./liveFake.mjs";
import { setup as regionSetup } from "./navigateRegionFake.mjs";
import { setup as viewSetup } from "./navigateViewFake.mjs";

const flush = async () => {
  for (let i = 0; i < 6; i++) await settle();
};

/**
 * heard records on doc each of types as [type, cause or swap, elements].
 */
const heard = (doc, types) => {
  const log = [];
  for (const type of types) {
    doc.addEventListener(type, (e) => log.push([e.type, e.detail?.cause ?? e.detail?.swap ?? null, e.detail?.elements ?? null, e.bubbles, e.cancelable]));
  }
  return log;
};

const regionElements = (doc) => {
  const region = regionOf(doc);
  return between(region.start, region.end).filter((n) => n.nodeType === 1);
};

test("ready: templstack:content of cause ready, after templstack:ready, lists the body", async () => {
  const doc = withToken(
    makeDocument(
      h(
        "html",
        {},
        h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken })),
        h("body", {}, comment('ts$ a.0 [[0,"t","x"]]'), "x", comment("/ts$")),
      ),
    ),
  );
  doc.defaultView = { location: { href: "https://site.test/" } };
  const log = heard(doc, ["templstack:ready", "templstack:content"]);
  await bootWith(doc, async (name) => {
    if (name === "exprs.js") return { default: { a: [[(s) => s.get(), ["st"]]] } };
    if (name === "pages.js") return { default: null };
    return { install: () => {} };
  });
  await flush();
  assert.deepEqual(log, [
    ["templstack:ready", null, null, false, false],
    ["templstack:content", "ready", [doc.body], false, false],
  ]);
});

test("shard: templstack:content of cause shard follows templstack:shard with the same elements", async () => {
  const { fetch, requests } = fakeFetch(null);
  const doc = makeDocument(h("section", {}, shard("search", "1", [], [[0, "t", ""]], "old")));
  doc.fragments.set("<new>", () => [" ", h("p", {}, "new"), comment("note"), h("p", {}, "two")]);
  const log = heard(doc, ["templstack:shard", "templstack:content"]);
  const owner = start(doc, {}, { fetch });
  owner.signals.get("0").set("go");
  await flush();
  requests[0].respond(200, "text/html; charset=utf-8", "<new>");
  await flush();
  assert.deepEqual(
    log.map(([type, cause, elements]) => [type, cause, elements.map((el) => el.textContent)]),
    [
      ["templstack:shard", null, ["new", "two"]],
      ["templstack:content", "shard", ["new", "two"]],
    ],
  );
  assert.notEqual(log[0][2], log[1][2], "each event has its own list");
  assert.deepEqual(log[1][2], log[0][2]);
});

test("shard: templstack:content of cause shard names the shard and its instance, as templstack:shard does", async () => {
  const { fetch, requests } = fakeFetch(null);
  const doc = makeDocument(h("section", {}, shard("search", "1", [], [[0, "t", ""]], "old")));
  doc.fragments.set("<new>", () => [h("p", {}, "new")]);
  const details = [];
  for (const type of ["templstack:shard", "templstack:content"]) doc.addEventListener(type, (e) => details.push(e.detail));
  const owner = start(doc, {}, { fetch });
  owner.signals.get("0").set("go");
  await flush();
  requests[0].respond(200, "text/html; charset=utf-8", "<new>");
  await flush();
  assert.equal(details.length, 2);
  assert.equal(details[1].cause, "shard");
  assert.deepEqual([details[1].name, details[1].instance], [details[0].name, details[0].instance]);
  assert.equal(details[1].name, "search");
  assert.deepEqual(Object.keys(details[1]).sort(), ["cause", "elements", "instance", "name"]);
});

test("navigate: a region swap lists the region's top-level elements, after templstack:navigate", async (t) => {
  const s = await regionSetup(t);
  const log = heard(s.doc, ["templstack:navigate", "templstack:content"]);
  s.click("to/b");
  await flush();
  assert.deepEqual(
    log.map(([type, cause]) => [type, cause]),
    [
      ["templstack:navigate", "page"],
      ["templstack:content", "navigate"],
    ],
  );
  assert.deepEqual(log[1][2], regionElements(s.doc));
  assert.ok(log[1][2].length > 0);
});

test("navigate: a body swap lists the body", async (t) => {
  const s = await regionSetup(t);
  const log = heard(s.doc, ["templstack:navigate", "templstack:content"]);
  s.click("to/c");
  await flush();
  assert.deepEqual(
    log.map(([type, cause, elements]) => [type, cause, elements]),
    [
      ["templstack:navigate", "body", null],
      ["templstack:content", "navigate", [s.doc.body]],
    ],
  );
});

test("navigate: a view the browser rendered is announced once, as navigate, never also as block", async (t) => {
  const s = await viewSetup(t);
  const log = heard(s.doc, ["templstack:navigate", "templstack:content"]);
  s.click("to/a");
  await flush();
  await flush();
  assert.deepEqual(
    log.map(([type, cause]) => [type, cause]),
    [
      ["templstack:navigate", "page"],
      ["templstack:content", "navigate"],
    ],
  );
  assert.deepEqual(log[1][2], regionElements(s.doc));
  assert.equal(s.renders.at(-1), "browser");
});
