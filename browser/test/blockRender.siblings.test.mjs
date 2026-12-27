// Sibling scopes keep their own state (audit aud6): the State of a branch, a
// row or a component never takes the signal of a sibling's when the sibling
// leaves the render. The emitter names each statement and call site that
// opens a scope uniquely in its function (internal/templgen/blockjs.go
// scope): "i1b0" for branch 0 of an if, "s2b1" of a switch, "l3" around a
// loop, its rows "r" + key inside, "c5" around a component's call; the
// browser keeps a signal by the path of those names (blockRender.js
// blockState). The functions are the generator's own, read from the golden
// file of siblings.templ (internal/templgen/testdata/golden/slotnames).
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { renderContext } from "../blockRender.js";
import { blockState } from "../blockSlots.js";
import { createOwner, signal } from "../reactive.js";
import * as $ from "../expr.js";

/**
 * goldenTable returns the key and the table source the golden file name of
 * slotnames registers (RegisterScript), its Go string decoded.
 */
const goldenTable = (name) => {
  const golden = readFileSync(new URL(`../../internal/templgen/testdata/golden/slotnames/${name}`, import.meta.url), "utf8");
  const [, key, quoted] = golden.match(/RegisterScript\("(\w+)", ("(?:[^"\\]|\\.)*")\)/);
  return { key, source: JSON.parse(quoted.replace(/\\x([0-9a-f]{2})/g, "\\u00$1")) };
};

const { key, source } = goldenTable("siblings_templ.go.golden");
const { default: makeTable } = await import(`data:text/javascript,${encodeURIComponent(`export default ($) => (${source});`)}`);
const table = { [key]: makeTable($) };
const block = table[key].at(-1)[0]; // the block of if shown.Get()

// setup returns the captures of the block and render, which runs it as
// block.js does after the first render: no identities to adopt. render
// returns the markup and the state signals by the reference of the text
// that shows each.
const setup = (todo, done) => {
  const signals = new Map();
  const owner = createOwner(signals);
  const ctx = { table, signals, owner, page: owner, token: "t", procedures: new Map(), shards: new Map(), forms: new Map(), dev: false };
  const captures = [signal(true), signal(true), signal(true), signal(todo), signal(done)];
  const slots = blockState(ctx);
  const render = () => {
    slots.begin(null);
    const b = renderContext(ctx, slots);
    const html = block(...captures)(b);
    slots.end();
    const states = [...b.live, ...b.lists.flat().flatMap((row) => row.live)];
    return { html, state: (ref) => states.filter((e) => e.ref === `${key}.${ref}`).map((e) => e.captures[0]) };
  };
  return { captures, render };
};

const shown = (html, tag) => [...html.matchAll(new RegExp(`<${tag}>(?:<!--.*?-->)*([^<]*)`, "g"))].map((m) => m[1]);

test("the state of the second if is not the first if's when the first closes", () => {
  const { captures, render } = setup([], []);
  render().state(1)[0].set(7n); // x, of if a.Get()
  assert.deepEqual(shown(render().html, "u"), ["2"]); // y is its own
  captures[1].set(false); // a: the first if closes
  assert.deepEqual(shown(render().html, "u"), ["2"], "y shows x's value");
  captures[1].set(true); // and opens again: a state of its own, y's untouched
  const html = render().html;
  assert.deepEqual([shown(html, "i"), shown(html, "u")], [["1"], ["2"]]);
});

test("a row of the second list does not take the state of the first list's row of the same key", () => {
  const { captures, render } = setup(["5"], []);
  render().state(3)[0].set(true); // editing, of the todo row 5
  captures[3].set([]);
  captures[4].set(["5"]); // the item moves to the done list
  assert.match(render().html, /<li id="d-5"[^>]*>(?:<!--.*?-->)*false/, "confirm of the done row shows the todo row's editing");
});

test("the state of the second call of a component is not the first call's when its branch closes", () => {
  const { captures, render } = setup([], []);
  render().state(0)[0].set(99n); // n of @toggle(a.Get(), 10)
  assert.deepEqual(shown(render().html, "b"), ["99", "20"]);
  captures[1].set(false);
  assert.deepEqual(shown(render().html, "b"), ["20"], "the second toggle shows the first's state");
});

test("a row's state follows its key when the rows are reordered", () => {
  const { captures, render } = setup(["a", "b"], []);
  render().state(3)[0].set(true); // editing, of row a
  captures[3].set(["b", "a"]);
  const html = render().html;
  assert.match(html, /<li id="t-a"[^>]*>(?:<!--.*?-->)*true/);
  assert.match(html, /<li id="t-b"[^>]*>(?:<!--.*?-->)*false/);
});

test("a row key holding the path's separator does not take another row's state", () => {
  // The row "a" inside branch "i0b0" and the row "a\0i0b0", and keys that
  // look like the other names of a path.
  const ctx = { signals: new Map() };
  const slots = blockState(ctx);
  const run = (rows) => {
    slots.begin(null);
    const out = rows.map(([row, branch]) => {
      slots.enter("l0");
      slots.enter(`r${row}`);
      if (branch) slots.enter("i0b0");
      const s = slots.state("i", 0n);
      if (branch) slots.leave();
      slots.leave();
      slots.leave();
      return s;
    });
    slots.end();
    return out;
  };
  const [inBranch] = run([["a", true]]);
  for (const key of ["a\u0000i0b0", 'a","i0b0', "a]#0", "ri0b0", "bl0", "\u0000"]) {
    const [other] = run([["a", true], [key, false]]).slice(1);
    assert.notEqual(other, inBranch, `the row ${JSON.stringify(key)} took the state of the row a's branch`);
  }
});

// The block of if shown.Get() of scopes.templ, beside siblings.templ.
const scopes = goldenTable("scopes_templ.go.golden");
const { default: makeScopes } = await import(`data:text/javascript,${encodeURIComponent(`export default ($) => (${scopes.source});`)}`);
const scopesTable = { [scopes.key]: makeScopes($) };

// renderScopes runs the block of Scopes as setup's render does.
const renderScopes = (captures) => {
  const signals = new Map();
  const owner = createOwner(signals);
  const ctx = { table: scopesTable, signals, owner, page: owner, token: "t", procedures: new Map(), shards: new Map(), forms: new Map(), dev: false };
  const slots = blockState(ctx);
  return () => {
    slots.begin(null);
    const b = renderContext(ctx, slots);
    const html = scopesTable[scopes.key].at(-1)[0](...captures)(b);
    slots.end();
    return { html, state: (ref) => b.live.filter((e) => e.ref === `${scopes.key}.${ref}`).map((e) => e.captures[0]) };
  };
};

test("the state of a switch's case is not the state of an if beside it when the if closes", () => {
  const captures = [signal(true), signal(true), signal(1n)]; // shown, on, mode
  const render = renderScopes(captures);
  render().state(1)[0].set("A"); // a, of if on.Get()
  captures[1].set(false);
  assert.deepEqual(shown(render().html, "s"), ["s"], "the case's s shows a's value");
});

test("children a component places twice keep a state each when the first placement closes", () => {
  const captures = [signal(true), signal(true), signal(0n)];
  const render = renderScopes(captures);
  render().state(4)[0].set(9n); // c, of the children in <header>
  assert.deepEqual(shown(render().html, "b"), ["9", "0"]);
  captures[1].set(false); // frame's if open closes
  assert.deepEqual(shown(render().html, "b"), ["0"], "the children in <footer> show the header's c");
});

// The block of if shown.Get() of values.templ: component values.
const values = goldenTable("values_templ.go.golden");
const { default: makeValues } = await import(`data:text/javascript,${encodeURIComponent(`export default ($) => (${values.source});`)}`);

test("a component value keeps its state when a value beside it leaves", () => {
  const signals = new Map();
  const owner = createOwner(signals);
  const valuesTable = { [values.key]: makeValues($), [scopes.key]: scopesTable[scopes.key] };
  const ctx = { table: valuesTable, signals, owner, page: owner, token: "t", procedures: new Map(), shards: new Map(), forms: new Map(), dev: false };
  const captures = [signal(true), signal(true)]; // shown, a
  const slots = blockState(ctx);
  const render = () => {
    slots.begin(null);
    const b = renderContext(ctx, slots);
    const html = valuesTable[values.key].at(-1)[0](...captures)(b);
    slots.end();
    return { html, states: b.live.filter((e) => e.captures?.length === 1).map((e) => e.captures[0]) };
  };
  const { states } = render();
  states[0].set(9n); // counter(1), made as v
  states[2].set(8n); // counter(3), given to show
  assert.deepEqual(shown(render().html, "em"), ["9", "2", "8", "4"]);
  captures[1].set(false);
  assert.deepEqual(shown(render().html, "em"), ["2", "4"], "the values after the if show the state of those inside it");
});
