// Blocks and the page region (keep-layouts-on-navigation with
// add-reactive-structure): a block's row state in the region is of the
// region's scope, adopted from the server's "0:N" identities or made in the
// browser; it survives the block's render again and goes with the region on
// a page swap, so the new page's block starts from the server's state. A
// block in a layout keeps its rows' state across page swaps. A handler's run
// in a block of the region belongs to the region (ctx.page): a page swap
// ends it at its await; one in a layout's block goes on.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment, h } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { layout, log, settle, setup, table } from "./navigateRegionFake.mjs";

// e3.0: for _, r := range rows.Get() { n := State(ctx, 0); <li id={ where + "-" + r }>{ n }<button +1/><button save/></li> }
table.e3 = [
  [
    (where, rows, save) => (b) => {
      let o = "";
      for (const r of rows.get()) {
        b.enter(r);
        const n = b.state("i", 0n);
        o += `<li id="${b.esc(where)}-${b.esc(r)}">${b.text("e3.1", [n])}<button class="inc"${b.on("e", "click", "e3.2", [n])}>+</button><button class="save"${b.on("e", "click", "e3.3", [where, save])}>save</button></li>`;
        b.leave();
      }
      return o;
    },
    ["t", "s[t]", "p"],
  ],
  [(n) => n.get(), ["si"]], // e3.1: a row's count
  [(n) => () => n.set(n.get() + 1n), ["si"]], // e3.2: count up
  [(where, p) => async () => { await p.call(); log.push(`saved ${where}`); }, ["t", "p"]], // e3.3: a call, then a statement
];

const json = (value) => JSON.stringify(value);

/**
 * block returns the server's markup of block e3.0 in the part where (l, the
 * layout; r, the region): rows a and b of the signal rows, whose counts
 * are the signals ids.
 */
const block = (where, rows, ids) => {
  const row = (r, id) =>
    h(
      "li",
      { id: `${where}-${r}` },
      comment(`ts$ e3.1 [[${json(id)},"i","0"]]`),
      "0",
      comment("/ts$"),
      h("button", { class: "inc", "data-ts-e3.2": `e click [[${json(id)},"i","0"]]` }, "+"),
      h("button", { class: "save", "data-ts-e3.3": `e click [${json(where)},"app.save"]` }, "save"),
    );
  return h("ul", { id: where }, comment(`ts% e3.0 [${json(where)},[${json(rows)},"[t]",["a","b"]],"app.save"]`), row("a", ids[0]), row("b", ids[1]), comment(`/ts% ${json(ids)}`));
};

/**
 * withBlocks shows /a with a block in the layout (rows 5, counts 6 and 7)
 * and one in the region (rows "0:1", counts "0:2" and "0:3"), as the server
 * numbers them; every page of the frame renders the same.
 */
const withBlocks = async (t, options = {}) => {
  const s = await setup(t, { ...options, extra: () => ({ layout: [block("l", 5, [6, 7])], region: [block("r", "0:1", ["0:2", "0:3"])] }) });
  const parses = parsing(s.doc);
  const button = (id, kind) => s.doc.getElementById(id).childNodes.find((n) => n.nodeType === 1 && n.getAttribute("class") === kind);
  const counts = (where) =>
    s.doc
      .getElementById(where)
      .childNodes.filter((n) => n.nodeType === 1)
      .map((li) => `${li.getAttribute("id")}=${li.textContent.replace("+save", "")}`)
      .join(",");
  return { ...s, parses, button, counts };
};

// A block in the region: row state of the region's scope.
test("a region block's row state survives its render again and goes with the region; a layout block's stays", async (t) => {
  const s = await withBlocks(t);
  const regionRows = s.current.owner.signals.get('"0:1"');
  const layoutRows = s.current.owner.signals.get("5");
  s.button("r-b", "inc").dispatch("click");
  s.button("r-b", "inc").dispatch("click");
  s.button("l-a", "inc").dispatch("click");
  regionRows.set(["b", "a", "c"]);
  layoutRows.set(["b", "a"]);
  await settle();
  assert.equal(s.counts("r"), "r-b=2,r-a=0,r-c=0", "kept by key across the region block's render again");
  assert.equal(s.counts("l"), "l-b=0,l-a=1");
  s.button("r-c", "inc").dispatch("click"); // a row made in the browser
  await settle();
  const parsed = s.parses();
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  assert.equal(s.counts("r"), "r-a=0,r-b=0", "the new page's rows, from the server's state");
  assert.ok(s.current.owner.signals.get('"0:1"') !== regionRows, "the old region's rows are no longer registered");
  assert.equal(s.current.owner.signals.get('"0:2"').get(), 0n, "the new page's count of a, declared by its markers");
  assert.equal(s.counts("l"), "l-b=0,l-a=1", "the layout's block keeps its rows and their state");
  regionRows.set(["a"]); // the old region's block is gone with it
  await settle();
  assert.equal(s.parses(), parsed, "no render of a released block");
  s.current.owner.signals.get('"0:1"').set(["b", "a"]);
  s.button("r-a", "inc").dispatch("click");
  layoutRows.set(["a", "b"]);
  await settle();
  assert.equal(s.counts("r"), "r-b=0,r-a=1", "the new page's block follows its state");
  assert.equal(s.counts("l"), "l-a=1,l-b=0", "the layout's block still follows its state");
});

// A handler's run in a block of the region belongs to the region.
test("a page swap ends a run in a region block at its await; a run in a layout block goes on", async (t) => {
  const s = await withBlocks(t, { holdCalls: true });
  const calls = () => s.requests.filter((r) => String(r.url).includes("/_templstack/call/"));
  s.button("r-a", "save").dispatch("click");
  s.button("l-a", "save").dispatch("click");
  await settle();
  assert.equal(calls().length, 2);
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps.at(-1), ["/b", "page"]);
  for (const call of calls()) call.respond(200, "application/json", JSON.stringify(["t", "ok"]));
  await settle();
  assert.deepEqual(
    log.filter((entry) => entry.startsWith("saved")),
    ["saved l"],
  );
});
