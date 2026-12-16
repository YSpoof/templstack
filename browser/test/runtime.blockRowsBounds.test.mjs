// The bounds of lists of rows (block-rows-bounds): where a list's rows are
// parsed, which lists the walk can reach, and what the record of the
// server's markup may assume. The block functions below are written by hand
// in the form the generator writes (internal/templgen/blockrows.go).
import "./fakeForeign.mjs";
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, start } from "./testStart.mjs";
import { Document, Element, Text, comment, h, makeDocument, svgNamespace, testToken, withWindow } from "./fakeDom.mjs";
import { parseFake, parsing } from "./blockFake.mjs";
import { counting } from "./blockRowsFake.mjs";

const mathNamespace = "http://www.w3.org/1998/Math/MathML";
const anchor = () => comment(`ts%r ${testToken} `);
const anchorEnd = () => comment(`/ts%r ${testToken}`);
const elementsOf = (node) => node.childNodes.filter((n) => n.nodeType === 1);

/**
 * foreignRows writes <OUTER><!--list-->ROW...<!--/list--></OUTER>, one
 * unkeyed ROW per int of xs, its text the int.
 */
const foreignRows = (outer, row) => (xs) => (b) => {
  let o = `<${outer}>${b.list()}`;
  for (const [i, x] of xs.get().entries()) {
    b.row(o.length, String(i));
    o += `<${row}>${x}</${row}>`;
    b.rowEnd(o.length);
  }
  return `${o}${b.listEnd()}</${outer}>`;
};

const table = {
  c: [
    [foreignRows("svg", "text"), ["s[i]"]],
    [foreignRows("math", "mi"), ["s[i]"]],
  ],
};

// Finding 1: a list's rows are parsed in the context of the list's parent,
// and a row of another namespace than the one it replaces is no row.
for (const [ref, outer, row, namespace] of [
  ["c.0", "svg", "text", svgNamespace],
  ["c.1", "math", "mi", mathNamespace],
]) {
  test(`rows in ${outer} inside an HTML block keep the ${outer} namespace when one is edited or added`, async (t) => {
    const errors = captureErrors(t);
    const el = (name, ...children) => {
      const node = new Element(name, namespace);
      for (const child of children) node.appendChild(typeof child === "string" ? new Text(child) : child);
      return node;
    };
    const holder = el(outer, anchor(), el(row, "1"), el(row, "2"), anchorEnd());
    const div = h("div", {}, comment(`ts% ${ref} [[1,"[i]",["1","2"]]]`), holder, comment("/ts%"));
    const doc = makeDocument(div);
    parsing(doc);
    const owner = start(doc, table);
    const xs = owner.signals.get("1");
    for (const next of [[1n, 5n], [1n, 5n, 7n]]) {
      xs.set(next);
      await settle();
      const rows = elementsOf(elementsOf(div)[0]);
      assert.deepEqual(
        rows.map((r) => [r.localName, r.namespaceURI, r.textContent]),
        next.map((x) => [row, namespace, String(x)]),
      );
    }
    assert.deepEqual(errors, []);
  });
}

test("a row parsed into another namespace than the row it replaces sends the block down the whole path", async (t) => {
  const errors = captureErrors(t);
  const holder = new Element("svg", svgNamespace);
  for (const node of [anchor(), new Element("text", svgNamespace), anchorEnd()]) holder.appendChild(node);
  holder.childNodes[1].appendChild(new Text("1"));
  const div = h("div", {}, comment('ts% c.0 [[1,"[i]",["1"]]]'), holder, comment("/ts%"));
  const doc = makeDocument(div);
  let parses = 0;
  // A parser that ignores the context: rows come out as HTML elements.
  doc.fragments = {
    get: (html) => () => {
      parses++;
      return parseFake(html);
    },
  };
  const owner = start(doc, table);
  owner.signals.get("1").set([2n]);
  await settle();
  assert.equal(parses, 2, "the row's parse, refused, then the whole region's");
  const [row] = elementsOf(elementsOf(div)[0]);
  assert.deepEqual([row.namespaceURI, row.textContent], [svgNamespace, "2"]);
  assert.deepEqual(errors, []);
});

/**
 * keptLists writes <div KEEP>LIST A</div><ul>LIST B</ul> when kept, else
 * only the second list; each row's button picks its text (c.3).
 */
const keptLists = (both) => (xs, picked) => (b) => {
  let o = "";
  const list = (prefix) => {
    o += b.list();
    for (const x of xs.get()) {
      b.row(o.length, `${prefix}${x}`);
      o += `<li id="${prefix}${b.esc(x)}"><button${b.on("e", "click", "c.3", [picked, prefix + x])}>p</button></li>`;
      b.rowEnd(o.length);
    }
    o += b.listEnd();
  };
  o += `<div id="kept"${b.keep("")}>`;
  list("a");
  o += "</div>";
  if (both) {
    o += "<ul>";
    list("b");
    o += "</ul>";
  }
  return o;
};
table.c.push([keptLists(true), ["s[t]", "st"]], [(picked, v) => () => picked.set(v), ["st", "t"]], [keptLists(false), ["s[t]", "st"]]);

/**
 * keptPage binds the server's markup of block ref with rows x and y.
 */
const keptPage = (t, ref, both) => {
  const errors = captureErrors(t);
  const row = (prefix, x) => h("li", { id: prefix + x }, h("button", { "data-ts-c.3": `e click [[2,"t",""],"${prefix}${x}"]` }, "p"));
  const rows = (prefix) => [anchor(), row(prefix, "x"), row(prefix, "y"), anchorEnd()];
  const kept = h("div", { id: "kept", "data-templstack-keep": "" }, ...rows("a"));
  const main = h("main", {}, comment(`ts% ${ref} [[1,"[t]",["x","y"]],[2,"t",""]]`), kept, ...(both ? [h("ul", {}, ...rows("b"))] : []), comment("/ts%"));
  const doc = makeDocument(main);
  parsing(doc);
  const owner = start(doc, table, { dev: true });
  return { errors, main, xs: owner.signals.get("1"), picked: owner.signals.get("2") };
};

// Finding 2: the walk does not enter an element kept whole, so a list in
// one would shift which live lists the lists after it bind.
test("a list inside Keep before another list: the other list's handlers act on its own rows after changes", async (t) => {
  const p = keptPage(t, "c.2", true);
  for (const next of [["x", "y", "z"], ["z", "x"]]) {
    p.xs.set(next);
    await settle();
    const lis = elementsOf(p.main.childNodes[2]);
    assert.deepEqual(
      lis.map((li) => li.getAttribute("id")),
      next.map((x) => `b${x}`),
    );
    for (const li of lis) {
      li.childNodes[0].dispatch("click");
      assert.equal(p.picked.get(), li.getAttribute("id"));
    }
  }
  assert.equal(p.errors.filter(([m]) => !/inside Keep/.test(String(m)) && !/not bound; it is kept/.test(String(m))).length, 0, String(p.errors));
});

test("a list inside Keep: reported once, and the block renders whole", async (t) => {
  const p = keptPage(t, "c.4", false);
  p.xs.set(["x", "y", "z"]);
  await settle();
  p.xs.set(["x"]);
  await settle();
  const reports = p.errors.filter(([m]) => /a loop's rows are not where its markup puts them/.test(String(m)));
  assert.equal(reports.length, 1);
  assert.match(String(reports[0][0]), /or inside Keep/);
  assert.deepEqual(
    elementsOf(p.main.childNodes[1]).map((li) => li.getAttribute("id")),
    ["ax", "ay"],
    "the kept element stays as it was",
  );
});

/**
 * scaled writes a row per text of xs, LABEL then f: unkeyed when keyed is
 * false, else keyed by the text.
 */
const scaled = (keyed) => (xs, f) => (b) => {
  let o = b.list();
  for (const [i, x] of xs.get().entries()) {
    b.row(o.length, keyed ? x : String(i));
    o += `<li${keyed ? ` data-templstack-key="${b.esc(x)}"` : ""}>${b.esc(x)}${b.float(f.get())}</li>`;
    b.rowEnd(o.length);
  }
  return o + b.listEnd();
};
table.c.push([scaled(false), ["s[t]", "sf"]], [scaled(true), ["s[t]", "sf"]]);

/**
 * scaledPage binds the server's rows of block ref after a range input bound
 * to f (signal 3) that rounds what it is given: 1.5, which the server
 * rendered, becomes 2 at bind; with no input when round is false. keys are
 * the server's row keys, or null.
 */
const scaledPage = (t, ref, texts, keys = null, options = {}, round = true) => {
  const errors = captureErrors(t);
  const input = h("input", { type: "range", "data-ts-model": '[[3,"f","1.5"]]' });
  let shown = "";
  Object.defineProperty(input, "value", { get: () => shown, set: (v) => (shown = String(Math.round(Number(v)))) });
  const lis = texts.map((text, i) => h("li", keys === null ? {} : { "data-templstack-key": keys[i] }, text));
  const ul = h("ul", {}, comment(`ts% ${ref} [[1,"[t]",["a","b"]],[3,"f","1.5"]]`), anchor(), ...lis, anchorEnd(), comment("/ts%"));
  const doc = makeDocument(h("main", {}, ...(round ? [input] : []), ul));
  parsing(doc);
  const owner = start(doc, table, options);
  return { errors, ul, xs: owner.signals.get("1"), f: owner.signals.get("3") };
};

const texts = (ul) => elementsOf(ul).map((li) => li.textContent);

// Finding 3: the record of the server's markup assumes the first run wrote
// what the server did.
test("a value set during the bind before the block's first run: the next change shows every row anew", async (t) => {
  const p = scaledPage(t, "c.5", ["a1.5", "b1.5"]);
  assert.equal(p.f.get(), 2);
  p.xs.set(["a", "b", "c"]);
  await settle();
  assert.deepEqual(texts(p.ul), ["a2", "b2", "c2"]);
  assert.deepEqual(p.errors, []);
});

test("server rows under other keys than the first run's are not taken for its rows", async (t) => {
  const p = scaledPage(t, "c.6", ["b1.5", "a1.5"], ["b", "a"], {}, false);
  p.xs.set(["a", "b", "c"]);
  await settle();
  assert.deepEqual(texts(p.ul), ["a1.5", "b1.5", "c1.5"]);
});

test("in development, server rows the first run renders otherwise are not taken for its rows", async (t) => {
  const p = scaledPage(t, "c.6", ["a1.5", "B1.5"], ["a", "b"], { dev: true }, false);
  p.xs.set(["a", "b", "c"]);
  await settle();
  assert.deepEqual(texts(p.ul), ["a1.5", "b1.5", "c1.5"]);
  assert.match(String(p.errors.find(([m]) => /renders it differently/.test(String(m)))?.[0]), /block c\.6/);
});

// Finding 4: a render whose keys repeat is shown whole and not recorded.
test("after a render with repeated keys, the next render with unique keys reports nothing", async (t) => {
  const p = scaledPage(t, "c.6", ["a1.5", "b1.5"], ["a", "b"], {}, false);
  p.xs.set(["a", "a"]);
  await settle();
  p.xs.set(["a", "b"]);
  await settle();
  assert.deepEqual(texts(p.ul), ["a1.5", "b1.5"]);
  assert.deepEqual(p.errors, []);
});

/**
 * counted writes a count of xs as text and as a reactive text (c.8) beside
 * a button (c.9), a title when flip is true, then xs as keyed rows.
 */
const counted = (xs, picked, flip) => (b) => {
  let o = `<p>${xs.get().length} items</p><p>${b.text("c.8", [xs])} left <button${b.on("e", "click", "c.9", [picked])}>x</button></p>`;
  if (flip.get()) o += "<h2>T</h2>";
  o += `<ul>${b.list()}`;
  for (const x of xs.get()) {
    b.row(o.length, x);
    o += `<li data-templstack-key="${b.esc(x)}"><button${b.on("e", "click", "c.3", [picked, x])}>p</button></li>`;
    b.rowEnd(o.length);
  }
  return `${o}${b.listEnd()}</ul>`;
};
table.c.push([counted, ["s[t]", "st", "sb"]], [(xs) => BigInt(xs.get().length), ["s[t]"]], [(picked) => () => picked.set("skeleton"), ["st"]]);

/**
 * countedPage binds block c.7 as the server rendered it with no rows, then
 * renders n rows.
 */
const countedPage = async (t, n) => {
  const errors = captureErrors(t);
  const ul = h("ul", {}, anchor(), anchorEnd());
  const left = h("p", {}, comment('ts$ c.8 [[1,"[t]",[]]]'), "0", comment("/ts$"), " left ", h("button", { "data-ts-c.9": 'e click [[2,"t",""]]' }, "x"));
  const main = h("main", {}, comment('ts% c.7 [[1,"[t]",[]],[2,"t",""],[3,"b",false]]'), h("p", {}, "0 items"), left, ul, comment("/ts%"));
  const doc = makeDocument(main);
  const parses = parsing(doc);
  const owner = start(doc, table);
  const xs = owner.signals.get("1");
  xs.set(Array.from({ length: n }, (_, i) => `r${i}`));
  await settle();
  return { errors, main, parses, xs, picked: owner.signals.get("2"), flip: owner.signals.get("3"), owner };
};

/**
 * countedCost makes change and returns what it cost: parses, listeners
 * added and removed.
 */
const countedCost = async (p, change) => {
  const parses = p.parses();
  const counted = counting();
  change();
  await settle();
  const { added, removed } = counted();
  return { parses: p.parses() - parses, added, removed };
};

/**
 * countedShows checks the counts, each row's handler and the skeleton's.
 */
const countedShows = (p) => {
  const n = p.xs.get().length;
  const [items, left, , ul] = elementsOf(p.main);
  assert.deepEqual([items.textContent, left.textContent], [`${n} items`, `${n} left x`]);
  const lis = elementsOf(ul ?? elementsOf(p.main).at(-1));
  assert.equal(lis.length, n);
  for (const li of [lis[0], lis.at(-1)].filter(Boolean)) {
    li.childNodes[0].dispatch("click");
    assert.equal(p.picked.get(), li.getAttribute("data-templstack-key"));
  }
  left.childNodes.at(-1).dispatch("click");
  assert.equal(p.picked.get(), "skeleton");
};

// Finding 5: a change of the markup outside the rows that keeps its shape
// shows it around the rows, which keep their fast path.
test("a count beside the rows: adding or removing a row costs the same for any number of rows", async (t) => {
  const costs = [];
  for (const n of [10, 100, 1000]) {
    const p = await countedPage(t, n);
    const add = await countedCost(p, () => p.xs.set([...p.xs.get(), "x"]));
    countedShows(p);
    const remove = await countedCost(p, () => p.xs.set(p.xs.get().slice(1)));
    countedShows(p);
    costs.push({ add, remove });
    assert.deepEqual(p.errors, []);
    p.owner.dispose();
  }
  for (const c of costs) assert.deepEqual(c, { add: { parses: 2, added: 2, removed: 1 }, remove: { parses: 1, added: 1, removed: 2 } });
});

test("a branch outside the rows that flips is shown around the rows, which stay", async (t) => {
  const p = await countedPage(t, 5);
  const c = await countedCost(p, () => p.flip.set(true));
  assert.deepEqual(c, { parses: 1, added: 1, removed: 1 });
  assert.equal(elementsOf(p.main)[2].localName, "h2");
  p.xs.set([...p.xs.get(), "x"]);
  await settle();
  assert.equal(elementsOf(elementsOf(p.main)[3]).length, 6);
  assert.deepEqual(p.errors, []);
});

/**
 * listIn writes xs as keyed rows in an <ol> when ordered is true, else in
 * a <ul>.
 */
const listIn = (xs, ordered) => (b) => {
  const tag = ordered.get() ? "ol" : "ul";
  let o = `<${tag}>${b.list()}`;
  for (const x of xs.get()) {
    b.row(o.length, x);
    o += `<li data-templstack-key="${b.esc(x)}">${b.esc(x)}</li>`;
    b.rowEnd(o.length);
  }
  return `${o}${b.listEnd()}</${tag}>`;
};
table.c.push([listIn, ["s[t]", "sb"]]);

test("a list whose parent becomes another element renders the block whole, with no report", async (t) => {
  const errors = captureErrors(t);
  const main = h("main", {}, comment('ts% c.10 [[1,"[t]",["a"]],[2,"b",false]]'), h("ul", {}, anchor(), h("li", { "data-templstack-key": "a" }, "a"), anchorEnd()), comment("/ts%"));
  const doc = makeDocument(main);
  const parses = parsing(doc);
  const owner = start(doc, table);
  owner.signals.get("2").set(true);
  await settle();
  assert.equal(parses(), 2, "the markup outside rows, then the whole region");
  const [ol] = elementsOf(main);
  assert.deepEqual([ol.localName, elementsOf(ol).map((li) => li.textContent)], ["ol", ["a"]]);
  owner.signals.get("1").set(["a", "b"]);
  await settle();
  assert.deepEqual(elementsOf(ol).map((li) => li.textContent), ["a", "b"]);
  assert.equal(parses(), 3);
  assert.deepEqual(errors, []);
});

// Finding 6: rows that capture one slice by value compare it once per
// render, not once per row.
const reads = { n: 0 };
const watched = (list) =>
  new Proxy([...list], {
    get(target, key, receiver) {
      if (typeof key === "string" && /^[0-9]+$/.test(key)) reads.n++;
      return Reflect.get(target, key, receiver);
    },
  });
table.c.push([
  (xs, tick, picked) => (b) => {
    tick.get();
    const all = watched(xs.get());
    let o = `<ul>${b.list()}`;
    for (const x of xs.get()) {
      b.row(o.length, x);
      o += `<li data-templstack-key="${b.esc(x)}"><button${b.on("e", "click", "c.12", [picked, all])}>p</button></li>`;
      b.rowEnd(o.length);
    }
    return `${o}${b.listEnd()}</ul>`;
  },
  ["s[t]", "si", "st"],
]);
table.c.push([(picked, all) => () => picked.set(all.join()), ["st", "[t]"]]);

test("rows capturing the same slice anew compare it once per render", async (t) => {
  const errors = captureErrors(t);
  const main = h("main", {}, comment('ts% c.11 [[1,"[t]",[]],[2,"i","0"],[3,"t",""]]'), h("ul", {}, anchor(), anchorEnd()), comment("/ts%"));
  const doc = makeDocument(main);
  const parses = parsing(doc);
  const owner = start(doc, table);
  const n = 200;
  owner.signals.get("1").set(Array.from({ length: n }, (_, i) => `r${i}`));
  await settle();
  const before = parses();
  reads.n = 0;
  owner.signals.get("2").set(1n);
  await settle();
  assert.equal(parses(), before, "no row changed");
  assert.ok(reads.n <= 2 * n, `${reads.n} element reads for ${n} rows`);
  assert.deepEqual(errors, []);
});

// Finding 8: the first walk reads the page's address once, however many
// rows hold a link.
table.c.push([
  (xs) => (b) => {
    let o = `<ul>${b.list()}`;
    for (const x of xs.get()) {
      b.row(o.length, x);
      o += `<li data-templstack-key="${b.esc(x)}"><a href="/${b.esc(x)}">${b.esc(x)}</a></li>`;
      b.rowEnd(o.length);
    }
    return `${o}${b.listEnd()}</ul>`;
  },
  ["s[t]"],
]);

test("the first walk of rows with links reads the page's address once", (t) => {
  const reads = [10, 100].map((n) => {
    const errors = captureErrors(t);
    const xs = Array.from({ length: n }, (_, i) => `r${i}`);
    const lis = xs.map((x) => h("li", { "data-templstack-key": x }, h("a", { href: `/${x}` }, x)));
    const main = h("main", {}, comment(`ts% c.13 [[1,"[t]",${JSON.stringify(xs)}]]`), h("ul", {}, anchor(), ...lis, anchorEnd()), comment("/ts%"));
    const doc = makeDocument(h("html", {}, h("body", {}, main)));
    withWindow(doc, "https://site.test/r1");
    let url = 0;
    class Counting extends Document {
      get URL() {
        url++;
        return super.URL;
      }
    }
    Object.setPrototypeOf(doc, Counting.prototype);
    parsing(doc);
    start(doc, table);
    assert.deepEqual(errors, []);
    return url;
  });
  assert.equal(reads[0], reads[1], `address reads for 10 and 100 rows: ${reads}`);
});
