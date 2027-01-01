// The visitor the page on screen is of by now (visitor.js visitorNow): what
// its layouts and kept elements hold stays for that one alone, not for the one
// the page was rendered for. A renewal is the same person's; a page of no one
// where ann signed in and that stayed is hers, and its layouts, rendered for
// no one, are not the next page's.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { visitorAnswered, visitorSent } from "../visitor.js";
import { h } from "./fakeDom.mjs";
import { layout, settle, setup, text } from "./navigateRegionFake.mjs";

const [ann, ann2, bob] = ["1", "2", "4"].map((digit) => digit.repeat(16));

const field = (id, signal) => h("input", { id, "data-ts-model": JSON.stringify([[signal, "t", ""]]) });
const extra = () => ({ layout: [field("note", 20), h("aside", { id: "cart", "data-templstack-keep": "" }, field("wish", 21))] });

/** page is /a of the visitor from, who became now, with typed in a field of the layout and one of a kept element. */
const page = async (t, from, now, options = {}) => {
  const s = await setup(t, { visitor: from, extra, ...options });
  visitorAnswered(s.window, from ?? "", new Response(null, { headers: { "X-Templstack-Visitor": now } }), { content: false, moved: true });
  const at = (id) => s.doc.getElementById(id);
  for (const id of ["note", "wish"]) at(id).typeInto("typed", 5);
  return {
    ...s,
    at,
    typed: () => ["note", "wish"].map((id) => at(id).value),
    /** go shows the page at the link id, rendered for the visitor to, and returns which of the body and the kept element stayed. */
    go: async (id, to) => {
      const [body, cart] = [s.doc.body, at("cart")];
      layout.visitor = to;
      s.click(id);
      await settle();
      return [s.doc.body === body, at("cart") === cart];
    },
  };
};

for (const [what, link] of [["the same layouts", "to/b"], ["other layouts", "to/c"]]) {
  test(`a page of no one that became ann's, then a page of no one with ${what}: nothing of hers stays, nor goes into bob's`, async (t) => {
    const s = await page(t, null, ann);
    assert.deepEqual(await s.go(link, null), [false, false]);
    assert.deepEqual([s.typed(), visitorSent(s.window)], [["", ""], ""]);
    layout.visitor = bob;
    $.refreshPage();
    await settle();
    assert.deepEqual([s.typed(), visitorSent(s.window)], [["", ""], bob]);
  });
}

test("after a renewal the next page keeps the layouts, and the kept elements where it has others", async (t) => {
  const s = await page(t, ann, ann2);
  assert.deepEqual(await s.go("to/b", ann2), [true, true]);
  assert.deepEqual([s.typed(), visitorSent(s.window)], [["typed", "typed"], ann2]);
  assert.deepEqual(await s.go("to/c", ann2), [false, true]);
  assert.deepEqual([s.typed(), visitorSent(s.window)], [["", "typed"], ann2]);
  assert.deepEqual(await s.go("to/a", bob), [false, false]);
  assert.deepEqual(s.typed(), ["", ""]);
});

test("a page on its way when the session was renewed is the same person's: the layouts stay, and the page sends the new tag", async (t) => {
  const s = await page(t, ann, ann2);
  for (const [link, body] of [["to/b", true], ["to/c", false]]) {
    assert.deepEqual(await s.go(link, ann), [body, true]);
    assert.equal(visitorSent(s.window), ann2);
  }
});

for (const [what, from, tags] of [["", ann, [ann2]], [" of no one that became hers", null, [ann, ann2]]]) {
  test(`such a page that replaces the whole body of a page${what}, and carries nothing, sends the new tag too`, async (t) => {
    const s = await setup(t, { visitor: from });
    for (const tag of tags) visitorAnswered(s.window, visitorSent(s.window), new Response(null, { headers: { "X-Templstack-Visitor": tag } }), { content: false, moved: true });
    const go = async (link, to) => {
      const { body } = s.doc;
      layout.visitor = to;
      s.click(link);
      await settle();
      return [s.doc.body === body, visitorSent(s.window)];
    };
    assert.deepEqual(await go("to/c", ann), [false, ann2]);
    assert.deepEqual(await go("to/a", ann2), [false, ann2], "other layouts");
    assert.deepEqual(await go("to/b", ann2), [true, ann2], "the same ones");
    assert.deepEqual(await go("to/c", bob), [false, bob]);
  });
}

test("a page that takes no tag any more keeps its layouts for the tag it sends alone", async (t) => {
  for (const [to, want] of [[ann, true], [ann2, false]]) {
    const s = await page(t, ann, ann2);
    visitorAnswered(s.window, ann, new Response(null), { content: false, moved: true }); // an older request's act started a session
    assert.equal(visitorSent(s.window), ann);
    assert.deepEqual([await s.go("to/b", to), visitorSent(s.window)], [[want, want], to]);
  }
});

// The frame digest counts a deferred shard's placeholder alone, so the one of
// a page of no one and ann's are equal; what the shard loaded is no one's.
test("a page of no one that became ann's: her next page brings its own layouts", async (t) => {
  const s = await page(t, null, ann, { deferMenu: true, menu: "out" });
  assert.equal(text(s.doc, "menu"), "signed out");
  layout.menu = "in";
  assert.deepEqual(await s.go("to/b", ann), [false, false]);
  assert.equal(text(s.doc, "menu"), "signed in");
  assert.deepEqual(await s.go("to/a", ann), [true, true], "from then on the layouts are hers");
});
