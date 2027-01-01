// What a swap of the body carries over from the page it replaces (a kept
// element, what was entered as a refresh shows the page again) may be another
// visitor's: the page shown with it takes a tag and sends an act only where the
// page before did (visitor.js visitorShown).
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { visitorRenewed } from "../visitor.js";
import { releaseEach } from "./testStart.mjs";
import { optIn, withTransitions } from "./transitionFake.mjs";
import { ann, booted, changed, gives, reconnect, renewed, renews, sent } from "./visitorFake.mjs";

releaseEach();

const mark = (s) => s.doc.documentElement.getAttribute("data-templstack-session");
const cart = (s) => s.doc.getElementById("cart");

/** renew is the answer to a page's fetch that was under way, whose request renewed ann's session. */
const renew = (s) => visitorRenewed(s.window, new Response(null, { headers: renews(ann, renewed) }));

/** acts returns the tag an act of the page sends, null for none sent. */
const acts = async (s) => {
  const request = await s.click();
  return request === null ? null : sent(request);
};

/** held is a page whose navigation to /b waits in a view transition, for the capture of the page before, with another request of that page under way. */
const held = async (t, options) => {
  const s = await booted(t, options);
  optIn(s);
  const transitions = withTransitions(s.doc, { hold: true });
  const other = await s.click();
  const old = s.doc.body;
  await s.show("/b", () => $.go("/b"));
  assert.deepEqual([transitions.length, s.doc.body === old], [1, true], "the swap waits");
  return Object.assign(s, {
    other,
    swap: async () => {
      transitions.at(-1).release();
      transitions.at(-1).finish();
      await s.settle();
    },
  });
};

test("another visitor's content that comes while a transition holds the swap, which carries a kept element: the page shown stays locked", async (t) => {
  const s = await held(t, { keep: true });
  const kept = cart(s);
  await s.answer(s.other, changed);
  await s.swap();
  assert.equal(cart(s), kept, "carried");
  assert.deepEqual([await acts(s), mark(s)], [null, "changed"]);
  renew(s);
  assert.deepEqual([await acts(s), mark(s)], [null, "changed"]);
  await s.show("/c", () => $.go("/c"));
  await s.swap();
  assert.notEqual(cart(s), kept, "the next page is shown whole");
  assert.deepEqual([await acts(s), mark(s)], [ann, null]);
});

test("another visitor's content that comes while a transition holds the swap, which carries nothing: the page shown acts", async (t) => {
  const s = await held(t);
  await s.answer(s.other, changed);
  assert.equal(await acts(s), null, "locked until then");
  await s.swap();
  assert.deepEqual([await acts(s), mark(s)], [ann, null]);
});

for (const [what, tag, now] of [["a renewal", ann, renewed], ["a sign-in on a page of no one", "", ann]]) {
  test(`${what} that comes while a transition holds the swap, which carries a kept element: the page shown stays that visitor's`, async (t) => {
    const s = await held(t, { keep: true, tag });
    const kept = cart(s);
    await s.answer(s.other, gives(now));
    await s.swap();
    assert.equal(cart(s), kept, "carried");
    assert.equal(await acts(s), now);
  });
}

// The session another person's act started in place, and a page of the visitor
// before that was under way.
for (const [what, options, show] of [
  ["a kept element", { keep: true }, (s) => s.show("/b", () => $.go("/b"))],
  ["what was entered, a refresh,", {}, (s) => s.show("/a", () => $.refreshPage())],
]) {
  test(`a page shown with ${what} takes a renewal only where the page before did`, async (t) => {
    for (const [headers, want] of [[reconnect, ann], [{}, renewed]]) {
      const s = await booted(t, options);
      await s.answer(await s.click(), headers);
      const [old, kept] = [s.doc.body, cart(s)];
      await show(s);
      assert.deepEqual([s.doc.body === old, cart(s) === kept], [false, true]);
      renew(s);
      assert.equal(await acts(s), want);
    }
  });
}

test("a locked page carries no kept element into the next, which acts again", async (t) => {
  const s = await booted(t, { keep: true });
  await s.answer(await s.click(), changed);
  const kept = cart(s);
  await s.show("/b", () => $.go("/b"));
  assert.deepEqual([cart(s) === kept, cart(s).textContent], [false, "/b"]);
  assert.deepEqual([await acts(s), mark(s)], [ann, null]);
});

test("a page shown with a kept attribute takes a renewal only where the page before did", async (t) => {
  for (const [headers, want] of [[reconnect, ann], [{}, renewed]]) {
    const s = await booted(t, { keep: "data-room" });
    await s.answer(await s.click(), headers);
    const old = cart(s);
    old.setAttribute("data-room", "theirs");
    await s.show("/b", () => $.go("/b"));
    assert.deepEqual([cart(s) === old, cart(s).getAttribute("data-room")], [false, "theirs"]);
    renew(s);
    assert.equal(await acts(s), want);
  }
});
