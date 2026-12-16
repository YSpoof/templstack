// Lists of rows (block-rows-rebound-alone): the rows of a block's for loop,
// each bound under an owner of its own, rendered again one by one. The
// block functions below are written by hand in the form the generator
// writes (internal/templgen/blockrows.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { Element, comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parseFake, parsing } from "./blockFake.mjs";
import { liveEffects, signal } from "../reactive.js";
import { same } from "../blockRows.js";
import { counting } from "./blockRowsFake.mjs";
import { install, intersect } from "./fakeObservers.mjs";

const rowType = "{ID:t,Text:t,Rank:i,Note:t}";

/**
 * pick writes a row's button: click picks its ID (a.1), dblclick its rank,
 * which no row shows (a.2), contextmenu the whole row (a.3).
 */
const pick = (b, picked, row) => `<button${b.on("e", "click", "a.1", [picked, row.ID])}${b.on("e", "dblclick", "a.2", [picked, row.Rank])}${b.on("e", "contextmenu", "a.3", [picked, row])}>pick</button>`;

/**
 * keyedRows writes head(b, title), then keyed rows <li
 * data-templstack-key=ID>TEXT <button></li>.
 */
const keyedRows = (head) => (rows, picked, title) => (b) => {
  let o = head(b, title) + b.list();
  for (const row of rows.get()) {
    b.row(o.length, row.ID);
    o += `<li data-templstack-key="${b.esc(row.ID)}">${b.esc(row.Text)} ${pick(b, picked, row)}</li>`;
    b.rowEnd(o.length);
  }
  return o + b.listEnd();
};

/**
 * tableRows writes keyed table rows in a <table> without a <tbody>, after a
 * caption of their number with caption.
 */
const tableRows = (caption) => (rows, picked) => (b) => {
  let o = caption ? `<table><caption>${rows.get().length}</caption>` : "<table>";
  o += b.list();
  for (const row of rows.get()) {
    b.row(o.length, row.ID);
    o += `<tr id="${b.esc(row.ID)}"><td>${pick(b, picked, row)}</td></tr>`;
    b.rowEnd(o.length);
  }
  return `${o}${b.listEnd()}</table>`;
};

const table = {
  a: [
    // a.0: keyed rows <li data-templstack-key=ID>TEXT <button></li>.
    [keyedRows(() => ""), [`s[${rowType}]`, "st"]],
    [(picked, id) => () => picked.set(id), ["st", "t"]],
    [(picked, rank) => () => picked.set(`rank ${rank}`), ["st", "i"]],
    [(picked, row) => () => picked.set(`${row.ID} ${row.Text} ${row.Rank} ${row.Note}`), ["st", rowType]],
    // a.4: the same rows as table rows in a <table> without a <tbody>.
    [tableRows(false), [`s[${rowType}]`, "st"]],
    // a.5: keyed rows whose handler sets one of two signals, as useB says.
    [
      (rows, first, second, useB) => (b) => {
        let o = b.list();
        for (const row of rows.get()) {
          b.row(o.length, row.ID);
          o += `<li data-templstack-key="${b.esc(row.ID)}">${b.esc(row.Text)}<button${b.on("e", "click", "a.1", [useB.get() ? second : first, row.ID])}>p</button></li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      [`s[${rowType}]`, "st", "st", "sb"],
    ],
    // a.6: rows without a key, by position.
    [
      (rows, picked) => (b) => {
        let o = b.list();
        for (const [i, row] of rows.get().entries()) {
          b.row(o.length, String(i));
          o += `<li>${b.esc(row.Text)}<button${b.on("e", "click", "a.1", [picked, row.ID])}>p</button></li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      [`s[${rowType}]`, "st"],
    ],
    // a.7: keyed rows whose handler (a.8) captures the row's index.
    [
      (rows, picked) => (b) => {
        let o = b.list();
        for (const [i, row] of rows.get().entries()) {
          b.row(o.length, row.ID);
          o += `<li data-templstack-key="${b.esc(row.ID)}">${b.esc(row.Text)}<button${b.on("e", "click", "a.8", [picked, BigInt(i)])}>p</button></li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      [`s[${rowType}]`, "st"],
    ],
    [(picked, i) => () => picked.set(`at ${i}`), ["st", "i"]],
    // a.9: a title outside the rows, then the rows of a.0.
    [keyedRows((b, title) => `<h2>${b.esc(title.get())}</h2>`), [`s[${rowType}]`, "st", "st"]],
    // a.10: keyed rows each with its own state n, bound to an input and shown
    // (a.11), and a span that adds the row's ID to seen once visible (a.12).
    [
      (rows, seen) => (b) => {
        let o = b.list();
        for (const row of rows.get()) {
          b.row(o.length, row.ID);
          const n = b.state("t", "");
          o += `<li data-templstack-key="${b.esc(row.ID)}">${b.esc(row.Text)}<input${b.bind("value", n, null, "")}>${b.text("a.11", [n])}<span${b.on("t", "visible", "a.12", [seen, row.ID])}></span></li>`;
          b.rowEnd(o.length);
        }
        return o + b.listEnd();
      },
      [`s[${rowType}]`, "st"],
    ],
    [(n) => n.get(), ["st"]],
    [(seen, id) => () => seen.set(seen.get() + id), ["st", "t"]],
    // a.13: the rows of a.0 copied anew on every run, which also reads tick.
    [(rows, picked, tick) => (b) => (tick.get(), keyedRows(() => "")({ get: () => rows.get().map((r) => ({ ...r })) }, picked)(b)), [`s[${rowType}]`, "st", "si"]],
    // a.14: a.4 with a caption of the number of rows.
    [tableRows(true), [`s[${rowType}]`, "st"]],
  ],
};

const anchor = () => comment(`ts%r ${testToken} `);
const anchorEnd = () => comment(`/ts%r ${testToken}`);
const rowsOf = (n) => Array.from({ length: n }, (_, i) => ({ ID: `r${i}`, Text: `row ${i}`, Rank: BigInt(i), Note: "" }));
const encoded = (rows) => JSON.stringify(rows.map((r) => ({ ID: r.ID, Text: r.Text, Rank: String(r.Rank), Note: r.Note })));

/**
 * button is the server's markup of a row's button, picked being signal 2.
 */
const button = (r) =>
  h(
    "button",
    {
      "data-ts-a.1": `e click [[2,"t",""],"${r.ID}"]`,
      "data-ts-a.2": `e dblclick [[2,"t",""],"${r.Rank}"]`,
      "data-ts-a.3": `e contextmenu [[2,"t",""],${JSON.stringify({ ID: r.ID, Text: r.Text, Rank: String(r.Rank), Note: r.Note })}]`,
    },
    "pick",
  );

/**
 * page binds n keyed rows as the server rendered them in a <ul>: the rows
 * are signal 1, picked signal 2.
 */
const page = (t, n, options = {}) => {
  const errors = captureErrors(t);
  const server = rowsOf(n);
  const ul = h("ul", {}, comment(`ts% a.13 [[1,"[${rowType}]",${encoded(server)}],[2,"t",""],[3,"i","0"]]`), anchor(), ...server.map((r) => h("li", { "data-templstack-key": r.ID }, `${r.Text} `, button(r))), anchorEnd(), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, ul)));
  const parses = parsing(doc);
  const owner = start(doc, table, options);
  const signal = (id) => owner.signals.get(String(id));
  const lis = () => ul.childNodes.filter((node) => node.nodeType === 1);
  const press = (li, type = "click") => li.childNodes[1].dispatch(type);
  return { doc, ul, owner, errors, parses, rows: signal(1), picked: signal(2), tick: signal(3), lis, press, server };
};

// Requirement "Rows rendered again alone": a row's markers name its own
// live list, so its handlers act on its own row.
test("each row's handlers act on its own row, from the server's markup and from a render", async (t) => {
  const p = page(t, 3);
  assert.equal(p.parses(), 0);
  p.press(p.lis()[1]);
  assert.equal(p.picked.get(), "r1");
  p.rows.set(p.server.map((r) => (r.ID === "r1" ? { ...r, Text: "one" } : r)));
  await settle();
  assert.equal(p.lis()[1].textContent, "one pick");
  for (const [i, li] of p.lis().entries()) {
    p.press(li);
    assert.equal(p.picked.get(), `r${i}`);
    p.press(li, "dblclick");
    assert.equal(p.picked.get(), `rank ${i}`);
    p.press(li, "contextmenu");
    assert.equal(p.picked.get(), `r${i} ${i === 1 ? "one" : `row ${i}`} ${i} `);
  }
  assert.match(p.lis()[1].childNodes[1].getAttribute("data-ts-a.1"), / @0$/, "a row's payloads count from its start");
  assert.match(p.lis()[2].childNodes[1].getAttribute("data-ts-a.1"), /"r2"\]$/, "an unchanged row keeps the server's markup");
  assert.deepEqual(p.errors, []);
});

test("the comments of a list outside a block are inert", (t) => {
  const errors = captureErrors(t);
  const div = h("div", {}, anchor(), h("p", {}, button({ ID: "x", Text: "x", Rank: 0n, Note: "" })), anchorEnd());
  const owner = start(makeDocument(div), table, { dev: true });
  div.childNodes[1].childNodes[0].dispatch("click");
  assert.equal(owner.signals.get("2").get(), "x");
  assert.deepEqual(errors, []);
});

/**
 * tablePage binds rows of a.4 as the page's parser leaves them: the rows and
 * the end comment in the <tbody> the parser added.
 */
const tablePage = (t, n, parse = parseFake, ref = "a.4", caption = []) => {
  const errors = captureErrors(t);
  const server = rowsOf(n);
  const tr = (r) => h("tr", { id: r.ID }, h("td", {}, button(r)));
  const inner = n === 0 ? [anchor(), anchorEnd()] : [anchor(), h("tbody", {}, ...server.map(tr), anchorEnd())];
  const div = h("div", {}, comment(`ts% ${ref} [[1,"[${rowType}]",${encoded(server)}],[2,"t",""]]`), h("table", {}, ...caption, ...inner), comment("/ts%"));
  const doc = makeDocument(div);
  let parses = 0;
  doc.fragments = {
    get: (html) => () => {
      parses++;
      return parse(html);
    },
  };
  const owner = start(doc, table, { dev: true });
  const trs = () => div.childNodes[1].querySelectorAll("tr");
  return { errors, owner, trs, rows: owner.signals.get("1"), picked: owner.signals.get("2"), parses: () => parses };
};

/**
 * withTbody parses as the page's parser does in a <table>: from the first
 * <tr> on, the nodes go into a <tbody> it adds.
 */
const withTbody = (html) => {
  const nodes = parseFake(html);
  for (const node of nodes) {
    for (const table of node.nodeType === 1 && node.localName === "table" ? [node] : []) {
      const children = [...table.childNodes];
      const first = children.findIndex((c) => c.nodeType === 1 && c.localName === "tr");
      if (first < 0) continue;
      const tbody = new Element("tbody");
      table.insertBefore(tbody, children[first]);
      for (const child of children.slice(first)) tbody.appendChild(child);
    }
  }
  return nodes;
};

// The parser moved the rows: the block renders whole, its rows not split.
test("rows the page's parser moved: reported once, then the block renders whole and each row acts on its own row", async (t) => {
  const p = tablePage(t, 3, withTbody);
  const checked = p.parses(); // the development check's
  assert.equal(p.errors.length, 1);
  assert.match(String(p.errors[0][0]), /block a\.4: a loop's rows are not where its markup puts them \(a <tr> needs a <tbody>\) or inside Keep; the block renders whole/);
  for (const rows of [rowsOf(2), rowsOf(4)]) {
    p.rows.set(rows);
    await settle();
    assert.equal(p.trs().length, rows.length);
    for (const [i, tr] of p.trs().entries()) {
      tr.childNodes[0].childNodes[0].dispatch("dblclick");
      assert.equal(p.picked.get(), `rank ${i}`);
    }
  }
  assert.equal(p.parses() - checked, 2, "one parse per render");
  assert.equal(p.errors.length, 1);
});

test("rows a render's parse would move: the render is made again flat before anything is bound", async (t) => {
  const p = tablePage(t, 0, withTbody, "a.14", [h("caption", {}, "0")]);
  const checked = p.parses(); // the development check's
  assert.deepEqual(p.errors, []);
  p.rows.set(rowsOf(3));
  await settle();
  assert.equal(p.errors.length, 1);
  assert.match(String(p.errors[0][0]), /a loop's rows are not where its markup puts them/);
  assert.equal(p.trs().length, 3);
  for (const [i, tr] of p.trs().entries()) {
    tr.childNodes[0].childNodes[0].dispatch("contextmenu");
    assert.equal(p.picked.get(), `r${i} row ${i} ${i} `);
    assert.match(tr.childNodes[0].childNodes[0].getAttribute("data-ts-a.1"), new RegExp(` @${3 * i}$`), "flat: the payloads name the block's list");
  }
  p.rows.set(rowsOf(1));
  await settle();
  assert.equal(p.parses() - checked, 3, "the moved render parsed twice, then once");
  assert.equal(p.errors.length, 1);
});

// Finding 7: a <table> without a <tbody>, empty on the server: rows added
// go where the page's parser puts them, a <tbody>, render after render.
test("<tr> rows added to an empty <table> stand in a <tbody>, as a whole render puts them", async (t) => {
  const p = tablePage(t, 0, withTbody);
  for (const n of [2, 3]) {
    p.rows.set(rowsOf(n));
    await settle();
    assert.equal(p.trs().length, n);
    assert.ok(p.trs().every((tr) => tr.parentNode.localName === "tbody"));
  }
});

// Requirement "Disposal of a body".
test("rows under owners of their own leave no effect when the page is released", async (t) => {
  const before = liveEffects();
  const p = page(t, 4);
  p.rows.set(rowsOf(2));
  await settle();
  p.rows.set(rowsOf(5));
  await settle();
  p.owner.dispose();
  assert.equal(liveEffects(), before);
  assert.deepEqual(p.errors, []);
});

// Requirement "Rows rendered again alone": what one change costs, counted
// at three sizes. Parses, listeners added and removed, attribute reads (the
// morph's and the walk's visits) and moves must not grow with the rows; the
// function still runs over every row.
const sizes = [10, 100, 1000];

/**
 * cost renders p's rows as change(rows) gives them and returns the counts.
 */
const cost = async (p, change) => {
  const parses = p.parses();
  const counted = counting();
  p.rows.set(change(p.rows.get()));
  await settle();
  return { parses: p.parses() - parses, ...counted() };
};

/**
 * costs returns cost at each size, after checking each row's handlers.
 */
const costs = async (t, change, check = () => {}) => {
  const out = [];
  for (const n of sizes) {
    const p = page(t, n);
    out.push(await cost(p, change));
    check(p, n);
    assert.deepEqual(p.errors, []);
    p.owner.dispose();
  }
  return out;
};

/**
 * handlersOwn checks that each row's three handlers act on its row as the
 * rows signal holds it.
 */
const handlersOwn = (p) => {
  const rows = p.rows.get();
  assert.deepEqual(
    p.lis().map((li) => li.getAttribute("data-templstack-key")),
    rows.map((r) => r.ID),
  );
  for (const [i, li] of p.lis().entries()) {
    const r = rows[i];
    p.press(li);
    assert.equal(p.picked.get(), r.ID);
    p.press(li, "dblclick");
    assert.equal(p.picked.get(), `rank ${r.Rank}`);
    p.press(li, "contextmenu");
    assert.equal(p.picked.get(), `${r.ID} ${r.Text} ${r.Rank} ${r.Note}`);
  }
};

const each = (n, k) => Array.from({ length: n }, () => k);
const constant = (out, want) => assert.deepEqual(out, each(sizes.length, want));

test("equal rows in a new slice: nothing is parsed, bound or disposed", async (t) => {
  const out = [];
  for (const n of sizes) {
    const p = page(t, n);
    const parses = p.parses();
    const counted = counting();
    p.tick.set(1n);
    await settle();
    out.push({ parses: p.parses() - parses, ...counted() });
    handlersOwn(p);
    p.owner.dispose();
  }
  constant(out, { parses: 0, added: 0, removed: 0, attributes: 0, moves: 0 });
});

test("one row's text changes: that row alone is parsed, morphed and bound", async (t) => {
  const out = await costs(t, (rows) => rows.with(5, { ...rows[5], Text: "five" }), handlersOwn);
  constant(out.map(({ attributes, ...rest }) => rest), { parses: 1, added: 3, removed: 3, moves: 0 });
  assert.equal(new Set(out.map((c) => c.attributes)).size, 1, "attribute reads do not grow with the rows");
});

test("a captured value no row shows changes: the row is bound again and acts on it", async (t) => {
  constant(await costs(t, (rows) => rows.with(5, { ...rows[5], Rank: 50n }), handlersOwn).then((out) => out.map(({ attributes, ...rest }) => rest)), { parses: 1, added: 3, removed: 3, moves: 0 });
});

test("a field of a captured struct changes, the others not: the row is bound again", async (t) => {
  constant(await costs(t, (rows) => rows.with(5, { ...rows[5], Note: "noted" }), handlersOwn).then((out) => out.map(({ attributes, ...rest }) => rest)), { parses: 1, added: 3, removed: 3, moves: 0 });
});

test("a row added at the start, in the middle, at the end: that row alone is parsed and bound", async (t) => {
  const extra = { ID: "x", Text: "extra", Rank: 99n, Note: "" };
  for (const at of [0, 3, "end"]) {
    const out = await costs(t, (rows) => rows.toSpliced(at === "end" ? rows.length : at, 0, extra), handlersOwn);
    constant(out.map(({ attributes, ...rest }) => rest), { parses: 1, added: 3, removed: 0, moves: 0 });
  }
});

test("a row removed: it is disposed, nothing is parsed or bound", async (t) => {
  constant(await costs(t, (rows) => rows.toSpliced(3, 1), handlersOwn), { parses: 0, added: 0, removed: 3, attributes: 0, moves: 0 });
});

test("a filter keeps half: the others are disposed, nothing is parsed or bound", async (t) => {
  const out = await costs(t, (rows) => rows.filter((_, i) => i % 2 === 0), handlersOwn);
  assert.deepEqual(
    out.map((c) => c.removed),
    sizes.map((n) => 3 * (n / 2)),
  );
  constant(out.map(({ removed, ...rest }) => rest), { parses: 0, added: 0, attributes: 0, moves: 0 });
});

test("keyed rows reversed: moved, with their elements and bindings", async (t) => {
  for (const n of sizes) {
    const p = page(t, n);
    const before = new Map(p.lis().map((li) => [li.getAttribute("data-templstack-key"), li]));
    const c = await cost(p, (rows) => rows.toReversed());
    assert.deepEqual(c, { parses: 0, added: 0, removed: 0, attributes: 0, moves: n - 1 });
    assert.ok(p.lis().every((li) => before.get(li.getAttribute("data-templstack-key")) === li), "the same elements");
    handlersOwn(p);
    p.owner.dispose();
  }
});

/**
 * emptyPage binds the block ref as the server rendered it with no rows:
 * captures is the payload after the rows, signal 1; before, the nodes
 * before the list.
 */
const emptyPage = (t, ref, captures, before = [], options = {}) => {
  const errors = captureErrors(t);
  const ul = h("ul", {}, comment(`ts% ${ref} [[1,"[${rowType}]",[]],${captures}]`), ...before, anchor(), anchorEnd(), comment("/ts%"));
  const doc = makeDocument(h("html", {}, h("body", {}, ul)));
  const parses = parsing(doc);
  const owner = start(doc, table, options);
  const signal = (id) => owner.signals.get(String(id));
  const lis = () => ul.childNodes.filter((node) => node.nodeType === 1 && node.localName === "li");
  return { doc, ul, owner, errors, parses, rows: signal(1), signal, lis, press: (li) => li.childNodes[1].dispatch("click") };
};

test("a captured signal replaced by another: every row is bound again and sets the new one", async (t) => {
  const p = emptyPage(t, "a.5", '[2,"t",""],[3,"t",""],[4,"b",false]');
  p.rows.set(rowsOf(4));
  await settle();
  const counted = counting();
  p.signal(4).set(true);
  await settle();
  assert.deepEqual({ ...counted(), attributes: 0 }, { added: 4, removed: 4, attributes: 0, moves: 0 });
  p.press(p.lis()[2]);
  assert.equal(p.signal(3).get(), "r2");
  assert.equal(p.signal(2).get(), "");
  assert.deepEqual(p.errors, []);
});

test("rows without a key: the first removed, every later row is morphed and bound again in its place", async (t) => {
  const p = emptyPage(t, "a.6", '[2,"t",""]');
  p.rows.set(rowsOf(5));
  await settle();
  const elements = p.lis();
  const c = await cost(p, (rows) => rows.slice(1));
  assert.deepEqual(c.parses, 1);
  assert.deepEqual([c.added, c.removed, c.moves], [4, 5, 0]);
  assert.deepEqual(p.lis(), elements.slice(0, 4), "the elements stay in their places");
  for (const [i, li] of p.lis().entries()) {
    p.press(li);
    assert.equal(p.signal(2).get(), `r${i + 1}`);
  }
  assert.deepEqual(p.errors, []);
});

test("a keyed row that moved and captures its index is bound again; one that kept its index is not", async (t) => {
  const p = emptyPage(t, "a.7", '[2,"t",""]');
  p.rows.set(rowsOf(5));
  await settle();
  const c = await cost(p, (rows) => rows.toReversed());
  assert.deepEqual([c.parses, c.added, c.removed], [1, 4, 4], "all but the middle row");
  for (const [i, li] of p.lis().entries()) {
    p.press(li);
    assert.equal(p.signal(2).get(), `at ${i}`);
  }
  assert.deepEqual(p.errors, []);
});

test("keys that repeat: the block renders whole, as before", async (t) => {
  const p = page(t, 6, { dev: true });
  const c = await cost(p, (rows) => [...rows, { ...rows[0] }]);
  assert.deepEqual([c.parses, c.added], [1, 21], "one parse of the whole region, every row bound");
  assert.match(String(p.errors[0]?.[0]), /keys repeat/);
  assert.equal(p.lis().length, 7);
});

test("markup outside the rows changes: it alone is parsed, the rows keep their bindings", async (t) => {
  const p = emptyPage(t, "a.9", '[2,"t",""],[3,"t","T"]', [h("h2", {}, "T")]);
  p.rows.set(rowsOf(4));
  await settle();
  const counted = counting();
  const parses = p.parses();
  p.signal(3).set("U");
  await settle();
  assert.equal(p.parses() - parses, 1);
  assert.equal(counted().added, 0, "no row bound again");
  assert.equal(p.ul.childNodes[1].textContent, "U");
  assert.deepEqual(p.errors, []);
});

test("a row update that fails is reported, and the whole region is rendered again", async (t) => {
  const p = page(t, 4);
  p.ul.removeChild(p.lis()[2]);
  p.rows.set(p.rows.get().with(2, { ...p.rows.get()[2], Text: "two" }));
  await settle();
  assert.match(String(p.errors[0]?.[0]), /block a\.13 could not be updated in place; its content is replaced/);
  assert.equal(p.errors.length, 1);
  assert.deepEqual(
    p.lis().map((li) => li.textContent),
    ["row 0 pick", "row 1 pick", "two pick", "row 3 pick"],
  );
  handlersOwn(p);
  p.rows.set(p.rows.get().with(0, { ...p.rows.get()[0], Text: "zero" }));
  await settle();
  assert.equal(p.errors.length, 1, "the record is made again");
  handlersOwn(p);
});

// Requirement "Disposal of a body": a row's owner ends with the row, kept
// and moved rows keep everything.
test("a removed row's effects end; a kept or moved row keeps its element, typed value, focus, state and trigger", async (t) => {
  install(t);
  const made = [];
  const Observer = globalThis.IntersectionObserver;
  globalThis.IntersectionObserver = class extends Observer {
    constructor(...args) {
      super(...args);
      made.push(this);
    }
  };
  const before = liveEffects();
  const p = emptyPage(t, "a.10", '[2,"t",""]');
  const bound = liveEffects();
  p.rows.set(rowsOf(3));
  await settle();
  const perRow = (liveEffects() - bound) / 3;
  assert.ok(perRow >= 1);
  const [, b, c] = p.lis();
  const input = b.childNodes[1];
  input.value = "typed";
  input.dispatch("input");
  input.focus();
  await settle();
  assert.equal(b.textContent, "row 1typed");
  intersect(c.childNodes.at(-1), true);
  await settle();
  assert.equal(p.signal(2).get(), "r2");
  const watching = (el) => made.filter((o) => o.watched.has(el));
  const observers = watching(c.childNodes.at(-1));
  p.rows.set(p.rows.get().with(0, { ...p.rows.get()[0], Text: "zero" }).toReversed());
  await settle();
  assert.equal(p.lis()[1], b, "the same element");
  assert.equal(p.lis()[1].childNodes[1], input);
  assert.equal(input.value, "typed");
  assert.equal(p.doc.activeElement, input, "focus kept");
  assert.equal(b.textContent, "row 1typed", "its state, by key");
  // Row r1 writes its typed value into its markup, so it changed: morphed
  // and bound again. Row r2 did not: it was only moved.
  assert.equal(p.lis()[0], c);
  assert.deepEqual(watching(c.childNodes.at(-1)), observers, "the unchanged row's trigger keeps its observer");
  assert.equal(p.signal(2).get(), "r2", "and did not run again");
  p.rows.set(p.rows.get().filter((r) => r.ID !== "r2"));
  await settle();
  assert.equal(liveEffects(), bound + 2 * perRow, "the removed row's effects ended");
  p.owner.dispose();
  assert.equal(liveEffects(), before);
  assert.deepEqual(p.errors, []);
});

// "Unchanged" decides that a binding stays: data by value, behaviour by
// identity.
test("same: data by value, anything carrying a function by identity", () => {
  const s = signal(1);
  const fn = () => {};
  const view = { call: fn, pending: fn }; // a procedure's, a shard's, a form's object
  const yes = [
    [1n, 1n],
    ["a", "a"],
    [NaN, NaN],
    [s, s],
    [view, view],
    [Object.freeze([1n, { ID: "a" }]), [1n, { ID: "a" }]],
    [{ ID: "a", Tags: ["x"] }, { ID: "a", Tags: ["x"] }],
    [[s, "a"], [s, "a"]],
  ];
  const no = [
    [0, -0],
    [1n, 1],
    [s, signal(1)],
    [{ ...view }, view],
    [{ ID: "a", Rank: 1n }, { ID: "a", Rank: 2n }],
    [{ ID: "a" }, { ID: "a", Rank: 1n }],
    [{ ID: "a", Rank: undefined }, { ID: "a", Other: undefined }],
    [new Map([["a", 1]]), new Map([["a", 1]])],
    [[1n], [1n, 2n]],
    [[], {}],
  ];
  for (const [a, b] of yes) assert.ok(same(a, b), `${String(a)} and ${String(b)} are the same`);
  for (const [a, b] of no) assert.ok(!same(a, b) && !same(b, a), `${String(a)} and ${String(b)} differ`);
});
