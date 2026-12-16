// The debug list (add-debug-signals): data-ts-debug="TOKEN signals" on a
// development page lists the page's signals as text.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { start } from "./testStart.mjs";
import { start as startRuntime } from "../runtime.js";
import { comment, fakeFetch, h, makeDocument, testToken, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";

const table = { e0: [[(n, s) => () => { n.set($.add(n.get(), 1n)); s.set(`${s.get()}!`); }, ["si", "st"]]] };
const payload = [[0, "i", "2"], [1, "t", "<b>x</b>"]];

// loaded waits for the list's module, imported on demand, to fill el.
const loaded = async (el) => {
  for (let i = 0; i < 100 && el.textContent === ""; i++) await settle();
  return el.textContent;
};

const page = () => {
  const list = h("pre", { "data-ts-debug": "signals" });
  const button = h("button", { "data-ts-e0.0": `e click ${JSON.stringify(payload)}` });
  return { list, button, doc: makeDocument(button, list) };
};

// Scenarios "Counter" and "Value as text".
test("a development page lists its signals as text and follows them", async () => {
  const { list, button, doc } = page();
  const owner = start(doc, table, { dev: true });
  assert.equal(await loaded(list), `0 i = 2\n1 t = "<b>x</b>"`);
  assert.equal(list.childNodes.length, 1, "one text node, no element");
  button.dispatch("click");
  await settle();
  assert.equal(list.textContent, `0 i = 3\n1 t = "<b>x</b>!"`);
  owner.dispose();
});

test("identities added later appear within a second; the list stops with its part", async (t) => {
  t.mock.timers.enable({ apis: ["setInterval"] });
  const { list, doc } = page();
  const owner = start(doc, table, { dev: true });
  await loaded(list);
  owner.signals.set('"1:0"', { get: () => [{ Name: "a", N: 2n }] });
  t.mock.timers.tick(1000);
  await settle();
  assert.equal(list.textContent, `0 i = 2\n1 t = "<b>x</b>"\n1:0 derived = [{Name: "a", N: 2}]`);
  owner.dispose();
  owner.signals.set('"2:0"', { get: () => 1n });
  t.mock.timers.tick(5000);
  await settle();
  assert.ok(!list.textContent.includes("2:0"));
});

// A shard rendered again may redefine a derived value or redeclare a signal
// with another type under the same identity: the map's size stays, its
// entry changes.
test("an entry replaced under the same identity is read anew", async (t) => {
  t.mock.timers.enable({ apis: ["setInterval"] });
  const { list, doc } = page();
  const owner = start(doc, table, { dev: true });
  await loaded(list);
  owner.signals.set('"1:0"', { get: () => 1n });
  t.mock.timers.tick(1000);
  await settle();
  owner.signals.set('"1:0"', { get: () => 2n });
  t.mock.timers.tick(1000);
  await settle();
  assert.ok(list.textContent.endsWith("1:0 derived = 2"), list.textContent);
  owner.dispose();
});

// A long value is cut after 500 characters, never inside a surrogate pair,
// and is not turned into text past the cut.
test("a long value is cut whole characters, without building the rest", async (t) => {
  t.mock.timers.enable({ apis: ["setInterval"] });
  const { list, doc } = page();
  const owner = start(doc, table, { dev: true });
  await loaded(list);
  let reads = 0;
  const row = { get N() { reads++; return 1n; } };
  owner.signals.set('"1:0"', { get: () => `${"a".repeat(498)}😀b` });
  owner.signals.set('"1:1"', { get: () => Array.from({ length: 10_000 }, () => row) });
  t.mock.timers.tick(1000);
  await settle();
  const [emoji, rows] = list.textContent.split("\n").slice(2);
  assert.equal(emoji, `1:0 derived = "${"a".repeat(498)}…`);
  assert.ok(rows.endsWith("…") && rows.length < 600, rows.length);
  assert.ok(reads < 200, `read ${reads} fields`);
  owner.dispose();
});

// Scenario "Forged marker on a production page".
test("without development mode, or without the token, nothing is listed", async () => {
  const prod = page();
  const pages = [start(prod.doc, table)];
  const forged = page();
  forged.list.setAttribute("data-ts-debug", "signals");
  pages.push(startRuntime(forged.doc, table, { token: testToken, dev: true }));
  for (let i = 0; i < 20; i++) await settle();
  assert.equal(prod.list.textContent, "");
  assert.equal(forged.list.textContent, "");
  for (const p of pages) p.dispose();
});

// The list inside a shard is bound again with the new content; a signal of
// the shard's scope redeclared with another type is a new entry under the
// same identity, which the list reads within a second.
test("the list inside a shard follows a signal redeclared with another type", async (t) => {
  t.mock.timers.enable({ apis: ["setInterval"] });
  const content = (variant) => [
    h("pre", { "data-ts-debug": "signals" }),
    h("p", { "data-ts-f0.0": `e click ${JSON.stringify([["1:0", ...(variant === "first" ? ["t", "a"] : ["i", "7"])]])}` }),
  ];
  const shardTable = { ...table, f0: [[(s) => () => s.get(), "s"]] };
  const { fetch } = fakeFetch((r) => [200, "text/html; charset=utf-8", `<p>${r.body.args[0][2]}</p>`]);
  const doc = makeDocument(comment(`ts# panel 1 ${JSON.stringify([[2, "t", "first"]])}`), ...content("first"), comment("/ts#"));
  doc.fragments.set("<p>again</p>", () => content("again"));
  const owner = start(doc, shardTable, { fetch, dev: true });
  await loaded(doc.querySelector("pre"));
  t.mock.timers.tick(1000);
  await settle();
  assert.equal(doc.querySelector("pre").textContent, `2 t = "first"\n1:0 t = "a"`, "a later identity of the shard");
  owner.signals.get("2").set("again");
  for (let i = 0; i < 10; i++) await settle();
  const list = doc.querySelector("pre");
  t.mock.timers.tick(1000);
  for (let i = 0; i < 10; i++) await settle();
  assert.match(await loaded(list), /1:0 i = 7/);
  owner.dispose();
});

// A storage signal (add-storage-signals) shows the value read from storage,
// not the declaration's own copy, which keeps the initial value.
test("a storage signal is listed with its stored value", async (t) => {
  const list = h("pre", { "data-ts-debug": "signals" });
  const button = h("button", { "data-ts-e0.0": `e click ${JSON.stringify([[0, "i", "2"], [1, "t", "", ["l", "name"]]])}` });
  const doc = makeDocument(button, list);
  const window = withWindow(doc, "https://site.test/");
  window.localStorage = { getItem: (key) => (key === "name" ? '"Ana"' : null), setItem: () => {}, removeItem: () => {} };
  const owner = start(doc, table, { dev: true });
  t.after(() => owner.dispose());
  assert.equal(await loaded(list), `0 i = 2\n1 t = "Ana"`);
});
