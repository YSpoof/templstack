// One key for a layout and its pages (docs/urlstate.md): the bindings of a
// handle (rx.NewQueryState, NewQueryFlagState, NewSnapshotState) carry the
// word "shared", and every such binding of one kind and key maps to the
// one registry entry's signal, whoever binds first. The entry lives while
// any of its declarations lives: its write-back with it, its render flag
// the OR of theirs. A direct binding meeting a handle's, or a handle's of
// another initial, is refused, naming the handle as the way to share.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import { clock, settle } from "./taskEnd.mjs";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import * as $ from "../expr.js";
import { createOwner, untracked } from "../reactive.js";
import { decodeSignal } from "../wire.js";
import { renderContext } from "../blockRender.js";
import { viewSlots } from "../blockIsland.js";
import { storeSnapshot } from "../snapshot.js";
import { applyUrl, queryWriteDelay, setAddressWriter, stateKeys, stateSignals } from "../urlState.js";

// page returns a document at href with the contexts of its layouts (the
// document's owner) and of a page region under them, and the errors and
// address writes it records.
const page = (t, href) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  t.after(() => (console.error = original));
  const doc = makeDocument(h("html", {}, h("body", {})));
  const window = withWindow(doc, href);
  const written = [];
  setAddressWriter(doc, (url) => {
    written.push(url.href);
    window.location = url;
  });
  const top = createOwner(new Map());
  const layout = { signals: top.signals, owner: top, page: top, root: doc, view: window };
  const region = () => {
    const owner = createOwner(top.signals, top);
    return { ...layout, owner, page: owner, top };
  };
  return { doc, window, top, layout, region, errors, written };
};

const q = (id, value, ...words) => [id, "t", value, ["q", "q", "", ...words]];
const value = (s) => untracked(() => s.value());

test("a layout's and its page's handle bindings are one signal; the entry outlives the page region", async (t) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const s = page(t, "https://site.test/list?q=go");
  const layoutQ = decodeSignal(q(1, "go", "shared"), s.layout);
  const first = s.region();
  const pageQ = decodeSignal(q("0:0", "go", "shared"), first);
  assert.equal(pageQ, layoutQ);
  assert.deepEqual([...stateSignals(s.doc, "q").keys()], ["q"]);
  first.page.dispose();
  // A new page region under the same layout binds to the kept entry and
  // reads its current value.
  layoutQ.set("rust");
  const next = s.region();
  assert.equal(decodeSignal(q("0:0", "go", "shared"), next), layoutQ);
  assert.equal(value(layoutQ), "rust");
  await settle();
  mock.timers.tick(queryWriteDelay);
  assert.deepEqual(s.written, ["https://site.test/list?q=rust"]);
  assert.deepEqual(s.errors, []);
  s.top.dispose();
  assert.deepEqual([...stateSignals(s.doc, "q").keys()], []);
});

test("the page region binds first: its signal is the entry's, and the write-back lives on with the layout's binding", async (t) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const s = page(t, "https://site.test/list");
  const region = s.region();
  const pageQ = decodeSignal(q("0:0", "", "shared"), region);
  const layoutQ = decodeSignal(q(1, "", "shared"), s.layout);
  assert.equal(layoutQ, pageQ);
  region.page.dispose();
  layoutQ.set("go");
  await settle();
  mock.timers.tick(queryWriteDelay);
  assert.deepEqual(s.written, ["https://site.test/list?q=go"]);
  applyUrl(s.doc, new URL("https://site.test/list?q=x"));
  assert.equal(value(layoutQ), "x");
});

test("only pages hold the handle: the entry and its write-back end with the page, as a direct binding's", async (t) => {
  clock(t, { apis: ["setTimeout", "Date"] });
  const s = page(t, "https://site.test/list");
  const region = s.region();
  const pageQ = decodeSignal(q("0:0", "", "shared"), region);
  region.page.dispose();
  assert.deepEqual([...stateSignals(s.doc, "q").keys()], []);
  pageQ.set("go");
  await settle();
  mock.timers.tick(queryWriteDelay);
  assert.deepEqual(s.written, []);
});

test("the render flag is the OR of the live declarations, recomputed when one goes", (t) => {
  const s = page(t, "https://site.test/list");
  decodeSignal(q(1, "", "shared"), s.layout);
  assert.deepEqual(stateKeys(s.doc), ["q"]);
  const region = s.region();
  decodeSignal(q("0:0", "", "shared", "render"), region);
  assert.deepEqual(stateKeys(s.doc), []);
  region.page.dispose();
  assert.deepEqual(stateKeys(s.doc), ["q"]);
});

test("a direct binding and a handle's, or two handle bindings of another initial, are refused with the way to share", (t) => {
  const s = page(t, "https://site.test/list");
  const layoutQ = decodeSignal(q(1, "", "shared"), s.layout);
  const direct = decodeSignal(q("0:0", ""), s.region());
  const other = decodeSignal(["0:1", "t", "", ["q", "q", "x", "shared"]], s.region());
  const flag = decodeSignal(["0:2", "b", false, ["q", "q", false, "flag", "shared"]], s.region());
  assert.notEqual(direct, layoutQ);
  assert.notEqual(other, layoutQ);
  assert.notEqual(flag, layoutQ);
  assert.equal(s.errors.length, 1, s.errors.join("\n")); // reported once per key
  assert.match(s.errors[0], /q q is bound to another signal: a layout and its pages share a key through one handle, rx\.NewQueryState, NewQueryFlagState or NewSnapshotState, and its Use\(ctx\) in each template/);
  const t2 = page(t, "https://site.test/list");
  decodeSignal(q(1, ""), t2.layout);
  decodeSignal(q("0:0", "", "shared"), t2.region());
  assert.equal(t2.errors.length, 1);
});

test("a snapshot handle's bindings are one signal too", (t) => {
  const s = page(t, "https://site.test/list");
  const layoutD = decodeSignal([1, "t", "", ["s", "draft", "shared"]], s.layout);
  layoutD.set("typed");
  const pageD = decodeSignal(["0:0", "t", "", ["s", "draft", "shared"]], s.region());
  assert.equal(pageD, layoutD);
  assert.deepEqual([...stateSignals(s.doc, "s").keys()], ["draft"]);
  assert.deepEqual(s.errors, []);
});

test("a page view's handle follows the layout's signal both ways", async (t) => {
  const s = page(t, "https://site.test/list?q=go");
  const layoutQ = decodeSignal(q(1, "go", "shared"), s.layout);
  layoutQ.set("rust");
  const ctx = { ...s.region(), table: {}, token: "T" };
  const slots = viewSlots(ctx, new URL("https://site.test/list?q=go"));
  const b = renderContext(ctx, slots, true);
  const viewQ = $.query(b, "q", "t", "", false, true);
  const viewFlag = $.queryFlag(b, "open", false, true);
  const viewD = b.snapshot("draft", "t", "", true);
  assert.equal(value(viewQ), "go"); // the destination's address, as the server renders it
  slots.bind(ctx);
  // The address is the truth: the layout's signal takes the view's value.
  assert.deepEqual([value(viewQ), value(layoutQ)], ["go", "go"]);
  viewQ.set("zig");
  await settle();
  assert.equal(value(layoutQ), "zig");
  layoutQ.set("rust");
  await settle();
  assert.equal(value(viewQ), "rust");
  assert.deepEqual([...stateSignals(s.doc, "q").keys()].sort(), ["open", "q"]);
  assert.equal(stateSignals(s.doc, "q").get("open").flag, true);
  assert.equal(stateSignals(s.doc, "s").get("draft").signal, viewD);
  assert.deepEqual(s.errors, []);
});

test("a direct snapshot binding and a handle's of its key: the second is refused with the way to share", (t) => {
  const direct = ["s", "draft"];
  const handle = ["s", "draft", "shared"];
  for (const [first, second] of [[direct, handle], [handle, direct]]) {
    const s = page(t, "https://site.test/list");
    const a = decodeSignal([1, "t", "", first], s.layout);
    const b = decodeSignal(["0:0", "t", "", second], s.region());
    assert.notEqual(b, a);
    assert.equal(stateSignals(s.doc, "s").get("draft").signal, a);
    assert.equal(s.errors.length, 1, s.errors.join("\n"));
    assert.match(s.errors[0], /binding "draft" skipped .*s draft is bound to another signal: a layout and its pages share a key through one handle, rx\.NewQueryState, NewQueryFlagState or NewSnapshotState, and its Use\(ctx\) in each template/);
  }
});

// The words of a binding come in one order, flag, shared, render, each at
// most once; a snapshot's only word is shared.
test("binding words out of order, repeated or unknown are refused as malformed", (t) => {
  const bindings = [
    ["b", false, ["q", "q", false, "shared", "flag"]],
    ["b", false, ["q", "q", false, "render", "flag"]],
    ["t", "", ["q", "q", "", "render", "shared"]],
    ["t", "", ["q", "q", "", "shared", "shared"]],
    ["t", "", ["q", "q", "", "other"]],
    ["t", "", ["s", "q", "render"]],
    ["t", "", ["s", "q", "shared", "shared"]],
  ];
  for (const [type, initial, binding] of bindings) {
    const s = page(t, "https://site.test/list");
    decodeSignal([1, type, initial, binding], s.layout);
    assert.deepEqual([...stateSignals(s.doc, binding[0]).keys()], [], JSON.stringify(binding));
    assert.equal(s.errors.length, 1, JSON.stringify(binding));
    assert.match(s.errors[0], /binding "q" skipped .*malformed binding/);
  }
  const s = page(t, "https://site.test/list");
  decodeSignal([1, "b", false, ["q", "q", false, "flag", "shared", "render"]], s.layout);
  assert.deepEqual([...stateSignals(s.doc, "q").keys()], ["q"]);
  assert.deepEqual(s.errors, []);
});

test("a shared snapshot with two live bindings is stored once, in one write of the entry's record", (t) => {
  const s = page(t, "https://site.test/list");
  const writes = [];
  const items = new Map();
  s.window.sessionStorage = {
    getItem: (key) => items.get(key) ?? null,
    setItem: (key, value) => {
      writes.push(key);
      items.set(key, value);
    },
    removeItem: (key) => items.delete(key),
  };
  const binding = ["s", "draft", "shared"];
  const layoutD = decodeSignal([1, "t", "", binding], s.layout);
  const pageD = decodeSignal(["0:0", "t", "", binding], s.region());
  pageD.set("typed");
  assert.equal(value(layoutD), "typed");
  storeSnapshot(s.doc, "k1", new URL("https://site.test/list"), "b1", "v1");
  assert.equal(writes.filter((key) => key === "templstack:snapshot:k1").length, 1);
  assert.deepEqual(JSON.parse(items.get("templstack:snapshot:k1")).values, { draft: ["t", "typed"] });
  assert.deepEqual(s.errors, []);
});
