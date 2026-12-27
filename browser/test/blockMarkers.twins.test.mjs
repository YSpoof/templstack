// The markers of browser/blockMarkers.js and the triggers on.Leave, on.Flash
// and on.Failure against the server's markup for the same template
// (browser/testdata/markertwins.json, held to the server's render by rx/ref
// TestMarkersTwins): a page view's render and a block's first run write the
// same markup, payloads aside, and the same identities, those of the
// two-way bindings included.
import { test } from "node:test";
import assert from "node:assert/strict";
import { renderContext } from "../blockRender.js";
import { blockState } from "../blockSlots.js";
import { signal } from "../reactive.js";
import { isIdentity } from "../signalTable.js";
import { identities, shape } from "./twinIds.mjs";
import { awkward, cases, intRowsType, person, personType, render, row, rows, server, table, views } from "./blockMarkersFake.mjs";

const decode = (s) => s.replace(/&(amp|#34|#39|lt|gt);/g, (e) => ({ "&amp;": "&", "&#34;": '"', "&#39;": "'", "&lt;": "<", "&gt;": ">" })[e]);

/**
 * modelIds lists, in document order, the identity of the signal each
 * data-ts-model declares, which twinIds.mjs identities does not read: the
 * first entry of the server's JSON payload, or of a live entry's model,
 * named by its key in render.signals, null for state without one.
 */
const modelIds = (html, render = null) => {
  const named = new Map([...(render?.signals ?? [])].map(([key, value]) => [value, String(JSON.parse(key))]));
  return [...html.matchAll(/data-ts-model="\S+ ([^"]*)"/g)].map(([, value]) => {
    const payload = decode(value);
    if (payload.startsWith("@")) {
      const s = render.live[Number(payload.split(" ")[0].slice(1))].model[0];
      return named.get(s) ?? null;
    }
    const [entry] = JSON.parse(payload.slice(0, payload.lastIndexOf("]") + 1));
    return isIdentity(entry[0]) ? String(entry[0]) : null;
  });
};

test("every case of the table has a view, and every view a case", () => {
  assert.deepEqual(Object.keys(views).sort(), cases.map((c) => c.name).sort());
});

for (const { name, templ, server: html } of cases) {
  test(`${name}: ${templ}`, () => {
    const got = render(views[name]);
    assert.equal(shape(got.html), shape(html));
    assert.deepEqual(identities(got.html, got), identities(html));
    assert.deepEqual(modelIds(got.html, got), modelIds(html));
  });
}

test("the payloads are the only difference: the bytes outside them are equal", () => {
  for (const { name, server: html } of cases) {
    const got = render(views[name]).html;
    // Markers aside, the markup is byte for byte the server's.
    const strip = (s) => s.replace(/ data-ts-[^=]+="[^"]*"/g, "").replace(/<!--[^>]*-->/g, "");
    assert.equal(strip(got), strip(html), name);
    assert.ok(strip(got).length > 0 || name === "Block", name);
  }
});

test("the comparison sees a binding to another field and a guard's other kind", () => {
  const html = server("BindField");
  const other = render((b) => views.BindField(b).replace('value="3"', 'value="4"'));
  assert.notEqual(shape(other.html), shape(html));
  const kind = render((b) => views.ConfirmLeave(b).replace(" g leave ", " t leave "));
  assert.notEqual(shape(kind.html), shape(server("ConfirmLeave")));
  assert.deepEqual(modelIds(html), ["0:0", "0:0", "0:0", "0:0"]);
  assert.deepEqual(identities(server("BindFieldRows")), ["0:0", "0:1", "0:2", "0:1", "0:3", "0:1", "0:2", "0:3"]);
});

/**
 * Each block's first run in the browser, adopting the identities the
 * server's end comment lists, writes the server's content with the same
 * identities. captures are the block's, made in the test, each under the
 * identity the server's open comment gives it.
 */
const blocks = {
  BindAtRows: () => [rows(row(1n, { Note: "x" }), row(2n, { Note: awkward, Done: true }))],
  BindFieldRows: () => [Object.freeze(["a", awkward]), ""],
  Block: () => [true, false, person("Ann", 3n), ""],
};
for (const [name, values] of Object.entries(blocks)) {
  test(`${name}: the block adopts the server's identities`, () => {
    const [, ref, inner, list] = /<!--ts% T (\S+) [^>]*-->(.*)<!--\/ts% T(?: (\[[^\]]*\]))?-->/s.exec(server(name));
    const ctx = { table, token: "T", signals: new Map() };
    const captures = values().map((v, i) => {
      const s = signal(v);
      ctx.signals.set(JSON.stringify(`0:${i}`), s);
      return s;
    });
    const slots = blockState(ctx);
    slots.begin(list === undefined ? [] : JSON.parse(list));
    const b = renderContext(ctx, slots, true);
    const [fn] = table.c[Number(ref.split(".")[1])];
    const html = fn(...captures)(b);
    slots.end();
    const got = { live: b.live, signals: ctx.signals };
    assert.equal(shape(html), shape(inner));
    assert.deepEqual(identities(html, got), identities(inner));
    assert.deepEqual(modelIds(html, got), modelIds(inner));
  });
}

test("rows the browser adds write the server's form, their state without an identity", () => {
  const list = signal(rows(row(1n, { Note: "x" }), row(3n, { Note: "<new>" })));
  const ctx = { table, token: "T", signals: new Map() };
  const b = renderContext(ctx, blockState(ctx), true);
  const html = table.c[4][0](list)(b);
  assert.match(html, /<li data-templstack-key="3"><input value="&lt;new&gt;" data-ts-model="T @2"><input type="checkbox" data-ts-model="T @3"><\/li>/);
  const added = render((b) => {
    b.state("[t]", Object.freeze([]));
    b.state("t", "");
    return table.c[5][0](signal(Object.freeze(["n"])), signal(""))(b);
  });
  assert.deepEqual(modelIds(added.html, added), ["0:2"], "a page view's slots name it");
  const s = blockState(ctx);
  s.begin(null);
  const rowState = renderContext(ctx, s, true);
  const fresh = table.c[5][0](signal(Object.freeze(["n"])), signal(""))(rowState);
  assert.deepEqual(modelIds(fresh, { live: rowState.live, signals: ctx.signals }), [null], "a block's new row: no identity");
  assert.deepEqual(identities(fresh, { live: rowState.live, signals: ctx.signals }), [null], "the guard's state");
});

test("a binding the server refuses throws in the browser too", () => {
  render((b) => {
    const p = b.state(personType, person("a"));
    assert.throws(() => b.bindField("field", p, "Admin", "lazy"), /Lazy and Debounce apply to text and number fields/);
    assert.throws(() => b.bindField("open", p, "Name", ""), /takes a bool/);
    const list = b.state(intRowsType, rows());
    assert.equal(b.bindAt("field", list, 1n, "Price", ""), ' value="0" data-ts-model="T @0"', "no row: the zero value");
    return "";
  });
});
