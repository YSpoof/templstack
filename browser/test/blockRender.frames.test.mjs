// Sibling scopes through components of another package: a wrapper of
// another package that holds no state of its own renders the stateful
// component its caller gives it (a value, a struct of components,
// children); the caller's block names its scopes all the same, so the
// second sibling never takes the first's signal when the first leaves
// (internal/templgen/blockcalls.go rendersGiven). And rows without a key
// that render state given them keep it by their index. The functions are
// the generator's own: the tables of the coherence suite's package view
// (internal/coherence/blocks/view/cases_frames.templ) and of view/kit.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import { renderContext } from "../blockRender.js";
import { blockState } from "../blockSlots.js";
import { createOwner, signal } from "../reactive.js";
import * as $ from "../expr.js";

const viewDir = new URL("../../internal/coherence/blocks/view/", import.meta.url);

/** tablesOf returns the tables the generated files of dir register, by key. */
const tablesOf = async (dir) => {
  const tables = {};
  for (const name of readdirSync(dir).filter((n) => n.endsWith("_templ.go"))) {
    const m = readFileSync(new URL(name, dir), "utf8").match(/RegisterScript\("(\w+)", ("(?:[^"\\]|\\.)*")\)/);
    if (!m) continue;
    const source = JSON.parse(m[2].replace(/\\x([0-9a-f]{2})/g, "\\u00$1"));
    const { default: make } = await import(`data:text/javascript,${encodeURIComponent(`export default ($) => (${source});`)}`);
    tables[m[1]] = make($);
  }
  return tables;
};

const table = { ...(await tablesOf(viewDir)), ...(await tablesOf(new URL("kit/", viewDir))) };

/** blockOf returns the function of the block whose markup starts with text. */
const blockOf = (text) => {
  const found = Object.values(table)
    .flat()
    .filter(([fn]) => String(fn).includes(`o += "${text}`));
  assert.equal(found.length, 1, `blocks writing ${text}`);
  return found[0][0];
};

/**
 * setup returns render, which runs the block that writes text with
 * captures as block.js does after the first render, and returns its markup
 * and the signals of its states in call order.
 */
const setup = (text, captures) => {
  const signals = new Map();
  const owner = createOwner(signals);
  const ctx = { table, signals, owner, page: owner, token: "t", procedures: new Map(), shards: new Map(), forms: new Map(), dev: false };
  const slots = blockState(ctx);
  const block = blockOf(text);
  return () => {
    slots.begin(null);
    const html = block(...captures)(renderContext(ctx, slots));
    slots.end();
    return { html, states: slots.signals() };
  };
};

const shown = (html, tag) => [...html.matchAll(new RegExp(`<${tag}>(?:<!--.*?-->)*([^<]*)`, "g"))].map((m) => m[1]);

for (const [text, captures, close] of [
  ["frames", [signal(true), signal(true), signal(true), 20n], 1], // two ifs, each @kit.Frame(stepCounter(...))
  ["wrapped", [signal(true), signal(true), 20n], 1], // through stepFramed, of the caller's package
  ["parts", [signal(true), signal(true), 20n], 1], // kit.Slots(kit.Parts{Body: ...})
  ["boxes", [signal(true), signal(true), 20n], 1], // @kit.Box() { @stepCounter(...) }
]) {
  test(`the second ${text} sibling keeps its state when the first leaves`, () => {
    const render = setup(text, captures);
    render().states[1].set(55n); // n of the second stepCounter
    assert.deepEqual(shown(render().html, "b"), ["10", "55"]);
    captures[close].set(false); // the first sibling's if closes
    assert.deepEqual(shown(render().html, "b"), ["55"], "the second sibling shows the first's state");
  });
}

test("rows without a key keep the state given them by their index", () => {
  const items = signal(["a", "b"]);
  const render = setup("unkeyed", [signal(true), items]);
  const { states } = render(); // the children's n of rows a and b, then stepShown's
  states[0].set(7n);
  states[2].set(8n);
  assert.deepEqual([shown(render().html, "i"), shown(render().html, "em")], [["7", "0"], ["8", "0"]]);
  items.set(["b"]); // row a leaves: row b is row 0 now, and takes its state
  const html = render().html;
  assert.match(html, /<p>b/);
  assert.deepEqual([shown(html, "i"), shown(html, "em")], [["7"], ["8"]]);
});
