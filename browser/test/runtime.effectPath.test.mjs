// The live entry of an Effect that a block's render in the browser writes
// holds the path of its call: the names of the scopes around it, as a
// State's slot has them (blockRender.js blockState), so that two call sites
// of one component, whose references are equal, differ. The render functions
// are written as the generator writes them (internal/templgen/blockjs.go
// scope).
import { test } from "node:test";
import assert from "node:assert/strict";
import { renderContext } from "../blockRender.js";
import { blockState, pageSlots } from "../blockSlots.js";

const table = { a: [[() => 0, []], [() => () => {}, []]] };

/** note is a component with an Effect. */
const note = (b) => b.effect("a.0", "a.1", [], [], true);

/** scoped is what write writes inside the scopes names. */
const scoped = (b, names, write) => {
  for (const name of names) b.enter(name);
  const o = write(b);
  for (const _ of names) b.leave();
  return o;
};

/**
 * renders returns a function that runs the block fn as block.js does, with
 * the slots kept between runs, and gives its Effects' paths: outside those
 * outside rows, rows those of each row of its lists; and its markup.
 */
const renders = (fn, flat = false) => {
  const ctx = { table, token: "T", signals: new Map() };
  const slots = blockState(ctx);
  return () => {
    slots.begin(null);
    const b = renderContext(ctx, slots, flat);
    const html = fn(b);
    slots.end();
    const paths = (live) => live.map((entry) => entry.path);
    return { outside: paths(b.live), rows: b.lists.flat().map((row) => paths(row.live)), html };
  };
};

/** list writes a list of rows with keys, their indexes with index, each written by write. */
const list = (b, keys, write, index) => {
  b.enter("l0");
  let o = b.list();
  for (const key of keys) {
    b.row(o.length, key, index);
    o += write(b, key);
    b.rowEnd(o.length);
  }
  b.leave();
  return o + b.listEnd();
};

test("the same component in two branches: two paths", () => {
  let done = true;
  const render = renders((b) => (done ? scoped(b, ["i0b0", "c0"], note) : scoped(b, ["i0b1", "c1"], note)));
  const first = render();
  done = false;
  const second = render();
  assert.equal(first.html, second.html, "the marker tells the branches apart");
  assert.deepEqual([first.outside, second.outside], [['["i0b0","c0"]'], ['["i0b1","c1"]']]);
});

test("one call site: the same path in every render, whatever stands before it", () => {
  let before = true;
  const render = renders((b) => (before ? scoped(b, ["i0b0", "c0"], note) : "") + scoped(b, ["c1"], note));
  const first = render().outside;
  before = false;
  assert.deepEqual([first.length, render().outside], [2, [first[1]]]);
  assert.deepEqual(render().outside, ['["c1"]']);
});

test("in a row: the row's scope and, of two call sites, two paths", () => {
  const render = renders((b) => list(b, ["x", "y"], () => scoped(b, ["c1"], note) + scoped(b, ["c2"], note)));
  const { outside, rows } = render();
  assert.deepEqual(outside, []);
  assert.deepEqual(rows, ["x", "y"].map((key) => [`["l0","r${key}","c1"]`, `["l0","r${key}","c2"]`]));
});

test("a row named by its index is marked in the path, in a list and in another loop; a key never looks so", () => {
  const marked = (path) => /[[,]"#/.test(path);
  const loop = (b, key, index) => {
    b.enter(`r${key}`, index);
    const o = note(b);
    b.leave();
    return o;
  };
  const byIndex = renders((b) => list(b, ["0"], note, true) + loop(b, "1", true))();
  assert.deepEqual([byIndex.rows, byIndex.outside], [[['["l0","#0"]']], ['["#1"]']]);
  const keys = ["0", "#0", '"#0', '["#0', ',"#0'];
  const byKey = renders((b) => list(b, keys, note) + keys.map((key) => loop(b, key)).join(""))();
  assert.deepEqual([...byKey.rows.flat(), ...byKey.outside].filter(marked), []);
  assert.ok(marked(byIndex.rows[0][0]) && marked(byIndex.outside[0]));
});

test("a State's slot is the same whether its row is marked or not", () => {
  const slots = blockState({ signals: new Map() });
  const state = (index) => {
    slots.begin(null);
    slots.enter("r0", index);
    const s = slots.state("t", "x");
    slots.leave();
    slots.end();
    return s;
  };
  assert.equal(state(undefined), state(true));
});

test("a scope for an Effect alone is in its path, and names no slot of a State", () => {
  let branch = 0;
  const signals = [];
  const render = renders((b) => {
    b.enterCall(`i0b${branch}`);
    b.enter("c1");
    b.enterCall("r0", true);
    signals.push(b.state("i", 0n));
    const o = note(b);
    b.leaveCall();
    b.leave();
    b.leaveCall();
    return o + note(b);
  });
  const first = render();
  branch = 1;
  const second = render();
  assert.deepEqual([first.outside, second.outside], [['["i0b0","c1","#0"]', ""], ['["i0b1","c1","#0"]', ""]]);
  assert.equal(signals[0], signals[1], "the State keeps its slot in the other branch");
});

test("rows rendered flat hold their paths too", () => {
  const render = renders((b) => list(b, ["x"], note) + scoped(b, ["c1"], note), true);
  assert.deepEqual(render().outside, ['["l0","rx"]', '["c1"]']);
});

test("outside any scope the path is empty", () => {
  assert.deepEqual(renders(note)().outside, [""]);
});

test("in code of an older generator, which does not say that it names the scopes, the path is unknown", () => {
  const old = (b) => b.effect("a.0", "a.1", [], []);
  assert.deepEqual(renders((b) => old(b) + scoped(b, ["c0"], old))().outside, [undefined, undefined]);
});

test("in a page's view, which keeps no scopes, the path is unknown", () => {
  const ctx = { table, token: "T", signals: new Map() };
  const b = renderContext(ctx, pageSlots(ctx), true);
  b.enterCall("c0");
  scoped(b, ["i0b0"], note);
  b.leaveCall();
  assert.deepEqual(b.live.map((entry) => entry.path), [undefined]);
});

test("the marker's text does not tell the path", () => {
  assert.equal(renders((b) => scoped(b, ["c0"], note))().html, "<!--ts! T a.0 a.1 @0-->");
});
