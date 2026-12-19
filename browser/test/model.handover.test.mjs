// A write a debounced or lazy field holds back survives an update of its
// content: a shard or block rendered again, whose morph keeps the field,
// hands the write to the field's new binding with the rest of its wait, so
// the new content's effects see it as a change. A field no binding takes
// over writes once the update is bound.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs"; // isConnected

const effectComment = (compute, apply, computeCaptures, applyCaptures) =>
  comment(`ts! ${compute} ${apply} ${JSON.stringify([computeCaptures, applyCaptures])}`);

// e.0 reads a string signal; e.1 records each value the effect is called
// with (the procedure call that saves what was typed).
const saved = [];
const table = {
  e: [
    [(s) => s.get(), "s"], // e.0
    [() => (v) => saved.push(v), ""], // e.1
  ],
};

const name = (value) => ["1:0", "t", value];
const field = (entry = name("old"), options = "debounce:400") =>
  h("input", { id: "settings-name", "data-ts-model": `${JSON.stringify([entry])} ${options}` });

// content is what the server renders for the shard: the field and the
// effect that saves the name, both over the shard's signal 1:0, rendered
// from the value the request carried.
const content = (value = "old", entry = name(value)) => () => [field(entry), effectComment("e.0", "e.1", [entry], [])];

// shardPage is a page with the shard "part" (instance 1, argument signal 5)
// around nodes.
const shardPage = (nodes, outside = []) => {
  saved.length = 0;
  const { fetch, requests } = fakeFetch();
  const doc = makeDocument(comment('ts# part 1 [[5,"t","a"]]'), ...nodes, comment("/ts#"), ...outside);
  const owner = start(doc, table, { fetch });
  return { doc, requests, signals: owner.signals, owner };
};

// update renders the shard again with nodes: its argument changes, and the
// answer arrives.
const update = async ({ doc, requests, signals }, nodes) => {
  signals.get("5").set(`v${requests.length}`);
  await settle();
  const request = requests.at(-1);
  doc.fragments.set("again", nodes);
  request.respond(200, "text/html", "again");
  await settle();
  await settle();
};

const typeInto = (doc, text) => {
  const el = doc.querySelector("input");
  doc.activeElement = el;
  el.typeInto(text, text.length);
  return el;
};

test("an update inside the debounce: the effect is called once, with the typed text, when the wait ends", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const page = shardPage(content()());
  const el = typeInto(page.doc, "new");
  t.mock.timers.tick(100);
  await update(page, content());
  assert.equal(page.doc.querySelector("input"), el, "the morph keeps the field");
  assert.equal(el.value, "new");
  assert.deepEqual(saved, [], "the wait goes on");
  t.mock.timers.tick(299);
  await settle();
  assert.deepEqual(saved, []);
  t.mock.timers.tick(1);
  await settle();
  assert.deepEqual(saved, ["new"]);
  t.mock.timers.tick(5000);
  await settle();
  assert.deepEqual(saved, ["new"], "exactly once");
  assert.equal(page.signals.get('"1:0"').get(), "new");
});

test("controls: without an update, and with an update between two keys, one call with the final text", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const quiet = shardPage(content()());
  typeInto(quiet.doc, "new");
  t.mock.timers.tick(400);
  await settle();
  assert.deepEqual(saved, ["new"], "no update");

  const page = shardPage(content()());
  typeInto(page.doc, "ne");
  t.mock.timers.tick(100);
  await update(page, content());
  t.mock.timers.tick(100);
  typeInto(page.doc, "new");
  t.mock.timers.tick(399);
  await settle();
  assert.deepEqual(saved, [], "the next key starts the wait again");
  t.mock.timers.tick(1);
  await settle();
  assert.deepEqual(saved, ["new"], "an update between two keys");
});

test("two updates inside one debounce: one call", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const page = shardPage(content()());
  typeInto(page.doc, "new");
  t.mock.timers.tick(100);
  await update(page, content());
  t.mock.timers.tick(100);
  await update(page, content());
  t.mock.timers.tick(199);
  await settle();
  assert.deepEqual(saved, []);
  t.mock.timers.tick(1);
  await settle();
  assert.deepEqual(saved, ["new"]);
  t.mock.timers.tick(5000);
  await settle();
  assert.deepEqual(saved, ["new"]);
});

test("an update that removes the field writes what was typed at once: the new content's effect is called", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const page = shardPage(content()());
  typeInto(page.doc, "new");
  t.mock.timers.tick(100);
  await update(page, () => [effectComment("e.0", "e.1", [name("old")], [])]);
  assert.equal(page.doc.querySelector("input"), null);
  assert.deepEqual(saved, ["new"]);
  t.mock.timers.tick(5000);
  await settle();
  assert.deepEqual(saved, ["new"]);

  // Nothing of the new content reads the signal: it holds what was typed.
  const bare = shardPage(content()());
  typeInto(bare.doc, "new");
  await update(bare, () => [h("p", {}, "gone")]);
  assert.equal(bare.signals.get('"1:0"').get(), "new");
  assert.deepEqual(saved, []);
});

test("a page's signal bound in the shard: its effects are called once, inside the shard and outside", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const page = [7, "t", "old"];
  for (const [where, outside] of [["inside", []], ["outside", [effectComment("e.0", "e.1", [page], [])]]]) {
    const nodes = () => (outside.length > 0 ? [field(page)] : content("old", page)());
    const p = shardPage(nodes(), outside);
    typeInto(p.doc, "new");
    t.mock.timers.tick(100);
    await update(p, nodes);
    t.mock.timers.tick(300);
    await settle();
    assert.deepEqual(saved, ["new"], where);
    assert.equal(p.signals.get("7").get(), "new", where);
  }
});

test("the field keeps its focus, caret and typed text across the update", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const page = shardPage(content()());
  const el = page.doc.querySelector("input");
  page.doc.activeElement = el;
  el.typeInto("new", 2);
  await update(page, content());
  assert.equal(page.doc.querySelector("input"), el);
  assert.equal(page.doc.activeElement, el);
  assert.equal(el.value, "new");
  assert.equal(el.selectionStart, 2);
  t.mock.timers.tick(400);
  await settle();
  assert.equal(el.value, "new");
  assert.deepEqual(saved, ["new"]);
});

// d.0 saves the value of the field's input event: on.Input(func(e
// ui.Event) { save(e.Value()) }, on.Debounce(400*time.Millisecond)).
table.d = [[() => (e) => saved.push(e.value()), ""]];
const handled = () => [h("input", { "data-ts-d.0": "e input/debounce:400 []" })];

// Unlike a waiting write, a debounced handler's pending run is dropped when
// its content is updated, whether the update keeps the field or not; the
// field's new handler runs for the next event.
test("a debounced handler waiting at an update: the run is dropped; the next event runs the new handler", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout"] });
  const page = shardPage(handled());
  typeInto(page.doc, "new");
  t.mock.timers.tick(100);
  await update(page, handled);
  t.mock.timers.tick(5000);
  await settle();
  assert.deepEqual(saved, []);
  typeInto(page.doc, "newer");
  t.mock.timers.tick(400);
  await settle();
  assert.deepEqual(saved, ["newer"]);

  // The update removes the field: dropped too.
  const gone = shardPage(handled());
  typeInto(gone.doc, "new");
  await update(gone, () => [h("p", {}, "gone")]);
  t.mock.timers.tick(5000);
  await settle();
  assert.deepEqual(saved, []);
});
