// Islands in a page view (design-pages-islands.md 1.2): a shard placed in a
// view the browser renders writes the shard's comments as the server's
// placement does, instance numbers 0.N in render order, option words from
// the handle, the payload as the server's writer encodes it; Defer and Lazy
// with the fallback the view renders, byte for byte; Component as defer
// with no content, which the runtime loads after the bind. The cases are
// browser/testdata/islands.json, which rx/ref's TestIslandsTwins holds to
// the server's render; the views are written by hand in the form the
// generator emits:
//
//   o += b.island(KIND, HANDLE, [ARGS], FALLBACK);
//
// KIND "component", "defer" or "lazy"; HANDLE the shard's name, or [NAME,
// WORD, ...] with its static option words (debounce=MS, every=MS, live);
// ARGS the placement's arguments; FALLBACK null or a builder function.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { renderContext } from "../blockRender.js";
import { blockState, pageSlots } from "../blockSlots.js";
import { viewSlots } from "../blockIsland.js";
import { shape } from "./twinIds.mjs";

const { cases } = JSON.parse(readFileSync(new URL("../testdata/islands.json", import.meta.url), "utf8"));

const feed = ["twin.feed", "debounce=200", "every=10000"];

const views = {
  Defer: (b) => {
    let o = "";
    const v_q = b.state("t", "go");
    o += "<p>";
    o += b.island("defer", "twin.cards", [v_q, 10n], (b) => {
      let o = "";
      o += "<i>Loading</i>";
      return o;
    });
    o += "</p>";
    return o;
  },
  DeferNil: (b) => {
    const v_q = b.state("t", "");
    return b.island("defer", "twin.cards", [v_q, -3n], null);
  },
  LazyWords: (b) => b.island("lazy", feed, [], () => '<div class="h"></div>'),
  Component: (b) => {
    const v_q = b.state("t", "x");
    return "<p>" + b.island("component", "twin.cards", [v_q, 1n], null) + "</p>";
  },
  ComponentWords: (b) => b.island("component", feed, [], null),
  PlainValues: (b) => {
    let o = "";
    o += b.island("defer", "twin.plain", ["a-b<c>&\"d'", true, 1.5], null);
    o += b.island("lazy", "twin.plain", ["", false, 2], null);
    o += b.island("defer", "twin.plain", ["é ", false, 1e21], null);
    return o;
  },
  Numbering: (b) => {
    let o = "";
    const v_a = b.state("i", 1n);
    o += b.island("defer", "twin.count", [v_a], (b) => {
      b.state("i", 7n);
      return "<i>wait</i>";
    });
    const v_z = b.state("i", 2n);
    o += b.island("lazy", feed, [], null);
    o += b.island("component", "twin.count", [v_z], null);
    o += b.island("defer", "twin.count", [v_z], null);
    return o;
  },
  StructValue: (b) => b.island("defer", "twin.note", [{ Title: "a", Count: 3n, Ratio: 1.5, On: true, Tags: ["x", "y"], Inner: { Name: "in", Items: [1n, 2n] } }], null),
  StructZero: (b) => b.island("defer", "twin.note", [{ Title: "", Count: 0n, Ratio: 0, On: false, Tags: [], Inner: { Name: "", Items: [] } }], null),
  StructEscaped: (b) => b.island("lazy", "twin.note", [{ Title: "a-b<c>&\"d'\\\n é\u2028", Count: 0n, Ratio: 0, On: false, Tags: ["<", "-1"], Inner: { Name: "-", Items: [-3n] } }], null),
  Storage: (b) => {
    let o = "";
    const v_f = b.stored("l", "fav", "t", "x");
    o += b.island("defer", "twin.fav", [v_f], null);
    o += b.island("lazy", "twin.fav", [v_f], null);
    return o;
  },
};

const render = (view, table = {}) => {
  const ctx = { table, token: "T", signals: new Map() };
  const b = renderContext(ctx, viewSlots(ctx), true);
  return { html: view(b), signals: ctx.signals };
};

for (const c of cases) {
  test(`${c.name}: ${c.templ}`, () => {
    assert.ok(views[c.name], `no view for ${c.name}`);
    assert.equal(render(views[c.name]).html, c.browser ?? c.server);
  });
}

test("every view has a case", () => {
  assert.deepEqual(Object.keys(views).sort(), cases.map((c) => c.name).sort());
});

test("the islands' fallbacks take the identities of the region in render order, as the server's", () => {
  const { signals } = render(views.Numbering);
  assert.deepEqual([...signals.keys()], ['"0:0"', '"0:1"', '"0:2"']);
});

test("a live shard's word is live=0: the browser has no generation", () => {
  const { html } = render((b) => b.island("lazy", ["app.cards", "every=5000", "live"], [], null));
  assert.equal(html, "<!--ts# T app.cards 0.1 lazy every=5000 live=0 []--><!--/ts# T-->");
});

test("a fallback with markers renders them as the view's: payloads aside, as the server's", () => {
  const table = { e: [[(n) => n.get(), ["si"]]] };
  const { html } = render((b) => {
    const v_n = b.state("i", 4n);
    return b.island("defer", "twin.count", [v_n], (b) => "<i>" + b.text("e.0", [v_n]) + "</i>");
  }, table);
  assert.equal(shape(html), shape('<!--ts# T twin.count 0.1 defer [["0:0","i","4"]]--><i><!--ts$ T e.0 [["0:0","i","4"]]-->4<!--/ts$ T--></i><!--/ts# T-->'));
});

test("an island inside a block, or in a render without the page's slots, throws: the generator stops such a page", () => {
  const table = { e: [[() => (b) => b.island("defer", "twin.feed", [], null), []]] };
  assert.throws(() => render((b) => b.block("e.0", []), table), /island.*block/);
  const ctx = { table, token: "T", signals: new Map() };
  const slots = blockState(ctx);
  slots.begin(null);
  assert.throws(() => renderContext(ctx, slots, true).island("defer", "twin.feed", [], null), /island.*block/);
  assert.throws(() => renderContext(ctx, pageSlots(ctx), true).island("defer", "twin.feed", [], null), /island.*block/);
});

test("a malformed placement throws: kind, name, word, a slice or a derived value as argument", () => {
  assert.throws(() => render((b) => b.island("later", "twin.feed", [], null)), /kind/);
  assert.throws(() => render((b) => b.island("defer", "", [], null)), /name/);
  assert.throws(() => render((b) => b.island("defer", ["twin.feed", "later"], [], null)), /word/);
  assert.throws(() => render((b) => b.island("defer", ["twin.feed", "every=5"], [], null)), /every/);
  assert.throws(() => render((b) => b.island("defer", "twin.feed", [["a"]], null)), /slice/);
  const table = { e: [[() => 1n, []]] };
  assert.throws(() => render((b) => b.island("defer", "twin.feed", [b.derived("e.0", [])], null), table), /derived/);
});
