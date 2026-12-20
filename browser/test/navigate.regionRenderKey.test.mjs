// A render key of the page region that only the signal table carries in
// full (rx/ref RenderKey) is bound with the region's context, so a region
// swap releases it with the region: the new region's key binds, and a write
// of another key afterwards keeps the new value in the address. The same
// after a body swap and after a refresh in place.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { queryWriteDelay, stateSignals } from "../urlState.js";
import { comment, h } from "./fakeDom.mjs";
import { reactive } from "./testStart.mjs";
import { settle, setup, text } from "./navigateRegionFake.mjs";

// page is the region's URL state page, a render key that a marker reads too.
const entry = (path) => ["0:1", "i", new URL(path, "https://site.test").searchParams.get("page") ?? "1", ["q", "page", "1", "render"]];

const arrange = async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args.map(String).join(" "));
  t.after(() => (console.error = original));
  const s = await setup(t, {
    answer: (path, r) => [200, "text/html", path + new URL(r.url).search],
    extra: (path) => ({
      region: [h("p", { id: "page" }, ...reactive("e2.0", [[entry(path)[0]]], entry(path)[2])), h("a", { href: "/a?page=2", id: "p2" }), h("a", { href: "/c?page=2", id: "c2" })],
      layout: [comment(`ts= ${JSON.stringify({ s: [entry(path)] })}`)],
    }),
  });
  const page = () => stateSignals(s.doc, "q").get("page")?.signal;
  // The layout's key tab written by its button, then the address.
  const writeTab = async () => {
    s.doc.getElementById("setTab").dispatch("click");
    await settle();
    t.mock.timers.tick(queryWriteDelay + 1000);
    await settle();
    return new URL(s.window.location.href);
  };
  return { ...s, errors, page, writeTab };
};

for (const [how, go] of [
  ["a region swap", (s) => s.click("p2")],
  ["a body swap", (s) => s.click("c2")],
]) {
  test(`after ${how} to page 2 the new region's key is bound and another key's write keeps page=2`, async (t) => {
    const s = await arrange(t);
    const old = s.page();
    go(s);
    await settle();
    assert.equal(text(s.doc, "page"), "2");
    assert.notEqual(s.page(), old, "the new region's signal is bound");
    assert.equal(s.page()?.value(), 2n);
    const address = await s.writeTab();
    assert.deepEqual([address.searchParams.get("page"), address.searchParams.get("tab")], ["2", "y"]);
    old.set(9n); // the old region's signal writes nothing any more
    t.mock.timers.tick(2000);
    assert.equal(new URL(s.window.location.href).searchParams.get("page"), "2");
    assert.deepEqual(s.errors.filter((e) => e.includes("bound to another signal")), []);
  });
}

test("after a refresh in place the region's key is the new region's", async (t) => {
  const s = await arrange(t);
  s.click("p2");
  await settle();
  const before = s.page();
  $.refreshPage();
  await settle();
  assert.notEqual(s.page(), before);
  assert.equal(s.page()?.value(), 2n);
  const address = await s.writeTab();
  assert.equal(address.searchParams.get("page"), "2");
  assert.deepEqual(s.errors.filter((e) => e.includes("bound to another signal")), []);
});
