// A handler's run inside a block belongs to the page (handler-runs-to-its-end
// with add-reactive-structure): the block renders again while the handler
// awaits a call, its row is gone, and the statements after the call still
// run; leaving the page stops a run at its await, and disposes the block.
import { test } from "node:test";
import assert from "node:assert/strict";
import { captureErrors, start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { flush } from "./frameworkEventsFake.mjs";
import { liveEffects } from "../reactive.js";
import * as $ from "../expr.js";

const seen = [];
const table = {
  c8: [
    // c8.0: for _, r := range rows.Get() { <li data-templstack-key={ r }>{ r }<button { on.Click(save r) }>save</button></li> }
    [
      (rows, n, save) => (b) => {
        let o = "";
        for (const r of rows.get()) o += `<li data-templstack-key="${b.esc(r)}">${b.esc(r)}<button${b.on("e", "click", "c8.1", [r, n, save])}>save</button></li>`;
        return o;
      },
      ["s[t]", "st", "p"],
    ],
    // c8.1: n.Set(save.Call(r)), then a statement after the call
    [(r, n, p) => async () => { n.set((await p.call(r))); seen.push(`after ${r}`); }, ["t", "st", "p"]],
    // c8.2: if open { <button { on.Click(ui.After(1s, saved.Set(1))) }> @Effect(notes.Get(), ui.After(1s, noted.Set(v))) }
    [(open, saved, notes, noted) => (b) => (open.get() ? `<button${b.on("e", "click", "c8.3", [saved])}>save</button>${b.effect("c8.4", "c8.5", [notes], [noted])}` : ""), ["sb", "si", "si", "si"]],
    [(saved) => (e$, run$) => { $.after(run$, 1, 1000, () => { saved.set(1n); }); }, ["si"]],
    [(notes) => notes.get(), ["si"]],
    [(noted) => (v, run$) => { $.after(run$, 1, 1000, () => { noted.set(v); }); }, ["si"]],
  ],
};

const json = (type, value) => JSON.stringify([type, value]);

// page binds rows a and b of a block, as the server rendered them.
const page = (t) => {
  seen.length = 0;
  const errors = captureErrors(t);
  const { fetch, requests } = fakeFetch(null, { ignoreAbort: true });
  const row = (r) => h("li", { "data-templstack-key": r }, r, h("button", { "data-ts-c8.1": `e click ["${r}",[1,"t",""],"app.save"]` }, "save"));
  const ul = h("ul", {}, comment('ts% c8.0 [[0,"[t]",["a","b"]],[1,"t",""],"app.save"]'), row("a"), row("b"), comment("/ts%"));
  const doc = makeDocument(h("body", {}, ul));
  const parses = parsing(doc);
  const before = liveEffects();
  const owner = start(doc, table, { fetch });
  const calls = () => requests.filter((r) => String(r.url).includes("/_templstack/call/"));
  const button = (r) => ul.childNodes.find((n) => n.nodeType === 1 && n.getAttribute("data-templstack-key") === r)?.childNodes[1];
  return { errors, owner, calls, button, parses, before, ul };
};

test("a handler in a block runs to its end across the block's render again that removed its row", async (t) => {
  const p = page(t);
  const a = p.button("a");
  a.dispatch("click");
  await flush();
  assert.equal(p.calls().length, 1);
  p.owner.signals.get("0").set(["b"]);
  await flush();
  assert.equal(p.parses(), 1, "the block rendered again");
  assert.equal(p.button("a"), undefined, "the row of the running handler is gone");
  assert.equal(a.listenerCount("click"), 0);
  p.calls()[0].respond(200, "application/json", json("t", "saved a"));
  await flush();
  assert.deepEqual([p.owner.signals.get("1").get(), seen], ["saved a", ["after a"]]);
  assert.deepEqual(p.errors, []);
});

test("a handler of a row the block made in the browser runs to its end across the next render again", async (t) => {
  const p = page(t);
  p.owner.signals.get("0").set(["a", "b", "c"]);
  await flush();
  const c = p.button("c");
  c.dispatch("click");
  await flush();
  p.owner.signals.get("0").set(["a"]);
  await flush();
  assert.equal(p.parses(), 2);
  assert.equal(p.button("c"), undefined);
  p.calls()[0].respond(200, "application/json", json("t", "saved c"));
  await flush();
  assert.deepEqual([p.owner.signals.get("1").get(), seen], ["saved c", ["after c"]]);
  assert.deepEqual(p.errors, []);
});

test("leaving the page stops a block's handler at its await and disposes the block", async (t) => {
  const p = page(t);
  p.owner.signals.get("0").set(["b", "c"]);
  await flush();
  p.button("c").dispatch("click");
  await flush();
  p.owner.dispose();
  assert.equal(liveEffects(), p.before, "no binding of the block is left");
  p.calls()[0].respond(200, "application/json", json("t", "saved c"));
  await flush();
  assert.deepEqual([p.owner.signals.get("1").get(), seen], ["", []]);
  p.owner.signals.get("0").set(["a"]);
  await flush();
  assert.equal(p.parses(), 1, "a released block renders no more");
  assert.deepEqual(p.errors, []);
});

// Requirement "Disposal of a body" (block-handler-timers): a handler's
// ui.After timer belongs to the page and fires after the block closed; an
// Effect's timer ends with the body.
test("a closed block's handler timer fires, and its Effect's timer does not", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const errors = captureErrors(t);
  const main = h("main", {}, comment('ts% c8.2 [[0,"b",false],[1,"i","0"],[2,"i","0"],[3,"i","0"]]'), comment("/ts%"));
  const doc = makeDocument(main);
  parsing(doc);
  const owner = start(doc, table);
  const signal = (id) => owner.signals.get(String(id));
  signal(0).set(true);
  await flush();
  main.childNodes[1].dispatch("click");
  signal(2).set(5n);
  await flush();
  signal(0).set(false);
  await flush();
  assert.equal(main.childNodes.length, 2, "the block closed");
  t.mock.timers.tick(1000);
  assert.deepEqual([signal(1).get(), signal(3).get()], [1n, 0n]);
  assert.deepEqual(errors, []);
});
