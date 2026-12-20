// A value is kept only on the State a visitor would call the same one:
// declared at the same place, reached by the same unconditional path,
// once. Under both drivers on a page the server rendered, and on one its
// view rendered: a note typed under if mode == "notes" does not land in the
// search State the other branch declares at the same place; a row's open
// State, declared through a component in a for, starts again on another
// page of rows; the counter at the top level is kept.
import { test } from "node:test";
import assert from "node:assert/strict";
import { settle } from "./navigateRegionFake.mjs";
import { setup as setupView } from "./navigateViewFake.mjs";
import { api, history } from "./keepStatePages.mjs";
import { chosenRegion, chosenView, placesView, region, shown } from "./keepStatePlaces.mjs";
import { follow } from "../expr.js";

/** view shows a page module rendered, of /a. */
const view = async (t, module = placesView) => {
  const s = await setupView(t, { module, dev: true, keepState: true });
  await follow("/a?mode=notes");
  await settle();
  return { doc: s.doc, go: (id) => s.click(id), renders: s.renders };
};

for (const [name, open] of [
  ["History", (t) => history(t, region)],
  ["Navigation API", (t) => api(t, region)],
  ["a view", view],
]) {
  test(`${name}: nothing lands on another State: a branch's or a row's starts again, the top level's is kept`, async (t) => {
    const s = await open(t);
    const step = async (act) => {
      await act();
      await settle();
      return shown(s.doc);
    };
    const click = (id) => step(() => s.doc.getElementById(id).dispatch("click"));
    assert.equal(shown(s.doc), "0  false false");
    await click("stInc");
    await click("setText");
    assert.equal(await click("toggle1"), "1 y true false");
    assert.equal(await step(() => s.go("tabSearch")), "1  false false", "the search field shows nothing typed in the note");
    await click("toggle2");
    assert.equal(await step(() => s.go("p2")), "1  false false", "another page of rows: no row open");
    if (s.renders !== undefined) assert.ok(s.renders.every((r) => r === "browser"), String(s.renders));
  });
}

for (const [name, open] of [
  ["History", (t) => history(t, chosenRegion)],
  ["Navigation API", (t) => api(t, chosenRegion)],
  ["a view", (t) => view(t, chosenView)],
]) {
  test(`${name}: a component value chosen by code declares its State at another site: that State starts again, the counter is kept, said once in development`, async (t) => {
    const errors = [];
    const original = console.error;
    console.error = (...args) => errors.push(args.map(String).join(" "));
    t.after(() => (console.error = original));
    const s = await open(t);
    const click = async (id) => {
      s.doc.getElementById(id).dispatch("click");
      await settle();
    };
    await click("stInc");
    await click("setText");
    assert.equal(shown(s.doc).split(" ").slice(0, 2).join(" "), "1 y");
    s.go("tabSearch");
    await settle();
    assert.equal(shown(s.doc).split(" ").slice(0, 2).join(" "), "1 ", "the counter kept, not the text in the other component");
    assert.equal(errors.filter((e) => e.includes("the State 0:3 of the page /a is the first that differs")).length, 1, errors.join("\n"));
  });
}
