// Blocks (add-reactive-structure): an if, a for or a switch rendered again
// in the browser. The block functions below are written by hand in the form
// the generator writes (internal/templgen/blockjs.go); the scenarios are
// those of the reactive-structure spec.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, svg, withWindow } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";
import { liveEffects } from "../reactive.js";
import { esc, float, url } from "../blockRender.js";

const table = {
  b: [
    // b.0: the words that contain q, each a keyed row with a button whose
    // handler b.1 picks its word.
    [
      (words, q, picked) => (b) => {
        let o = "";
        for (const w of words) {
          if (!w.includes(q.get())) continue;
          o += `<li data-templstack-key="${b.esc(w)}">${b.esc(w)} <button${b.on("e", "click", "b.1", [w, picked])}>pick</button></li>`;
        }
        return o;
      },
      ["[t]", "st", "st"],
    ],
    [(w, picked) => () => picked.set(w), ["t", "st"]],
    // b.2: an int as reactive text.
    [(n) => n.get(), ["si"]],
    // b.3: rows keyed by id, each with its own n := State(ctx, 0), shown by
    // b.2 and counted up by b.4.
    [
      (rows) => (b) => {
        let o = "";
        for (const r of rows.get()) {
          b.enter(r);
          const n = b.state("i", 0n);
          o += `<li id="${b.esc(r)}">${b.text("b.2", [n])}<button${b.on("e", "click", "b.4", [n])}>+</button></li>`;
          b.leave();
        }
        return o;
      },
      ["s[t]"],
    ],
    [(n) => () => n.set(n.get() + 1n), ["si"]],
    // b.5: a panel: if open { <section>{ count }</section> }.
    [(open, count) => (b) => (open.get() ? `<section>${b.text("b.2", [count])}</section>` : ""), ["sb", "si"]],
    // b.6: the first row, which panics on an empty list.
    [
      (rows) => (b) => {
        if (rows.get().length === 0) throw new Error("runtime error: index out of range [0] with length 0");
        return `<p>${b.esc(rows.get()[0])}</p>`;
      },
      ["s[t]"],
    ],
    // b.7: if show { an input bound to text, an effect that copies text into
    // seen }: live payloads of a model and an effect.
    [(show, text, seen) => (b) => (show.get() ? `<input${b.bind("value", text, null, "")}>${b.effect("b.8", "b.9", [text], [seen])}` : ""), ["sb", "st", "st"]],
    [(text) => text.get(), ["st"]],
    [(seen) => (v) => seen.set(v), ["st"]],
    // b.10, b.11, b.12: rows each calling a component that declares state;
    // a row's slot is keyed by the component's element key, b.11.
    [() => (b, id) => {
      const n = b.state("i", 0n);
      return `<li id="row-${b.esc(id)}">${b.text("b.2", [n])}<button${b.on("e", "click", "b.4", [n])}>+</button></li>`;
    }, []],
    [() => (b, id) => "row-" + id, []],
    [
      (rows) => (b) => {
        let o = "";
        for (const id of rows.get()) {
          b.enter("r" + b.component("b.11", id));
          o += b.component("b.10", id);
          b.leave();
        }
        return o;
      },
      ["s[t]"],
    ],
    // b.13: a list of rows, one keyed <li> per word.
    [
      (words) => (b) => {
        let o = b.list();
        for (const w of words) {
          b.row(o.length, w);
          o += `<li data-templstack-key="${b.esc(w)}">${b.esc(w)}</li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      ["[t]"],
    ],
  ],
};

const row = (w, picked = '[2,"t",""]') => h("li", { "data-templstack-key": w }, `${w} `, h("button", { "data-ts-b.1": `e click ["${w}",${picked}]` }, "pick"));

// page binds a list of the words apple and banana, q "" (signal 1), picked
// "" (signal 2), as the server rendered it.
const page = (t, options = {}) => {
  const errors = captureErrors(t);
  const ul = h("ul", {}, comment('ts% b.0 [["apple","banana"],[1,"t",""],[2,"t",""]]'), row("apple"), row("banana"), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, ul)));
  const parses = parsing(doc);
  const owner = start(doc, table, options);
  const signal = (id) => owner.signals.get(String(id));
  const rows = () => ul.childNodes.filter((n) => n.nodeType === 1);
  return { doc, ul, owner, errors, parses, signal, rows };
};

// Scenario "A filtered list"; requirement "Same markup on both sides".
test("a block adopts the server's markup: nothing is parsed or written at bind", (t) => {
  const p = page(t);
  const before = p.rows();
  assert.equal(p.parses(), 0);
  assert.deepEqual(p.rows(), before);
  assert.deepEqual(p.errors, []);
});

test("a change renders the block again, with no request; two changes in one task render once", async (t) => {
  const p = page(t);
  const [, banana] = p.rows();
  p.signal(1).set("an");
  await settle();
  assert.equal(p.parses(), 1);
  assert.deepEqual(p.rows(), [banana], "the kept row is the same element");
  p.signal(1).set("x");
  p.signal(1).set("");
  await settle();
  assert.equal(p.parses(), 2);
  assert.deepEqual(
    p.rows().map((li) => li.textContent),
    ["apple pick", "banana pick"],
  );
  assert.deepEqual(p.errors, []);
});

test("each row's handler acts on its own row; a removed row's listener is gone; an added row is bound", async (t) => {
  const p = page(t);
  const [apple] = p.rows();
  const appleButton = apple.childNodes[1];
  p.signal(1).set("an");
  await settle();
  assert.equal(appleButton.listenerCount("click"), 0, "the removed row's handler");
  p.rows()[0].childNodes[1].dispatch("click");
  assert.equal(p.signal(2).get(), "banana");
  p.signal(1).set("");
  await settle();
  p.rows()[0].childNodes[1].dispatch("click");
  assert.equal(p.signal(2).get(), "apple", "the row added again is bound");
  assert.deepEqual(p.errors, []);
});

// Requirement "Live payloads only in a client render".
test("a page marker with a live payload is skipped and reported", (t) => {
  const errors = captureErrors(t);
  const button = h("button", { "data-ts-b.1": "e click @0" }, "pick");
  start(makeDocument(button), table);
  assert.equal(button.listenerCount("click"), 0);
  assert.match(String(errors[0]?.[0]), /binding b\.1 skipped/);
  assert.match(String(errors[0]?.[1]), /live payload outside a render in the browser/);
});

// Requirement "Rows and state in a body".
test("row state: adopted from the server, kept by key across renders, fresh for a row that comes back", async (t) => {
  const errors = captureErrors(t);
  const item = (id, n, value) => h("li", { id }, comment(`ts$ b.2 [[${n},"i","${value}"]]`), value, comment("/ts$"), h("button", { "data-ts-b.4": `e click [[${n},"i","${value}"]]` }, "+"));
  const ul = h("ul", {}, comment('ts% b.3 [[0,"[t]",["a","b"]]]'), item("a", 1, "0"), item("b", 2, "2"), comment("/ts% [1,2]"));
  const doc = makeDocument(ul);
  const parses = parsing(doc);
  const owner = start(doc, table);
  const rows = owner.signals.get("0");
  const shown = () => ul.childNodes.filter((n) => n.nodeType === 1).map((li) => `${li.getAttribute("id")}=${li.textContent}`);
  ul.childNodes.find((n) => n.nodeType === 1 && n.getAttribute("id") === "b").childNodes.at(-1).dispatch("click");
  await settle();
  assert.deepEqual(shown(), ["a=0+", "b=3+"], "the server's signal of row b is the block's");
  rows.set(["b", "a"]);
  await settle();
  assert.equal(parses(), 1);
  assert.deepEqual(shown(), ["b=3+", "a=0+"], "kept by key across a reorder");
  rows.set(["a"]);
  await settle();
  rows.set(["a", "b"]);
  await settle();
  assert.deepEqual(shown(), ["a=0+", "b=0+"], "a row that left starts from its initial value");
  ul.childNodes.find((n) => n.nodeType === 1 && n.getAttribute("id") === "b").childNodes.at(-1).dispatch("click");
  await settle();
  assert.deepEqual(shown(), ["a=0+", "b=1+"], "a row made in the browser counts with its own state");
  assert.deepEqual(errors, []);
});

test("a function that throws leaves the region as it is and reports each failed run", async (t) => {
  const errors = captureErrors(t);
  const div = h("div", {}, comment('ts% b.6 [[0,"[t]",["x"]]]'), h("p", {}, "x"), comment("/ts%"));
  const doc = makeDocument(div);
  parsing(doc);
  const owner = start(doc, table);
  owner.signals.get("0").set([]);
  await settle();
  assert.equal(div.childNodes[1].textContent, "x");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /block b\.6 not rendered again/);
  owner.signals.get("0").set(["y"]);
  await settle();
  assert.equal(div.childNodes[1].textContent, "y", "the effect stays");
});

// The first run applies where it read a value the server did not render.
test("a stored value the server did not render is shown on the first run", (t) => {
  const errors = captureErrors(t);
  const ul = h("ul", {}, comment('ts% b.0 [["apple","banana"],[1,"t","",["l","q"]],[2,"t",""]]'), row("apple"), row("banana"), comment("/ts%"));
  const doc = makeDocument(ul);
  const window = withWindow(doc, "https://site.test/");
  window.localStorage = { getItem: (key) => (key === "q" ? '"an"' : null), setItem() {}, removeItem() {} };
  window.sessionStorage = { getItem: () => null, setItem() {}, removeItem() {} };
  const parses = parsing(doc);
  start(doc, table);
  assert.equal(parses(), 1);
  assert.deepEqual(
    ul.childNodes.filter((n) => n.nodeType === 1).map((li) => li.textContent),
    ["banana pick"],
  );
  assert.deepEqual(errors, []);
});

// Requirement "Disposal of a body".
test("closing a panel and releasing the page leave no effect behind", async (t) => {
  const errors = captureErrors(t);
  const before = liveEffects();
  const main = h("main", {}, comment('ts% b.5 [[0,"b",false],[1,"i","7"]]'), comment("/ts%"));
  const doc = makeDocument(main);
  parsing(doc);
  const owner = start(doc, table);
  const closed = liveEffects();
  owner.signals.get("0").set(true);
  await settle();
  assert.equal(main.childNodes[1].textContent, "7");
  assert.equal(liveEffects(), closed + 1, "the panel's text binding");
  owner.signals.get("1").set(8n);
  await settle();
  assert.equal(main.childNodes[1].textContent, "8");
  owner.signals.get("0").set(false);
  await settle();
  assert.equal(liveEffects(), closed);
  owner.dispose();
  assert.equal(liveEffects(), before);
  assert.deepEqual(errors, []);
});

test("in development, a block the browser renders differently from the server is reported once", (t) => {
  const errors = captureErrors(t);
  const ul = h("ul", {}, comment('ts% b.0 [["apple"],[1,"t",""],[2,"t",""]]'), h("li", { "data-templstack-key": "apple" }, "APPLE ", h("button", {}, "pick")), comment("/ts%"));
  const doc = makeDocument(ul);
  parsing(doc);
  start(doc, table, { dev: true });
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /block b\.0: the browser renders it differently from the server: "APPLE/);
});

// The rows' comments are the block's own markup: a block check that left
// them out would miss a block whose rows the server wrote without them.
test("in development, a block whose server markup lacks its rows' comments is reported", (t) => {
  const errors = captureErrors(t);
  const ul = h("ul", {}, comment('ts% b.13 [["a"]]'), h("li", { "data-templstack-key": "a" }, "a"), comment("/ts%"));
  const doc = makeDocument(ul);
  parsing(doc);
  start(doc, table, { dev: true });
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /block b\.13: the browser renders it differently from the server: .* "!--ts%r /);
});

test("in development, a block the browser renders as the server did reports nothing", (t) => {
  const p = page(t, { dev: true });
  assert.deepEqual(p.errors, []);
});

test("a bound field and an effect made in the browser work through their live payloads", async (t) => {
  const errors = captureErrors(t);
  const main = h("main", {}, comment('ts% b.7 [[0,"b",false],[1,"t","a"],[2,"t",""]]'), comment("/ts%"));
  const doc = makeDocument(main);
  parsing(doc);
  const owner = start(doc, table);
  const before = liveEffects();
  owner.signals.get("0").set(true);
  await settle();
  const input = main.childNodes[1];
  assert.equal(input.value, "a");
  input.value = "typed";
  input.dispatch("input");
  await settle();
  assert.equal(owner.signals.get("1").get(), "typed");
  assert.equal(owner.signals.get("2").get(), "typed", "the effect ran on the change");
  owner.signals.get("0").set(false);
  await settle();
  assert.equal(liveEffects(), before);
  assert.deepEqual(errors, []);
});

// Requirement "Same markup on both sides": the escaping of hostile and
// malformed text (the coherence suite compares the rest with the server).
test("escaping keeps a lone surrogate and escapes what templ escapes", () => {
  assert.equal(esc(`\uD800"><script>'&`), "\uD800&#34;&gt;&lt;script&gt;&#39;&amp;");
  assert.equal(url("javascript:alert(1)"), "about:invalid#TemplFailedSanitizationURL");
  assert.equal(url("httpſ://x"), "httpſ://x");
  assert.equal(url("/a:b"), "/a:b");
  assert.equal(float(1234567), "1.234567e+06");
  assert.equal(float(-0), "-0");
});

// Finding: state in a component called from a row is kept by the row's key.
test("state in a component a row calls is kept with its row when the rows reverse", async (t) => {
  const errors = captureErrors(t);
  const item = (id, n, value) => h("li", { id: `row-${id}` }, comment(`ts$ b.2 [[${n},"i","${value}"]]`), value, comment("/ts$"), h("button", { "data-ts-b.4": `e click [[${n},"i","${value}"]]` }, "+"));
  const ul = h("ul", {}, comment('ts% b.12 [[0,"[t]",["a","b","c"]]]'), item("a", 1, "0"), item("b", 2, "0"), item("c", 3, "0"), comment("/ts% [1,2,3]"));
  const doc = makeDocument(ul);
  parsing(doc);
  const owner = start(doc, table);
  const shown = () => ul.childNodes.filter((n) => n.nodeType === 1).map((li) => `${li.getAttribute("id")}=${li.textContent}`).join(",");
  const press = (id) => ul.childNodes.find((n) => n.nodeType === 1 && n.getAttribute("id") === id).childNodes.at(-1).dispatch("click");
  press("row-b");
  press("row-b");
  press("row-c");
  await settle();
  owner.signals.get("0").set(["c", "b", "a"]);
  await settle();
  assert.equal(shown(), "row-c=1+,row-b=2+,row-a=0+");
  assert.deepEqual(errors, []);
});

// A block whose region is in SVG or MathML markup: the browser would parse
// its markup again as HTML, so it is bound as it is and not rendered again.
test("a block inside svg is bound as it is, reported, and never rendered again", async (t) => {
  const errors = captureErrors(t);
  const g = svg("g", {}, comment('ts% b.5 [[0,"b",true],[1,"i","7"]]'), svg("text", {}, "7"), comment("/ts%"));
  const doc = makeDocument(svg("svg", {}, g));
  const parses = parsing(doc);
  const owner = start(doc, table);
  owner.signals.get("0").set(false);
  await settle();
  assert.equal(parses(), 0);
  assert.equal(g.childNodes[1].localName, "text");
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /block b\.5 is inside svg markup; it is not rendered again/);
});

test("in development, an element of another namespace than the browser's is a difference", (t) => {
  const errors = captureErrors(t);
  const main = h("main", {}, comment('ts% b.5 [[0,"b",true],[1,"i","7"]]'), svg("section", {}, comment('ts$ b.2 [[1,"i","7"]]'), "7", comment("/ts$")), comment("/ts%"));
  const doc = makeDocument(main);
  parsing(doc);
  start(doc, table, { dev: true });
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][0]), /block b\.5: the browser renders it differently from the server/);
});

// A foreignObject's children are HTML: a block directly in one renders again.
test("a block directly in a foreignObject renders again", async (t) => {
  const errors = captureErrors(t);
  const fo = svg("foreignObject", {}, comment('ts% b.5 [[0,"b",false],[1,"i","7"]]'), comment("/ts%"));
  const doc = makeDocument(svg("svg", {}, fo));
  const parses = parsing(doc);
  const owner = start(doc, table);
  owner.signals.get("0").set(true);
  await settle();
  assert.equal(parses(), 1);
  assert.equal(fo.childNodes[1].localName, "section");
  assert.deepEqual(errors, []);
});
