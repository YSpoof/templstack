// Refs in blocks (design-components-complete.md 2.5): a block's render in
// the browser keeps the identities of its Ref calls, adopted from the
// server's end comment, and gives a ref of a row the browser adds one of its
// own (bN). A handler reaches the element its ref names now: after the
// block rendered again whole, after a row rendered again alone, from a
// handler inside the block or outside it. The block functions are written
// by hand in the form the generator emits.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import "./fakeDomExtra.mjs"; // isConnected, which a ref's method reads
import { renderContext } from "../blockRender.js";
import { blockState } from "../blockSlots.js";

const table = {
  d: [
    // d.0: for _, r := range list.Get() { <li key=r>{{ x := Ref(ctx) }} if mark.Get() == "m" { <p tabindex="0" { x.Attr()... }>{ r }</p> } else { <div ...> }
    // <button { on.Click(func() { x.Focus() })... }>f</button></li> }: an element of another tag replaces the
    // row's when mark changes.
    [
      (list, mark) => (b) => {
        let o = b.list();
        for (const r of list.get()) {
          b.row(o.length, r);
          const x = b.ref();
          const tag = mark.get() === "m" ? "p" : "div";
          o += `<li data-templstack-key="${b.esc(r)}"><${tag} tabindex="0"${b.refAttr(x)}>${b.esc(r)}</${tag}><button${b.on("e", "click", "d.1", [x])}>f</button></li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      ["s[t]", "st"],
    ],
    [(r) => () => r.focus(), ["r"]], // d.1: x.Focus()
    // d.2: if on.Get() || true { {{ r := Ref(ctx) }} {{ n := State(ctx, 4) }} <input { r.Attr()... } class={ on.Get() }/> }
    [
      (on) => (b) => {
        const r = b.ref();
        b.state("i", 4n);
        return `<input${b.refAttr(r)} class="${on.get() ? "on" : "off"}">`;
      },
      ["sb"],
    ],
  ],
};

const anchor = () => comment(`ts%r ${testToken} `);
const anchorEnd = () => comment(`/ts%r ${testToken}`);
const row = (r, id) => h("li", { "data-templstack-key": r }, h("p", { tabindex: "0", "data-ts-ref": String(id) }, r), h("button", { "data-ts-d.1": `e click [${id}]` }, "f"));
const focus = (id) => h("button", { "data-ts-d.1": `e click [${id}]` }, "outside");

test("a row's ref keeps its identity when the row renders again alone, and a new row's ref one of the browser's", async (t) => {
  const errors = captureErrors(t);
  const ul = h("ul", {}, comment('ts% d.0 [[0,"[t]",["a","b"]],[1,"t","m"]]'), anchor(), row("a", 2), row("b", 3), anchorEnd(), comment("/ts% [2,3]"));
  const outside = focus(2);
  const doc = makeDocument(h("html", {}, h("body", {}, ul, outside)));
  const parses = parsing(doc);
  const owner = start(doc, table);
  const named = () => ul.querySelectorAll("[tabindex]");
  const [serverA] = named();
  outside.dispatch("click");
  assert.equal(doc.activeElement, serverA, "the server's element");

  owner.signals.get("0").set(["a", "b", "c"]);
  await settle();
  const c = ul.querySelectorAll("li")[2];
  assert.equal(named()[0], serverA, "row a is kept");
  assert.equal(named()[2].getAttribute("data-ts-ref"), `${testToken} b0`);
  c.querySelector("button").dispatch("click");
  assert.equal(doc.activeElement, named()[2], "a new row's handler reaches its element");

  owner.signals.get("1").set("n"); // every row renders again alone
  await settle();
  const [a, b] = named();
  assert.notEqual(a, serverA);
  assert.deepEqual([a, b].map((el) => [el.localName, el.getAttribute("data-ts-ref")]), [
    ["div", `${testToken} 2`],
    ["div", `${testToken} 3`],
  ]);
  outside.dispatch("click");
  assert.equal(doc.activeElement, a, "a handler outside the block reaches the row's new element");
  ul.querySelectorAll("li")[1].querySelector("button").dispatch("click");
  assert.equal(doc.activeElement, b, "a row's own handler too");
  assert.equal(parses(), 2, "row c, then rows a and b in one parse, each morphed and bound again alone (blockRows.js)");
  assert.deepEqual(errors, []);
});

test("a ref of a block rendered again whole names the new element", async (t) => {
  const errors = captureErrors(t);
  const div = h("div", {}, comment('ts% d.2 [[0,"b",false]]'), h("input", { "data-ts-ref": "1", class: "off" }), comment("/ts% [1,2]"));
  const outside = focus(1);
  const doc = makeDocument(h("html", {}, h("body", {}, div, outside)));
  parsing(doc);
  const owner = start(doc, table);
  owner.signals.get("0").set(true);
  await settle();
  const input = div.querySelector("input");
  assert.equal(input.getAttribute("class"), "on");
  assert.equal(input.getAttribute("data-ts-ref"), `${testToken} 1`);
  assert.equal(owner.signals.get("2")?.get(), 4n, "the State after the Ref adopted its identity");
  outside.dispatch("click");
  assert.equal(doc.activeElement, input);
  assert.deepEqual(errors, []);
});

test("a ref placed twice in one render fails the render, as on the server", () => {
  const ctx = { table, token: "T", signals: new Map() };
  const slots = blockState(ctx);
  slots.begin(null);
  const b = renderContext(ctx, slots);
  const r = b.ref();
  b.refAttr(r);
  assert.throws(() => b.refAttr(r), /ref b0 is already on an element/);
});

test("data-ts-ref takes a browser's identity bN, and nothing else of that form", (t) => {
  const errors = captureErrors(t);
  start(makeDocument(h("input", { "data-ts-ref": "b7" }), h("input", { "data-ts-ref": "b7x" })), table);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1]), /malformed element reference/);
});
