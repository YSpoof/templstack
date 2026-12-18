// What the window's memory keeps for a Memory key that pages of one
// document declare differently (memory-state-shared-by-a-document): the
// current value once set, also one equal to the setting page's initial,
// and the declaration's type, so a page of another type starts from its own
// initial value.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { setup as setupRegion, settle, table, text } from "./navigateRegionFake.mjs";

table.e21 = [
  [(n) => () => n.set(5n), ["si"]], // e21.0: set 5
  [(n) => () => n.set(0n), ["si"]], // e21.1: set 0
  [(n) => () => n.set("x"), ["st"]], // e21.2: set "x"
  [(n) => () => n.set("y".repeat(70000)), ["st"]], // e21.3: set a value longer than storedBytes
];

/**
 * pages returns show, which binds a document of the nodes in one window,
 * the way a navigation in place shows the next page: the page before is
 * disposed first.
 */
const pages = (t) => {
  const errors = captureErrors(t);
  let window;
  let owner;
  const show = (...nodes) => {
    owner?.dispose();
    const doc = makeDocument(h("html", {}, h("body", {}, ...nodes)));
    if (window === undefined) window = withWindow(doc, "https://site.test/");
    else doc.defaultView = window;
    owner = start(doc, table);
    return doc;
  };
  return { show, errors };
};

const click = async (doc, id) => {
  doc.getElementById(id).dispatch("click");
  await settle();
};

// Page A declares Memory("n", 1), page B Memory("n", 0); no layout does.
const pageA = () => [h("p", { id: "n" }, ...reactive("e2.0", [[0, "i", "1", ["m", "n"]]], "1"))];
const pageB = () => {
  const n = [0, "i", "0", ["m", "n"]];
  return [h("button", { id: "five", ...on("click", "e21.0", [n]) }), h("button", { id: "zero", ...on("click", "e21.1", [n]) }), h("p", { id: "n" }, ...reactive("e2.0", [n], "0"))];
};

test("a Memory value equal to the setting page's initial is kept for a page of another initial", async (t) => {
  const p = pages(t);
  const b = p.show(...pageB());
  await click(b, "five");
  await click(b, "zero");
  assert.equal(text(b, "n"), "0");
  const a = p.show(...pageA());
  assert.equal(text(a, "n"), "0", "the current value, not A's initial");
  assert.deepEqual(p.errors, []);
});

test("a Memory value never set leaves each page its own initial", async (t) => {
  const p = pages(t);
  p.show(...pageB());
  const a = p.show(...pageA());
  assert.equal(text(a, "n"), "1");
});

test("a Memory value of another type reads as the reader's initial, and its set replaces it", async (t) => {
  const p = pages(t);
  const b = p.show(...pageB());
  await click(b, "five");
  const k = [0, "t", "", ["m", "n"]];
  const s = p.show(h("button", { id: "x", ...on("click", "e21.2", [k]) }), h("p", { id: "n" }, ...reactive("e2.0", [k], "")));
  assert.equal(text(s, "n"), "", "not the int's text \"5\"");
  await click(s, "x");
  assert.equal(text(s, "n"), "x");
  const again = p.show(...pageB());
  assert.equal(text(again, "n"), "0", "the string replaced the int: B starts from its initial");
  assert.deepEqual(p.errors, []);
});

// Memory is the page's own memory, as any signal's value: no length limit,
// unlike the storage areas' quota.
test("a Memory value longer than the storage limit survives a region swap and a body swap", async (t) => {
  const errors = captureErrors(t);
  const long = [10, "t", "", ["m", "long"]];
  const s = await setupRegion(t, {
    extra: () => ({
      layout: [h("button", { id: "long", ...on("click", "e21.3", [long]) }), h("p", { id: "layoutLong" }, ...reactive("e2.0", [long], ""))],
      region: [h("p", { id: "pageLong" }, ...reactive("e2.0", [["0:5", "t", "", ["m", "long"]]], ""))],
    }),
  });
  await click(s.doc, "long");
  const lengths = () => [text(s.doc, "layoutLong").length, text(s.doc, "pageLong").length];
  assert.deepEqual(lengths(), [70000, 70000]);
  s.click("to/b");
  await settle();
  assert.deepEqual(lengths(), [70000, 70000], "after a region swap");
  s.click("to/c");
  await settle();
  assert.deepEqual(s.swaps, [["/b", "page"], ["/c", "body"]]);
  assert.deepEqual(lengths(), [70000, 70000], "after a body swap");
  assert.deepEqual(errors, []);
});
