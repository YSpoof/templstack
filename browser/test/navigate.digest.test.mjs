// The History driver against a fake window (navigateHistoryFake.mjs): a
// destination is shown in place only when its head digest equals the one
// of the page on screen.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { h } from "./fakeDom.mjs";
import { origin, setup } from "./navigateHistoryFake.mjs";

test("a destination with another or no head digest loads as a document; an equal one navigates in place", async (t) => {
  const warnings = [];
  const original = console.warn;
  console.warn = (...args) => warnings.push(args);
  t.after(() => (console.warn = original));
  const plain = await setup(t, "/a");
  plain.doc.body.appendChild(h("a", { href: "/bare/x", id: "bare" }));
  plain.click("bare");
  await settle();
  assert.deepEqual(plain.window.loads, [["assign", `${origin}/bare/x`]], "another digest");
  assert.match(String(warnings[0][1]), /needs another head/);
  const bare = await setup(t, "/bare/a");
  bare.doc.body.appendChild(h("a", { href: "/bare/x", id: "bare" }));
  bare.click("bare");
  await settle();
  assert.deepEqual(bare.navigated, ["/bare/x"], "the same digest: in place");
  const none = await setup(t, "/a", { head: null });
  none.click("to/b");
  await settle();
  assert.deepEqual(none.window.loads, [["assign", `${origin}/b`]], "no digest of its own");
});


test("what scripts add to the head before and after the start does not count: equal digests navigate in place", async (t) => {
  const { doc, click, navigated, window } = await setup(t, "/a");
  // A tag manager's script and an extension's style (before the runtime ran
  // or after: the runtime does not look at the head), and a component
  // library's style.
  doc.head.appendChild(h("script", { src: "/gtm.js" }));
  doc.head.appendChild(h("style", {}, ".extension{}"));
  doc.head.appendChild(h("style", {}, ".injected{}"));
  doc.head.appendChild(h("script", { src: "/analytics.js" }));
  click("to/b");
  await settle();
  assert.deepEqual(navigated, ["/b"], "in place");
  click("to/c");
  await settle();
  assert.deepEqual(navigated, ["/b", "/c"], "compared with /b's digest now");
  assert.deepEqual(window.loads, []);
});

// digestCase clicks a link to path from /a and returns what happened.
const digestCase = async (t, path, options = {}) => {
  const original = console.warn;
  console.warn = () => {};
  t.after(() => (console.warn = original));
  const s = await setup(t, "/a", options);
  s.doc.body.appendChild(h("a", { href: path, id: "target" }));
  s.click("target");
  await settle();
  return s;
};

test("head digests: missing on the destination, two candidates there, or two own scripts: a document load", async (t) => {
  for (const path of ["/noHead/x", "/twoHeads/x", "/bodyScript/x"]) {
    const { window, navigated } = await digestCase(t, path);
    assert.deepEqual(window.loads, [["assign", `${origin}${path}`]], path);
    assert.deepEqual(navigated, [], path);
  }
});

test("head digests: missing on the current page: a document load", async (t) => {
  const { window } = await digestCase(t, "/b", { head: null });
  assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
});

test("equal head digests with different titles show the destination in place, with its title", async (t) => {
  const { doc, navigated, window } = await digestCase(t, "/b");
  assert.deepEqual(navigated, ["/b"]);
  assert.deepEqual(window.loads, []);
  assert.equal(doc.title, "Title /b");
});
