// Page views (design-page-views.md section 2): the render context of a
// view, the page's body as one browser function, writes its State with the
// identities of the page region's scope (pageSlots), its blocks as the
// server writes them there (b.block) and calls the components the view
// holds (b.component with a function). A region the view rendered binds as
// the server's: same markers, same bindings, and a block's rows keep their
// update one by one. The functions below are written by hand in the form the
// generator writes.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parseFake, parsing } from "./blockFake.mjs";
import { renderContext } from "../blockRender.js";
import { pageSlots } from "../blockSlots.js";

const table = {
  d: [
    // d.0: for _, r := range rows.Get() { n := State(ctx, 0); <li key=r>r { n }<button +1/></li> }
    [
      (rows) => (b) => {
        let o = b.list();
        for (const r of rows.get()) {
          b.row(o.length, r);
          const n = b.state("i", 0n);
          o += `<li data-templstack-key="${b.esc(r)}">${b.esc(r)} ${b.text("d.1", [n])}<button${b.on("e", "click", "d.2", [n])}>+</button></li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      ["s[t]"],
    ],
    [(n) => n.get(), ["si"]], // d.1: a row's count
    [(n) => () => n.set(n.get() + 1n), ["si"]], // d.2: count up
    // d.3: if q != "" { <p>{ q }</p> }: a block without state
    [(q) => (b) => (q === "" ? "" : `<p>${b.esc(q)}</p>`), ["t"]],
    // d.4: a component of the table: <i>{ s }</i>
    [() => (b, s) => `<i>${b.esc(s)}</i>`, []],
  ],
};

// view is a page's view: rows := State(ctx, []string{"a", "b"}), a heading,
// the block d.0 over rows in a list, the block d.3 over q.
const view = (q) => (b) => {
  let o = "";
  const v_rows = b.state("[t]", ["a", "b"]);
  o += "<h1>List</h1><ul>";
  o += b.block("d.0", [v_rows]);
  o += "</ul>";
  o += b.block("d.3", [q]);
  return o;
};

// render runs fn, a view's function given its captures, as the page's
// check does: a render context of the region's scope, flat.
const render = (fn) => {
  const ctx = { table, token: testToken, signals: new Map() };
  const slots = pageSlots(ctx);
  const b = renderContext(ctx, slots, true);
  b.html = fn(b);
  return { ctx, slots, b };
};

const T = testToken;

test("a view's state takes the region's identities in render order; its blocks are written as the server writes them", () => {
  const { ctx, slots, b } = render(view("x"));
  const row = (r, at) => `<li data-templstack-key="${r}">${r} <!--ts$ ${T} d.1 @${at}-->0<!--/ts$ ${T}--><button data-ts-d.2="${T} e click @${at + 1}">+</button></li>`;
  assert.equal(
    b.html,
    `<h1>List</h1><ul><!--ts% ${T} d.0 @0--><!--ts%r ${T} -->${row("a", 1)}${row("b", 3)}<!--/ts%r ${T}--><!--/ts% ${T} ["0:1","0:2"]--></ul>` + `<!--ts% ${T} d.3 @5--><p>x</p><!--/ts% ${T}-->`,
  );
  assert.deepEqual(slots.ids(), ["0:0", "0:1", "0:2"]);
  assert.deepEqual([...ctx.signals.keys()], ['"0:0"', '"0:1"', '"0:2"']);
  assert.deepEqual(ctx.signals.get('"0:0"').get(), ["a", "b"]);
  const [block, , , , , other] = b.live;
  assert.deepEqual([block.ref, block.fn, block.captures], ["d.0", table.d[0][0], [ctx.signals.get('"0:0"')]]);
  assert.deepEqual([other.ref, other.captures], ["d.3", ["x"]]);
  assert.equal(b.lists.length, 1, "the block's list, its rows flat: their markers name b.live");
});

test("a view calls a component it holds as a function, and one of the table by reference", () => {
  const k0 = () => (b, s) => `<b>${b.esc(s)}</b>`;
  const { b } = render((b) => b.component(k0, "<x>") + b.component("d.4", "y"));
  assert.equal(b.html, "<b>&lt;x&gt;</b><i>y</i>");
});

// serverRegion is the region the server writes for view("") with rows a and
// b, in the tests' short marker form.
const item = (r, id) => h("li", { "data-templstack-key": r }, `${r} `, comment(`ts$ d.1 [["${id}","i","0"]]`), "0", comment("/ts$"), h("button", { "data-ts-d.2": `e click [["${id}","i","0"]]` }, "+"));
const serverRegion = () => [
  comment("ts& page"),
  h("h1", {}, "List"),
  h("ul", {}, comment('ts% d.0 [["0:0","[t]",["a","b"]]]'), comment("ts%r "), item("a", "0:1"), item("b", "0:2"), comment("/ts%r"), comment('/ts% ["0:1","0:2"]')),
  comment('ts% d.3 [""]'),
  comment("/ts%"),
  comment("/ts&"),
];

// scenario binds a page, counts up row a, then adds row c, and returns what
// each step showed and how much was parsed.
const scenario = async (t, bind) => {
  const errors = captureErrors(t);
  const { doc, owner, ul } = bind();
  const parses = parsing(doc);
  const rows = () => ul.childNodes.filter((n) => n.nodeType === 1);
  const [a] = rows();
  a.childNodes.find((n) => n.nodeType === 1).dispatch("click");
  await settle();
  owner.signals.get('"0:0"').set(["a", "b", "c"]);
  await settle();
  return { texts: rows().map((li) => li.textContent), parses: parses(), keptA: rows()[0] === a, errors };
};

test("a region the view rendered binds as the server's: its blocks adopt their state, and rows update one by one", async (t) => {
  const server = await scenario(t, () => {
    const doc = makeDocument(h("html", {}, h("body", {}, ...serverRegion())));
    const owner = start(doc, table);
    return { doc, owner, ul: doc.querySelectorAll("ul")[0] };
  });
  const viewed = await scenario(t, () => {
    const { ctx, b } = render(view(""));
    const doc = makeDocument(h("html", {}, h("body", {}, comment(`ts& ${T} page`), ...parseFake(b.html), comment(`/ts& ${T}`))));
    const owner = start(doc, table, { token: T, signals: ctx.signals, live: b.live });
    return { doc, owner, ul: doc.querySelectorAll("ul")[0] };
  });
  assert.deepEqual(server, { texts: ["a 1+", "b 0+", "c 0+"], parses: 1, keptA: true, errors: [] });
  assert.deepEqual(viewed, server);
});
