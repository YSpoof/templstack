// Blocks whose elements carry Keep (docs/reactivity.md, "What a block keeps
// when it renders again"): the block functions are written by hand in the
// form the generator writes (internal/templgen/blockrows.go), the server's
// markup beside each, and a page that binds both. Signal 1 is the rows, 2 a
// label, 3 a flag.
import { captureErrors, start } from "./testStart.mjs";
import { comment, h, makeDocument, testToken } from "./fakeDom.mjs";
import { parsing } from "./blockFake.mjs";

export const rowType = "{ID:t,Text:t,Cls:t}";
const anchor = () => comment(`ts%r ${testToken} `);
const anchorEnd = () => comment(`/ts%r ${testToken}`);

/**
 * rowsOf returns n rows r0, r1, ...: text "row i", class "row".
 */
export const rowsOf = (n) => Array.from({ length: n }, (_, i) => ({ ID: `r${i}`, Text: `row ${i}`, Cls: "row" }));

/**
 * rowTag writes a row's <li>: its key (data-templstack-key, or id, or none),
 * its class, and Keep's attribute with names (null: no Keep).
 */
const rowTag = (b, r, { key, names, id }) => {
  const identity = { key: ` data-templstack-key="${b.esc(r.ID)}"`, id: ` id="${b.esc(id ?? r.ID)}"`, none: "" }[key];
  return `<li${identity} class="${b.esc(r.Cls)}"${names === null ? "" : b.keep(names)}>${b.esc(r.Text)}</li>`;
};

/**
 * list appends the rows' list to o, the markup so far, each row keyed by
 * position when byPosition (a for loop without a key), else by its ID. Rows
 * record their offsets in the whole markup, so o is the block's.
 */
const list = (b, o, rows, shape, byPosition = false) => {
  o += b.list();
  for (const [i, r] of rows.entries()) {
    b.row(o.length, byPosition ? String(i) : r.ID);
    o += rowTag(b, r, byPosition ? { ...shape, id: String(i) } : shape);
    b.rowEnd(o.length);
  }
  return o + b.listEnd();
};

/**
 * rowsBlock is a block function of rows <li> in a <ul>, and, when the flag is
 * set, a second list <ol> after it.
 */
const rowsBlock = (shape, byPosition = false) => (rows, label, flag) => (b) => {
  let o = list(b, "<ul>", rows.get(), shape, byPosition) + "</ul>";
  if (flag.get()) o = list(b, `${o}<ol>`, [{ ID: "x", Text: "extra", Cls: "row" }], { key: "key", names: null }) + "</ol>";
  return o;
};

export const keepNames = "class data-progress";
const listed = { key: "key", names: keepNames };

/**
 * blocks maps a block's ref to its function (fn) and to its server's markup
 * for the values: server(rows, label, flag, text) is the nodes the server
 * wrote between the comments.
 */
const li = (r, { key, names }, i) => {
  const attrs = {};
  if (key === "key") attrs["data-templstack-key"] = r.ID;
  if (key === "id") attrs.id = String(i);
  attrs.class = r.Cls;
  if (names !== null) attrs["data-templstack-keep"] = names;
  return h("li", attrs, r.Text);
};
const ul = (rows, shape, text) => h("ul", {}, anchor(), ...rows.map((r, i) => li({ ...r, Text: text ?? r.Text }, shape, i)), anchorEnd());
const rowsServer = (shape) => (rows, label, flag, text) => [ul(rows, shape, text)];
const plain = { key: "key", names: null };

export const blocks = {
  // c.0: Keep("class", "data-progress") on keyed rows.
  "c.0": { fn: rowsBlock(listed), server: rowsServer(listed) },
  // c.1: Keep() on keyed rows.
  "c.1": { fn: rowsBlock({ key: "key", names: "" }), server: rowsServer({ key: "key", names: "" }) },
  // c.2: Keep("class", "data-progress") on rows with an id, the row's position
  // (a for loop without a key: the id must equal the row's key).
  "c.2": { fn: rowsBlock({ key: "id", names: keepNames }, true), server: rowsServer({ key: "id", names: keepNames }) },
  // c.3: Keep("class") on rows without a key or an id.
  "c.3": { fn: rowsBlock({ key: "none", names: "class" }), server: rowsServer({ key: "none", names: "class" }) },
  // c.4: Keep() on a container whose content shows the label, then the label.
  "c.4": {
    fn: (rows, label) => (b) => `<div id="box"${b.keep("")}><p>${b.esc(label.get())}</p></div><span>${b.esc(label.get())}</span>`,
    server: (rows, label) => [h("div", { id: "box", "data-templstack-keep": "" }, h("p", {}, label)), h("span", {}, label)],
  },
  // c.5: an if: a panel with Keep("class") when the flag is set.
  "c.5": {
    fn: (rows, label, flag) => (b) => `${flag.get() ? `<div id="panel" class="panel"${b.keep("class")}>${b.esc(label.get())}</div>` : ""}<p>${b.esc(label.get())}</p>`,
    server: (rows, label, flag) => [...(flag ? [h("div", { id: "panel", class: "panel", "data-templstack-keep": "class" }, label)] : []), h("p", {}, label)],
  },
  // c.6: keyed rows without Keep, the control.
  "c.6": { fn: rowsBlock(plain), server: rowsServer(plain) },
};

const table = { c: Object.values(blocks).map(({ fn }) => [fn, [`s[${rowType}]`, "st", "sb"]]) };

/**
 * keepPage binds the server's markup of block ref for the values, in
 * development mode, and returns the page: the block's elements, the signals,
 * the errors reported. options.text makes the server's rows say another text
 * than the browser renders.
 */
export const keepPage = (t, ref, { rows = rowsOf(3), label = "L", flag = false, text } = {}) => {
  const errors = captureErrors(t);
  const index = Object.keys(blocks).indexOf(ref);
  const payload = `[[1,"[${rowType}]",${JSON.stringify(rows)}],[2,"t",${JSON.stringify(label)}],[3,"b",${flag}]]`;
  const root = h("div", {}, comment(`ts% c.${index} ${payload}`), ...blocks[ref].server(rows, label, flag, text), comment("/ts%"));
  const doc = makeDocument(root);
  const parses = parsing(doc);
  const owner = start(doc, table, { dev: true });
  const signal = (id) => owner.signals.get(String(id));
  const elements = (node) => node.childNodes.filter((n) => n.nodeType === 1);
  return { root, errors, parses, rows: signal(1), label: signal(2), flag: signal(3), elements, lis: () => elements(elements(root)[0]) };
};

/**
 * play marks li as a script of the application would: a class, a progress
 * attribute, and an inline style and another attribute, which Keep does not
 * list.
 */
export const play = (li) => {
  li.setAttribute("class", `${li.getAttribute("class")} playing`);
  li.setAttribute("data-progress", "42");
  li.setAttribute("style", "color: red");
  li.setAttribute("data-other", "x");
};

/**
 * marks reads what play wrote on li.
 */
export const marks = (li) => ({ playing: li.getAttribute("class")?.includes("playing") ?? false, progress: li.getAttribute("data-progress"), style: li.getAttribute("style"), other: li.getAttribute("data-other") });
