// templstack:content lists no element that is inside another listed element,
// for every cause, not block alone (appEvents.js announceContent): a
// listener of the event before (templstack:shard, templstack:navigate) may
// have moved one listed element into another, and the content event then
// lists the outer one alone. Cause ready lists the body; an element given
// twice is listed once.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { runtimeUrl } from "../bind.js";
import { boot as bootWith } from "../runtime.js";
import { announceContent } from "../appEvents.js";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";
import { shard } from "./liveFake.mjs";
import { setup as regionSetup } from "./navigateRegionFake.mjs";

const flush = async () => {
  for (let i = 0; i < 6; i++) await settle();
};

/**
 * contentOf records the templstack:content events of doc as [cause,
 * elements].
 */
const contentOf = (doc) => {
  const log = [];
  doc.addEventListener("templstack:content", (e) => log.push([e.detail.cause, e.detail.elements]));
  return log;
};

test("shard: an element a templstack:shard listener moved into another listed element is not listed", async () => {
  const { fetch, requests } = fakeFetch(null);
  const doc = makeDocument(h("section", {}, shard("search", "1", [], [[0, "t", ""]], "old")));
  doc.fragments.set("<new>", () => [h("div", { id: "outer" }), h("p", { id: "inner" }, "inner"), h("p", { id: "last" }, "last")]);
  const log = contentOf(doc);
  const shardEvents = [];
  doc.addEventListener("templstack:shard", (e) => {
    shardEvents.push(e.detail.elements.map((el) => el.getAttribute("id")));
    doc.getElementById("outer").appendChild(doc.getElementById("inner"));
  });
  const owner = start(doc, {}, { fetch });
  owner.signals.get("0").set("go");
  await flush();
  requests[0].respond(200, "text/html; charset=utf-8", "<new>");
  await flush();
  assert.deepEqual(shardEvents, [["outer", "inner", "last"]], "the shard event lists all three, as they were");
  assert.deepEqual(
    log.map(([cause, elements]) => [cause, elements.map((el) => el.getAttribute("id"))]),
    [["shard", ["outer", "last"]]],
  );
});

test("navigate: top-level elements of the region a templstack:navigate listener nested: the inner one is not listed", async (t) => {
  const s = await regionSetup(t);
  const log = contentOf(s.doc);
  s.doc.addEventListener("templstack:navigate", () => {
    s.doc.querySelector("h1").appendChild(s.doc.getElementById("regionText"));
  });
  s.click("to/b");
  await flush();
  assert.equal(log.length, 1);
  const [cause, elements] = log[0];
  assert.equal(cause, "navigate");
  assert.deepEqual(
    elements.map((el) => el.localName + ":" + (el.getAttribute("id") ?? "")),
    ["h1:", "form:region"],
    "the paragraph now inside the heading is dropped",
  );
});

test("ready: the body is listed, though elements inside it are", async () => {
  const doc = withToken(
    makeDocument(
      h(
        "html",
        {},
        h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken })),
        h("body", {}, h("div", { id: "d" }, h("p", { id: "p" }, "x"))),
      ),
    ),
  );
  doc.defaultView = { location: { href: "https://site.test/" } };
  const log = contentOf(doc);
  await bootWith(doc, async (name) => {
    if (name === "exprs.js") return { default: {} };
    if (name === "pages.js") return { default: null };
    return { install: () => {} };
  });
  await flush();
  assert.deepEqual(log, [["ready", [doc.body]]]);
});

test("a call lists an element given twice once, and one inside another given with it not at all", () => {
  const inner = h("p", {}, "inner");
  const outer = h("div", {}, inner);
  const after = h("p", {}, "after");
  const doc = makeDocument(h("html", {}, h("body", {}, outer, after)));
  const log = contentOf(doc);
  announceContent(doc, "shard", [after, outer, after, inner, outer]);
  assert.deepEqual(log, [["shard", [outer, after]]], "document order, each once");
  announceContent(doc, "ready", [doc.body, outer, doc.body, inner]);
  assert.deepEqual(log[1], ["ready", [doc.body]]);
});
