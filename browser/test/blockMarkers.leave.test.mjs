// The leave guard and the triggers on.Leave, on.Flash and on.Failure in
// markup the browser renders (browser/blockMarkers.js, b.on): the Block case
// of browser/testdata/markertwins.json, bound as the server wrote it, then
// rendered again by its block in the browser. Each works as on the server's
// markup, and no longer once the block removed its element.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate } from "node:timers/promises";
import { announceFailure, announceFlash } from "../appEvents.js";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { parseFake, parsing } from "./blockFake.mjs";
import { setup } from "./navigateHistoryFake.mjs";
import { awkward, server, table } from "./blockMarkersFake.mjs";

// The pages of the fakes announce no token of their own: the runtime says so.
const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

const settle = async () => {
  for (let i = 0; i < 8; i++) await setImmediate();
};

/**
 * block binds the Block case into body as the server wrote it; with
 * rendered, its block then renders it again in the browser (show off, then
 * on). It returns the signals: show, dirty, last.
 */
const block = async (doc, body, rendered) => {
  parsing(doc);
  body.appendChild(parseFake(server("Block"))[0]);
  const owner = start(body, table, { token: "T" });
  const signal = (id) => owner.signals.get(JSON.stringify(id));
  const [show, dirty, last] = [signal("0:0"), signal("0:1"), signal("0:3")];
  if (rendered) {
    show.set(false);
    await settle();
    show.set(true);
    await settle();
    assert.match(doc.querySelector("form").getAttribute("data-ts-c.0"), /^T g leave @\d+$/, "the browser's render");
  }
  return { show, dirty, last };
};

for (const rendered of [false, true]) {
  const side = rendered ? "the browser's render" : "the server's markup";

  test(`${side}: the guard asks before a navigation with its message; refused, the page stays; false, it asks nothing`, async (t) => {
    const s = await setup(t);
    const p = await block(s.doc, s.doc.body, rendered);
    const asked = [];
    s.window.confirm = (message) => (asked.push(message), false);
    p.dirty.set(true);
    await settle();
    s.click("to/b");
    await settle();
    assert.deepEqual([asked, s.path(), s.navigated], [[`Block ${awkward}`], "/a", []]);
    p.dirty.set(false);
    await settle();
    s.click("to/b");
    await settle();
    assert.deepEqual([asked.length, s.navigated], [1, ["/b"]]);
  });

  test(`${side}: the guard asks no longer once the block removed it`, async (t) => {
    const s = await setup(t);
    const p = await block(s.doc, s.doc.body, rendered);
    const asked = [];
    s.window.confirm = (message) => (asked.push(message), false);
    p.dirty.set(true);
    p.show.set(false);
    await settle();
    s.click("to/b");
    await settle();
    assert.deepEqual([asked, s.navigated], [[], ["/b"]]);
  });

  test(`${side}: on.Leave runs when the page is left in place, not once the block removed it`, async (t) => {
    const s = await setup(t);
    const p = await block(s.doc, s.doc.body, rendered);
    s.click("to/b");
    await settle();
    assert.deepEqual([p.last.get(), s.navigated], ["left", ["/b"]]);
    const gone = await setup(t);
    const q = await block(gone.doc, gone.doc.body, rendered);
    q.show.set(false);
    await settle();
    gone.click("to/b");
    await settle();
    assert.deepEqual([q.last.get(), gone.navigated], ["", ["/b"]]);
  });

  test(`${side}: on.Flash and on.Failure run for what the runtime announces, not once the block removed them`, async (t) => {
    const errors = captureErrors(t);
    const doc = makeDocument(h("html", {}, h("body", {})));
    withWindow(doc);
    const p = await block(doc, doc.body, rendered);
    announceFlash(doc, { kind: "ok", text: awkward });
    await settle();
    assert.equal(p.last.get(), `ok:${awkward}`);
    announceFailure(doc, "procedure", "save", 500, "broken");
    await settle();
    assert.equal(p.last.get(), "procedure:save");
    p.show.set(false);
    await settle();
    announceFlash(doc, { kind: "late", text: "x" });
    announceFailure(doc, "form", "late", 500, "broken");
    await settle();
    assert.equal(p.last.get(), "procedure:save");
    assert.deepEqual(errors, []);
  });
}
