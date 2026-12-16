// A run's element reference reaches the element its own render bound, or
// nothing (handler-runs-to-its-end): a handler that goes on after its shard
// rendered again never acts on another row's element that now holds the
// same identity.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { fakeFetch, h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";
import { flush, realEvents, shard, trigger } from "./frameworkEventsFake.mjs";

const seen = [];
const table = {
  c8: [
    [(id, r, p) => async () => { await p.call(id); r.focus(); await p.call(id); seen.push(id); }, "trp"], // c8.0
    [(msg, r, p) => async () => { msg.set(await p.call()); r.focus(); seen.push("done"); }, "srp"], // c8.1
    [(n) => String(n.get()), "s"], // c8.2
    [(p) => async () => { await p.call(); }, "p"], // c8.3
    [(r, p) => async () => { await p.call(); r.focus(); seen.push("done"); }, "rp"], // c8.4
  ],
};

const json = (type, value) => JSON.stringify([type, value]);

/**
 * page binds a document whose shard (instance 1, argument signal 0) holds
 * content(), after outside; render() renders it again with content() anew.
 */
const page = (t, content, outside = []) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, { ignoreAbort: true });
  const doc = realEvents(makeDocument(...outside, ...shard("s", "1", [[0, "t", ""]], ...content())));
  withWindow(doc);
  doc.fragments.set("<again>", content);
  const owner = start(doc, table, { fetch });
  const calls = () => requests.filter((r) => String(r.url).includes("/_templstack/call/"));
  let renders = 0;
  const render = async () => {
    owner.signals.get("0").set(`render ${++renders}`);
    await flush();
    requests.filter((r) => String(r.url).includes("/_templstack/shard/")).at(-1).respond(200, "text/html; charset=utf-8", "<again>");
    await flush();
  };
  return { errors, doc, calls, render };
};

// rows makes one keyed row per key, numbering the refs in render order as
// the server does; each row's button runs c8.0 with its key and its ref.
const rows = (keys) =>
  h(
    "ul",
    {},
    keys.map((key, i) => h("li", { "data-templstack-key": key }, h("input", { "data-ts-ref": `1:${i}`, name: key }), h("button", on("click", "c8.0", [key, `1:${i}`, "app.save"])))),
  );
const input = (doc, key) => doc.querySelector(`input[name=${key}]`);
const focused = (el) => el.focusOptions.length;

// Scenario "Element kept by the render", and a keyed row moved: the ref
// follows the row's own element, not the identity now at its place.
test("a moved row's handler focuses its own kept element and calls with its own key", async (t) => {
  let keys = ["a", "b"];
  const p = page(t, () => [rows(keys)]);
  const a = input(p.doc, "a");
  p.doc.querySelector("button").dispatch("click"); // row a
  await flush();
  keys = ["b", "a"];
  await p.render();
  assert.equal(input(p.doc, "a"), a, "the row's element was kept");
  p.calls()[0].respond(200, "application/json", json("t", ""));
  await flush();
  assert.deepEqual([focused(a), focused(input(p.doc, "b"))], [1, 0]);
  assert.deepEqual(p.calls()[1].body, ["a"]);
  p.calls()[1].respond(200, "application/json", json("t", ""));
  await flush();
  assert.deepEqual(seen, ["a"]);
  assert.deepEqual(p.errors, []);
});

// Scenario "Identity moved to another element".
test("a removed row's ref does nothing, also when its identity names another element now", async (t) => {
  let keys = ["a"];
  const p = page(t, () => [rows(keys)]);
  const a = input(p.doc, "a");
  p.doc.querySelector("button").dispatch("click");
  await flush();
  keys = ["z"];
  await p.render();
  p.calls()[0].respond(200, "application/json", json("t", ""));
  await flush();
  assert.deepEqual([focused(a), focused(input(p.doc, "z"))], [0, 0]);
  assert.equal(p.calls().length, 2, "the handler went on");
  assert.deepEqual(p.errors, []);
});

// Scenario "Row removed during the call": the shard's own state shows the
// write, the row's ref does nothing, nothing is reported.
test("a removed row's handler writes the shard's state and its ref does nothing", async (t) => {
  const msg = ["1:9", "t", ""];
  let keys = ["a", "b"];
  const content = () => [
    h("ul", {}, keys.map((key, i) => h("li", { "data-templstack-key": key }, h("input", { "data-ts-ref": `1:${i}`, name: key }), h("button", on("click", "c8.1", [msg, `1:${i}`, "app.del"]))))),
    h("span", {}, ...reactive("c8.2", [msg], "")),
  ];
  const p = page(t, content);
  const b = input(p.doc, "b");
  p.doc.querySelectorAll("button")[1].dispatch("click"); // row b
  await flush();
  keys = ["a"];
  await p.render();
  p.calls()[0].respond(200, "application/json", json("t", "refused"));
  await flush();
  assert.deepEqual([seen, p.doc.querySelector("span").textContent], [["done"], "refused"]);
  assert.deepEqual([focused(b), focused(input(p.doc, "a"))], [0, 0]);
  assert.deepEqual(p.errors, []);
});

// A ref the run's render did not bind (the page's, used from a shard's
// handler) names the element its identity names when the method runs.
test("a page ref used by a shard's handler reaches the page's element after the render", async (t) => {
  const outside = h("input", { "data-ts-ref": "7" });
  const p = page(t, () => [h("button", on("click", "c8.4", [7, "app.save"]))], [outside]);
  p.doc.querySelector("button").dispatch("click");
  await flush();
  await p.render();
  p.calls()[0].respond(200, "application/json", json("t", ""));
  await flush();
  assert.deepEqual([seen, focused(outside)], [["done"], 1]);
  assert.deepEqual(p.errors, []);
});

// A flash handler's ref is pinned too, though the handler has an owner of
// its own (bind.js).
test("a flash handler's ref reaches its render's element or nothing", async (t) => {
  let key = "a";
  const content = () => [h("li", { "data-templstack-key": key }, h("input", { "data-ts-ref": "1:0", name: key })), h("ol", trigger("flash", "c8.4", ["1:0", "app.flash"]))];
  const p = page(t, content, [h("button", on("click", "c8.3", ["app.save"]))]);
  const a = input(p.doc, "a");
  p.doc.querySelector("button").dispatch("click");
  await flush();
  p.calls()[0].respond(200, "application/json", json("t", ""), "", { "X-Templstack-Flash": "success%3ASaved" });
  await flush();
  assert.equal(p.calls().length, 2, "the flash handler called");
  key = "z";
  await p.render();
  p.calls()[1].respond(200, "application/json", json("t", ""));
  await flush();
  assert.deepEqual([seen, focused(a), focused(input(p.doc, "z"))], [["done"], 0, 0]);
  assert.deepEqual(p.errors, []);
});
