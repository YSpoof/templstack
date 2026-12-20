// A page region the runtime skips (its comments in a table, whose content
// the parser moved) still binds the render keys of its scope that only the
// signal table carries (rx/ref RenderKey), with the page's context: a link
// holding a key's default is marked, and a navigation away, a body swap
// (the page has no region), releases them with the page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { stateSignals } from "../urlState.js";
import { comment, h } from "./fakeDom.mjs";
import { settle, setup } from "./navigateRegionFake.mjs";

const entry = ["0:1", "i", "1", ["q", "page", "1", "render"]];

const arrange = (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  t.after(() => (console.error = original));
  return setup(t, {
    tableRegion: true,
    extra: () => ({ layout: [comment(`ts= ${JSON.stringify({ s: [entry] })}`), h("a", { href: "/a?page=1", id: "head" })] }),
  }).then((s) => ({ ...s, errors }));
};

test("a skipped region's render key is bound with the page, and the link holding its default is marked", async (t) => {
  const s = await arrange(t);
  assert.ok(s.errors.some((e) => e.includes("the page region skipped")));
  assert.equal(stateSignals(s.doc, "q").get("page")?.signal.value(), 1n);
  assert.equal(s.doc.getElementById("head").getAttribute("aria-current"), "page");
});

test("a navigation from a page whose region was skipped swaps the body and binds the key anew", async (t) => {
  const s = await arrange(t);
  const old = stateSignals(s.doc, "q").get("page")?.signal;
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "body"]);
  const now = stateSignals(s.doc, "q").get("page")?.signal;
  assert.ok(now !== undefined && now !== old, "the new page's key is bound");
  assert.deepEqual(s.errors.filter((e) => e.includes("bound to another signal")), []);
});
