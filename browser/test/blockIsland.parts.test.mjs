// The parts of a page view's render beside b.island (blockIsland.js
// viewSlots): b.snapshot binds its signal as ["s", KEY] and b.stored as
// [KIND, KEY], which an island's payload carries after the signal's entry;
// the keys each accepts; and $.query, $.queryFlag, b.stored and b.snapshot
// throw inside a block, as b.island does (blockIsland.test.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { renderContext } from "../blockRender.js";
import { blockState, pageSlots } from "../blockSlots.js";
import { viewSlots } from "../blockIsland.js";

const render = (view, table = {}) => {
  const ctx = { table, token: "T", signals: new Map() };
  const b = renderContext(ctx, viewSlots(ctx), true);
  return view(b);
};

/** payloadOf returns the payload of the island comment in html. */
const payloadOf = (html) => JSON.parse(/^<!--ts# T twin\.feed 0\.1 defer (.*)--><!--\/ts# T-->$/.exec(html)[1]);

test("b.snapshot binds its signal as [\"s\", KEY]; an island's payload carries it after the entry", () => {
  const entry = payloadOf(render((b) => b.island("defer", "twin.feed", [b.snapshot("draft", "t", "hello")], null)))[0];
  assert.deepEqual(entry.slice(1), ["t", "hello", ["s", "draft"]]);
});

test("b.stored binds its signal as [KIND, KEY] for each kind", () => {
  for (const kind of ["l", "t", "m"]) {
    const entry = payloadOf(render((b) => b.island("defer", "twin.feed", [b.stored(kind, "fav:v1", "i", 3n)], null)))[0];
    assert.deepEqual(entry.slice(1), ["i", "3", [kind, "fav:v1"]], kind);
  }
});

test("a snapshot key is a letter then up to 31 letters, digits, dots, underscores or hyphens", () => {
  for (const key of ["a", "Draft.v1_x-y", "a".repeat(32)]) assert.equal(render((b) => b.snapshot(key, "t", "").value()), "", key);
  for (const key of ["", "1a", "_a", "a b", "a:b", "a/b", "é", "a".repeat(33), 7, null]) {
    assert.throws(() => render((b) => b.snapshot(key, "t", "")), /snapshot of key/, String(key));
  }
});

test("a storage key is a letter then up to 63 letters, digits, dots, underscores, colons or hyphens, not starting with templstack; the kind is l, t or m", () => {
  for (const key of ["a", "fav:v1.x_y-z", "a".repeat(64), "templ"]) assert.equal(render((b) => b.stored("l", key, "t", "x").value()), "x", key);
  for (const key of ["", "1a", "a b", "a/b", "a".repeat(65), "templstack", "TemplStack.x", "templstackKey", 7]) {
    assert.throws(() => render((b) => b.stored("l", key, "t", "x")), /storage signal/, String(key));
  }
  for (const kind of ["s", "q", "", "L", "M"]) assert.throws(() => render((b) => b.stored(kind, "fav", "t", "x")), /storage signal/, kind);
});

const parts = {
  query: (b) => $.query(b, "page", "i", 1n),
  queryFlag: (b) => $.queryFlag(b, "add"),
  stored: (b) => b.stored("l", "fav", "t", ""),
  snapshot: (b) => b.snapshot("draft", "t", ""),
};

for (const [name, call] of Object.entries(parts)) {
  test(`b.${name} inside a block, or in a render without the page's slots, throws: the generator stops such a page`, () => {
    const table = { e: [[() => (b) => call(b), []]] };
    assert.throws(() => render((b) => b.block("e.0", []), table), new RegExp(`b\\.${name} inside a block`));
    const ctx = { table, token: "T", signals: new Map() };
    const slots = blockState(ctx);
    slots.begin(null);
    assert.throws(() => call(renderContext(ctx, slots, true)), new RegExp(`b\\.${name} inside a block`));
    assert.throws(() => call(renderContext(ctx, pageSlots(ctx), true)), new RegExp(`b\\.${name} inside a block`));
  });
}
