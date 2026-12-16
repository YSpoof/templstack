// Lists of rows and the page region (block-rows-rebound-alone with
// keep-layouts-on-navigation): a region block's rows and their record go
// with the region at a page swap; the new page's block takes its own
// server rows on its first run; a layout block keeps its record, and its
// rows their elements, across swaps.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { parseFake, parsing } from "./blockFake.mjs";
import { liveEffects } from "../reactive.js";
import { settle, setup, table } from "./navigateRegionFake.mjs";

// e4.0: for _, r := range rows.Get() { n := State(ctx, 0); <li id={ where + "-" + r }>{ n }<button +1/></li> }, a list of rows
table.e4 = [
  [
    (where, rows) => (b) => {
      let o = b.list();
      for (const r of rows.get()) {
        b.row(o.length, `${where}-${r}`);
        const n = b.state("i", 0n);
        o += `<li id="${b.esc(where)}-${b.esc(r)}">${b.text("e4.1", [n])}<button${b.on("e", "click", "e4.2", [n])}>+</button></li>`;
        b.rowEnd(o.length);
      }
      return o + b.listEnd();
    },
    ["t", "s[t]"],
  ],
  [(n) => n.get(), ["si"]], // e4.1: a row's count
  [(n) => () => n.set(n.get() + 1n), ["si"]], // e4.2: count up
];

const json = (value) => JSON.stringify(value);

/**
 * block returns the server's markup of block e4.0 in the part where (l, the
 * layout; r, the region): rows a and b of the signal rows, whose counts are
 * the signals ids.
 */
const block = (where, rows, ids) => {
  const row = (r, id) => h("li", { id: `${where}-${r}` }, comment(`ts$ e4.1 [[${json(id)},"i","0"]]`), "0", comment("/ts$"), h("button", { "data-ts-e4.2": `e click [[${json(id)},"i","0"]]` }, "+"));
  return h("ul", { id: where }, comment(`ts% e4.0 [${json(where)},[${json(rows)},"[t]",["a","b"]]]`), comment("ts%r "), row("a", ids[0]), row("b", ids[1]), comment("/ts%r"), comment(`/ts% ${json(ids)}`));
};

/**
 * withRows shows /a with a list block in the layout (rows 5, counts 6 and
 * 7) and one in the region (rows "0:1", counts "0:2" and "0:3"); every page
 * of the frame renders the same.
 */
const withRows = async (t) => {
  const s = await setup(t, { extra: () => ({ layout: [block("l", 5, [6, 7])], region: [block("r", "0:1", ["0:2", "0:3"])] }) });
  const parses = parsing(s.doc);
  const li = (id) => s.doc.getElementById(id);
  const rows = (where) => s.current.owner.signals.get(where === "l" ? "5" : '"0:1"');
  const texts = (where) => s.doc.getElementById(where).childNodes.filter((n) => n.nodeType === 1).map((n) => `${n.getAttribute("id")}=${n.textContent}`).join(",");
  return { ...s, parses, li, rows, texts };
};

test("a region block's rows go with the region; the new page's block takes its own server rows; a layout block keeps its record", async (t) => {
  const s = await withRows(t);
  s.li("l-a").mark = "layout";
  s.li("r-a").mark = "region";
  s.rows("r").set(["a", "b", "c"]);
  s.rows("l").set(["a", "b", "c"]);
  await settle();
  assert.deepEqual([s.parses(), s.li("r-a").mark, s.li("l-a").mark], [2, "region", "layout"], "both first runs recorded the server's rows");
  s.li("r-c").childNodes.at(-1).dispatch("click");
  await settle();
  const old = { rows: s.rows("r"), button: s.li("r-a").childNodes.at(-1), count: s.current.owner.signals.get('"0:2"') };
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(s.texts("r"), "r-a=0+,r-b=0+", "the new page's server rows");
  const effects = liveEffects();
  old.button.dispatch("click");
  old.rows.set(["b"]);
  await settle();
  assert.deepEqual([old.count.get(), s.parses(), liveEffects()], [0n, 2, effects], "no binding of the old page's rows runs");
  const fresh = s.li("r-a");
  assert.equal(fresh.mark, undefined);
  s.rows("r").set(["a", "c"]);
  s.rows("l").set(["c", "b", "a"]);
  await settle();
  assert.equal(s.parses(), 3, "one parse, of the new row c of the region; none for the layout's reorder");
  assert.deepEqual([s.li("r-a"), s.li("l-a").mark], [fresh, "layout"], "both took the fast path");
  assert.deepEqual([s.texts("r"), s.texts("l")], ["r-a=0+,r-c=0+", "l-c=0+,l-b=0+,l-a=0+"]);
  s.click("to/a");
  await settle();
  assert.equal(liveEffects(), effects, "a swap leaves no row binding behind");
  assert.equal(s.li("l-a").mark, "layout");
});

// e4.3: for i, t := range []string{or(tab.Get(), "none"), "same"} { <li>{ t }</li> }, unkeyed: a list of rows of the region over the layout's URL state tab
table.e4.push([
  (tab) => (b) => {
    let o = b.list();
    for (const [i, t] of [tab.get() || "none", "same"].entries()) {
      b.row(o.length, String(i));
      o += `<li>${b.esc(t)}</li>`;
      b.rowEnd(o.length);
    }
    return o + b.listEnd();
  },
  ["st"],
]);

// The first run's rule (block-rows-bounds) after a region swap: the new
// region's block runs before the layout's URL state takes the new address,
// with the old address's value, which is the signal's declared one; the
// server rendered the region for the new address. Its rows are recorded
// against the old value's render, unkeyed, and the URL state's change that
// follows at once renders the rows that differ: what shows is the new
// address's, and the next change takes the fast path.
test("a region block over the layout's URL state shows the new address's rows after a swap, and keeps its rows after", async (t) => {
  let served = "";
  const s = await setup(t, {
    extra: () => ({ region: [h("ul", { id: "tabRows" }, comment(`ts% e4.3 [[2,"t",${json(served)}]]`), comment("ts%r "), h("li", {}, served || "none"), h("li", {}, "same"), comment("/ts%r"), comment("/ts%"))] }),
  });
  const parsed = [];
  s.doc.fragments = { get: (html) => (context) => (parsed.push(html), parseFake(html, context)) };
  const rows = () => s.doc.getElementById("tabRows").childNodes.filter((n) => n.nodeType === 1);
  served = "z";
  s.click("to/bz");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.deepEqual(rows().map((li) => li.textContent), ["z", "same"]);
  assert.deepEqual(parsed, ["<li>z</li>"], "recorded at the first run with the old address's value, then the row that differs");
  const same = rows()[1];
  s.doc.getElementById("setTab").dispatch("click");
  await settle();
  assert.deepEqual(rows().map((li) => li.textContent), ["y", "same"]);
  assert.equal(rows()[1], same, "the unchanged row kept");
});
