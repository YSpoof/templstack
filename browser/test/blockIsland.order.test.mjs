// The order of a struct's keys in a page view (struct-literals-in-declaration-order):
// a signal's value, a storage signal's initial among them, is encoded by
// its type, in the order of the type's fields, so two declarations of one
// key whose literals list the fields in other orders carry the same text;
// a struct passed as a plain island argument is written in its object's
// own key order, which the generator makes the type's, as the server's.
import { test } from "node:test";
import assert from "node:assert/strict";
import { renderContext } from "../blockRender.js";
import { viewSlots } from "../blockIsland.js";

const render = (view) => {
  const ctx = { table: {}, token: "T", signals: new Map() };
  return view(renderContext(ctx, viewSlots(ctx), true));
};

/** payloadOf returns the payload of the island comment in html. */
const payloadOf = (html) => /^<!--ts# T twin\.feed 0\.1 defer (.*)--><!--\/ts# T-->$/.exec(html)[1];

const point = "{X:i,Y:i,Name:t}";

test("a storage signal's initial travels in its type's field order, whatever the order of its object's keys", () => {
  const texts = [{ X: 1n, Y: 2n, Name: "p" }, { Name: "p", Y: 2n, X: 1n }].map((initial) =>
    payloadOf(render((b) => b.island("defer", "twin.feed", [b.stored("m", "pos", point, initial)], null))),
  );
  assert.equal(texts[0], texts[1]);
  assert.deepEqual(JSON.parse(texts[0])[0].slice(1), [point, { X: "1", Y: "2", Name: "p" }, ["m", "pos"]]);
});

test("a struct island argument travels in its object's key order: the generator writes the type's", () => {
  const text = (v) => payloadOf(render((b) => b.island("defer", "twin.feed", [v], null)));
  assert.equal(text({ X: 1n, Y: 2n, Name: "p" }), '[{"X":"1","Y":"2","Name":"p"}]');
  assert.equal(text({ Name: "p", Y: 2n, X: 1n }), '[{"Name":"p","Y":"2","X":"1"}]');
});
