// The matching rules of morph.js on the fake DOM. Element identity (===)
// proves that an element was kept.
import { test } from "node:test";
import assert from "node:assert/strict";
import { morph } from "../morph.js";
import { clearMark, setMark } from "../current.js";
import { Text, comment, h, makeDocument, moves, serialize, svg, useMoveBefore, xlinkNamespace } from "./fakeDom.mjs";

// page puts old children between two comments in a document and returns
// update(nodes), which morphs them into nodes, and the list of what is
// between the comments.
const page = (...old) => {
  const start = comment("start");
  const end = comment("end");
  const root = h("main", {}, start, ...old, end);
  const doc = makeDocument(root);
  const repeated = [];
  const update = (...nodes) => morph(root, start, end, nodes.flat(), { repeatedKey: (parent) => repeated.push(parent) });
  const content = () => root.childNodes.slice(1, -1);
  return { doc, root, update, content, repeated };
};

const html = (nodes) => nodes.map(serialize).join("");

// same asserts that actual holds the very nodes of expected, in order:
// deepEqual compares two elements by their public fields, not identity.
const same = (actual, expected, message = "not the same nodes") => {
  assert.equal(actual.length, expected.length, message);
  actual.forEach((node, i) => assert.equal(node, expected[i], `${message}: node ${i}`));
};

test("unchanged nodes are kept; only the text that differs changes", () => {
  const p = h("p", { class: "a" }, "old");
  const ul = h("ul", {}, h("li", {}, "x"));
  const { update, content } = page(p, ul, new Text("tail"));
  const [text] = p.childNodes;
  update(h("p", { class: "a" }, "new"), h("ul", {}, h("li", {}, "x")), new Text("tail"));
  same(content().slice(0, 2), [p, ul]);
  assert.equal(p.childNodes[0], text, "the text node is kept, its data written");
  assert.equal(text.data, "new");
  assert.equal(html(content()), '<p class="a">new</p><ul><li>x</li></ul>tail');
});

test("comments are kept and their data written", () => {
  const marker = comment("ts$ old");
  const { update, content } = page(marker);
  update(comment("ts$ new"));
  assert.equal(content()[0], marker);
  assert.equal(marker.data, "ts$ new");
});

test("a changed tag or input type replaces the element", () => {
  const span = h("span", {}, "a");
  const field = h("input", { type: "text" });
  const { update, content } = page(span, field);
  const strong = h("strong", {}, "a");
  const number = h("input", { type: "number" });
  update(strong, number);
  same(content(), [strong, number]);

  const upper = h("input", { type: "TEXT" });
  const other = page(upper);
  other.update(h("input", {}));
  same(other.content(), [upper], "type is compared without case, none means text");
});

test("an element of another namespace is not kept", () => {
  const old = h("a", { href: "x" });
  const { update, content } = page(old);
  const shape = svg("a", { href: "x" });
  update(shape);
  same(content(), [shape]);
});

test("attributes are set, changed and removed", () => {
  const button = h("button", { class: "old", title: "t", "data-x": "1" });
  const { update, content } = page(button);
  update(h("button", { class: "new", disabled: "", "data-x": "1" }));
  assert.equal(content()[0], button);
  assert.deepEqual(button.attributes, [
    { name: "class", value: "new" },
    { name: "data-x", value: "1" },
    { name: "disabled", value: "" },
  ]);
});

test("namespaced attributes are synced in their namespace", () => {
  const gains = svg("use", {});
  const changes = svg("use", { "xlink:href": "#a" });
  const loses = svg("use", { "xlink:href": "#a", href: "#b" });
  const { update, content } = page(gains, changes, loses);
  update(svg("use", { "xlink:href": "#a" }), svg("use", { "xlink:href": "#c" }), svg("use", { href: "#b" }));
  same(content(), [gains, changes, loses]);
  assert.equal(gains.getAttributeNS(xlinkNamespace, "href"), "#a");
  assert.equal(gains.getAttributeNS(null, "xlink:href"), null, "no attribute outside the namespace");
  assert.equal(changes.getAttributeNS(xlinkNamespace, "href"), "#c");
  assert.equal(changes.attributes.length, 1);
  assert.equal(loses.getAttributeNS(xlinkNamespace, "href"), null);
  assert.equal(loses.getAttribute("href"), "#b");
});

test("a template element is replaced whole", () => {
  const old = h("template", {}, "a");
  const { update, content } = page(old);
  const fresh = h("template", {}, "a");
  update(fresh);
  same(content(), [fresh]);
});

// A script the page's parser left unstarted (another type, empty) would run
// when a kept one gained a type, a src or text; replacement never runs one.
test("a script element is never kept, in HTML and in SVG", () => {
  const plain = h("script", { type: "text/plain" });
  const empty = h("script", {});
  const started = h("script", {}, "x()");
  const drawn = svg("script", {});
  const { update, content } = page(plain, empty, started, drawn);
  const fresh = [h("script", {}, "run()"), h("script", { src: "/a.js" }), h("script", {}, "x()"), svg("script", { href: "/a.js" })];
  update(...fresh);
  same(content(), fresh);
});

// Attributes are written in order and setting srcdoc or src starts the
// navigation: a kept iframe could load the answer's document under the old
// sandbox or policy.
test("an iframe whose sandbox, policy or document changes is replaced; an unchanged one is kept", () => {
  const frames = {
    sandbox: h("iframe", { sandbox: "allow-scripts allow-same-origin", srcdoc: "a" }),
    srcdoc: h("iframe", { sandbox: "", srcdoc: "b" }),
    src: h("iframe", { src: "/c" }),
    allow: h("iframe", { src: "/d", allow: "camera" }),
    referrer: h("iframe", { src: "/e", referrerpolicy: "no-referrer" }),
    credentialless: h("iframe", { src: "/f", credentialless: "" }),
    fullscreen: h("iframe", { src: "/g", allowfullscreen: "" }),
    other: h("iframe", { src: "/h", title: "old" }),
  };
  const { update, content } = page(...Object.values(frames));
  const fresh = [
    h("iframe", { srcdoc: "a2", sandbox: "" }),
    h("iframe", { sandbox: "", srcdoc: "b2" }),
    h("iframe", { src: "/c2" }),
    h("iframe", { src: "/d" }),
    h("iframe", { src: "/e", referrerpolicy: "origin" }),
    h("iframe", { src: "/f" }),
    h("iframe", { src: "/g" }),
    h("iframe", { src: "/h", title: "new" }),
  ];
  update(...fresh);
  same(content(), [...fresh.slice(0, -1), frames.other]);
  assert.equal(frames.other.getAttribute("title"), "new");
});

// The morph does not reach into a shadow root: a kept host would show the
// old render's shadow content.
test("an element hosting a shadow root, or whose answer declares one, is replaced", () => {
  const host = h("section", {}, "light");
  host.attachShadow({ mode: "open" });
  const closed = h("div", {});
  closed.attachShadow({ mode: "closed" }); // declared by the page: the answer declares it too
  const plain = h("p", {});
  const { update, content } = page(host, closed, plain);
  const fresh = [h("section", {}, "light"), h("div", {}, h("template", { shadowrootmode: "closed" }, "x")), h("p", {}, "new")];
  update(...fresh);
  same(content(), [fresh[0], fresh[1], plain]);
});

test("open stays as the visitor left it on details and dialog, nowhere else", () => {
  const details = h("details", { open: "" }, h("summary", {}, "s"));
  const dialog = h("dialog", {});
  const div = h("div", { open: "" });
  const { update } = page(details, dialog, div);
  update(h("details", { class: "c" }, h("summary", {}, "s")), h("dialog", { open: "" }), h("div", {}));
  assert.equal(details.getAttribute("open"), "", "kept open");
  assert.equal(details.getAttribute("class"), "c", "other attributes follow");
  assert.equal(dialog.getAttribute("open"), null, "kept closed");
  assert.equal(div.getAttribute("open"), null);
});

// The runtime's marks (current.js) during a navigation: the pending mark on
// the link being followed stays on a kept link; a replaced link is new, as
// after a replacement.
test("a pending mark the runtime set stays on a kept link; a replaced link has none", () => {
  const kept = h("a", { href: "/next", class: "old" });
  const replaced = h("a", { href: "/other", "data-templstack-key": "1" });
  const { update, content } = page(kept, replaced);
  setMark(kept, "data-templstack-pending", "");
  setMark(replaced, "data-templstack-pending", "");
  update(h("a", { href: "/next", class: "new" }), h("a", { href: "/other", "data-templstack-key": "2" }));
  assert.equal(content()[0], kept);
  assert.equal(kept.getAttribute("data-templstack-pending"), "", "the mark stays during the navigation");
  assert.equal(kept.getAttribute("class"), "new");
  assert.notEqual(content()[1], replaced);
  assert.equal(content()[1].getAttribute("data-templstack-pending"), null);
  clearMark(kept, "data-templstack-pending", ""); // the navigation ends
  assert.equal(kept.getAttribute("data-templstack-pending"), null);
});

test("a mark the answer writes is the application's: the runtime no longer removes it", () => {
  const link = h("a", { href: "/a" });
  const { update } = page(link);
  setMark(link, "aria-current", "page");
  update(h("a", { href: "/a", "aria-current": "page" }));
  clearMark(link, "aria-current", "page"); // the next marking pass
  assert.equal(link.getAttribute("aria-current"), "page");
});

const rows = (...keys) => keys.map((key) => h("li", { "data-templstack-key": key }, h("input", { class: key })));

test("a keyed row added above the focused row moves nothing; focus, caret and typed text stay", (t) => {
  t.after(() => useMoveBefore(true));
  useMoveBefore(false); // nothing is moved, so even without moveBefore focus stays
  const old = rows("a", "b");
  const list = h("ul", {}, old);
  const { doc, update } = page(list);
  const field = old[0].childNodes[0];
  field.focus();
  field.typeInto("milk", 2);
  update(h("ul", {}, rows("new", "a", "b")));
  same(list.childNodes.slice(1), old);
  assert.equal(list.childNodes[0].getAttribute("data-templstack-key"), "new");
  assert.equal(doc.activeElement, field);
  assert.deepEqual([field.value, field.selectionStart], ["milk", 2]);
});

test("reordered keyed rows are the same elements, moved with moveBefore", () => {
  const old = rows("a", "b", "c");
  const list = h("ul", {}, old);
  const { doc, update } = page(list);
  const field = old[0].childNodes[0];
  field.focus();
  const before = moves.count;
  update(h("ul", {}, rows("c", "a", "b")));
  same(list.childNodes, [old[2], old[0], old[1]]);
  assert.equal(moves.count, before + 1, "one move");
  assert.equal(doc.activeElement, field);
});

test("without moveBefore a reorder inserts, and a moved focused row loses focus", (t) => {
  t.after(() => useMoveBefore(true));
  useMoveBefore(false);
  const old = rows("a", "b");
  const list = h("ul", {}, old);
  const { doc, update } = page(list);
  const field = old[1].childNodes[0];
  field.focus();
  const before = moves.count;
  update(h("ul", {}, rows("b", "a")));
  same(list.childNodes, [old[1], old[0]]);
  assert.equal(moves.count, before);
  assert.equal(doc.activeElement, null, "the runtime puts focus back (runtime.morph.test.mjs)");
});

test("the id is a key; data-templstack-key comes first", () => {
  const a = h("p", { id: "a" });
  const b = h("p", { id: "b" });
  const c = h("p", { id: "x", "data-templstack-key": "c" });
  const { update, content } = page(a, b, c);
  update(h("p", { id: "x", "data-templstack-key": "c" }), h("p", { id: "b" }), h("p", { id: "a" }));
  same(content(), [c, b, a]);
});

test("a key of another tag is not kept; old keyed elements are not taken by position", () => {
  const keyed = h("p", { id: "a" });
  const { update, content } = page(keyed);
  const div = h("div", { id: "a" });
  update(div);
  same(content(), [div]);

  const other = page(h("p", { id: "a" }));
  const plain = h("p", {});
  other.update(plain);
  same(other.content(), [plain]);
});

test("keys are compared among siblings: two lists with the same keys keep their own rows", () => {
  const first = rows("a", "b");
  const second = rows("a", "b");
  const one = h("ul", {}, first);
  const two = h("ul", {}, second);
  const { update } = page(one, two);
  update(h("ul", {}, rows("b", "a")), h("ul", {}, rows("b", "a")));
  same(one.childNodes, [first[1], first[0]]);
  same(two.childNodes, [second[1], second[0]]);
});

test("a repeated key makes that parent match by position and is reported", () => {
  const old = rows("a", "b");
  const list = h("ul", {}, old);
  const { update, repeated } = page(list);
  update(h("ul", {}, rows("b", "a", "a")));
  assert.equal(list.childNodes[0], old[0], "by position");
  assert.equal(list.childNodes[1], old[1]);
  assert.deepEqual(
    list.childNodes.map((n) => n.getAttribute("data-templstack-key")),
    ["b", "a", "a"],
  );
  same(repeated, [list]);
});

test("rows without keys match by position: typed text stays in the first row's field", () => {
  const old = [h("li", {}, h("input", {})), h("li", {}, h("input", {}))];
  const list = h("ul", {}, old);
  const { update } = page(list);
  old[0].childNodes[0].typeInto("milk", 4);
  update(h("ul", {}, h("li", {}, h("input", {}), "new"), h("li", {}, h("input", {})), h("li", {}, h("input", {}))));
  same(list.childNodes.slice(0, 2), old);
  assert.equal(old[0].childNodes[0].value, "milk");
  assert.equal(old[0].textContent, "new");
});

test("an element removed above the focused field keeps the field", () => {
  const error = h("p", { class: "error" }, "required");
  const field = h("input", {});
  const results = h("ul", {});
  const { doc, update, content } = page(error, field, results);
  field.focus();
  update(h("input", {}), h("ul", {}));
  assert.deepEqual(content(), [field, results]);
  assert.equal(doc.activeElement, field);
});

test("an element inserted above the field keeps the field", () => {
  const field = h("input", {});
  const { update, content } = page(field);
  const error = h("p", {}, "required");
  update(error, h("input", {}));
  same(content(), [error, field]);
});

// templ writes a " " text node between inline siblings: the look-ahead steps
// over such white space on both sides.
test("an element and its space inserted between spaced inline siblings keep the focused field", () => {
  const label = h("label", {}, "Name");
  const field = h("input", {});
  const { doc, update, content } = page(label, new Text(" "), field);
  field.focus();
  const hint = h("span", {}, "required");
  update(h("label", {}, "Name"), new Text(" "), hint, new Text(" "), h("input", {}));
  assert.equal(html(content()), "<label>Name</label> <span>required</span> <input></input>");
  same([content()[0], content()[2], content()[4]], [label, hint, field]);
  assert.equal(doc.activeElement, field);
});

test("an element and its space removed between spaced inline siblings keep the focused field", () => {
  const label = h("label", {}, "Name");
  const field = h("input", {});
  const { doc, update, content } = page(label, new Text(" "), h("span", {}, "required"), new Text(" "), field);
  field.focus();
  update(h("label", {}, "Name"), new Text(" "), h("input", {}));
  assert.equal(html(content()), "<label>Name</label> <input></input>");
  same([content()[0], content()[2]], [label, field]);
  assert.equal(doc.activeElement, field);
});

test("an empty text node a binding left is dropped without replacing what follows", () => {
  const field = h("input", {});
  const { update, content } = page(comment("ts$ a"), new Text(""), comment("/ts$"), field);
  update(comment("ts$ a"), comment("/ts$"), h("input", {}));
  assert.equal(content().length, 3);
  assert.equal(content()[2], field);
});

test("value and checked attributes change defaults: a changed control keeps its state, an untouched one follows", () => {
  const typed = h("input", { value: "" });
  const untouched = h("input", { value: "" });
  const box = h("input", { type: "checkbox" });
  const area = h("textarea", {}, "old");
  const { update } = page(typed, untouched, box, area);
  typed.typeInto("milk", 4);
  box.checked = true;
  const writes = typed.valueWrites;
  update(h("input", { value: "x" }), h("input", { value: "7" }), h("input", { type: "checkbox" }), h("textarea", {}, "new"));
  assert.equal(typed.getAttribute("value"), "x");
  assert.equal(typed.value, "milk");
  assert.equal(typed.valueWrites, writes, "the value property is never written");
  assert.equal(untouched.value, "7");
  assert.equal(box.checked, true);
  assert.equal(area.value, "new", "the text, the default value, is synced");
});

// Which option a changed select then shows is the browser's rule, which the
// fake DOM lacks: Chrome shows the one the answer marks anew
// (browser/e2e/optionMorph_e2e_test.go, movedSelected).
test("selected attributes are defaults: written on kept options, an untouched select follows", () => {
  const options = (chosen) => ["a", "b", "c"].map((v) => h("option", v === chosen ? { value: v, selected: "" } : { value: v }, v));
  const changed = h("select", {}, options("a"));
  const untouched = h("select", {}, options("a"));
  const { update } = page(changed, untouched);
  changed.value = "b"; // the visitor's choice
  const kept = [...changed.childNodes, ...untouched.childNodes];
  update(h("select", {}, options("c")), h("select", {}, options("c")));
  same([...changed.childNodes, ...untouched.childNodes], kept);
  assert.equal(changed.childNodes[2].getAttribute("selected"), "", "the default moved");
  assert.equal(changed.childNodes[1].selected, true, "the visitor's choice is not written");
  assert.equal(untouched.value, "c");
});

// The answer's select is parsed on its own: the parser selects its first
// option when none carries selected. What Chrome then shows is in
// browser/e2e/optionMorph_e2e_test.go.
test("an option added to a select does not arrive selected by the parser, unless it carries selected", () => {
  const keyed = (name, props = {}) => h("option", { value: name, "data-templstack-key": name, ...props }, name);
  const select = h("select", {}, h("optgroup", { id: "g" }, keyed("dory")));
  const { update } = page(select);
  const [dory] = select.options;
  dory.selected = true; // the visitor's choice
  const [added, grouped, marked] = [keyed("added"), keyed("grouped"), keyed("marked", { selected: "" })];
  for (const option of [added, grouped]) option.parserSelects();
  update(h("select", {}, h("optgroup", { id: "new" }, grouped), h("optgroup", { id: "g" }, added, keyed("dory"), marked)));
  same(select.options, [grouped, added, dory, marked]);
  assert.deepEqual(select.options.map((o) => o.selected), [false, false, true, true]);
  for (const option of [added, grouped]) {
    assert.equal(option.getAttribute("selected"), null);
    option.setAttribute("selected", "");
    assert.equal(option.selected, true, "a later answer's selected still counts: the option is not dirty");
  }
});

// The marks of a render inside the select do not know the signal.
test("a select a signal writes keeps the option it showed when the answer's marks take it, while it is there", () => {
  const option = (v, props = {}) => h("option", { value: v, "data-templstack-key": v, ...props }, v);
  // Once the option left: a select whose two-way binding could not be made
  // is left to the browser (the fake shows none); one a signal writes one way
  // shows what the server's page does for a value no option holds.
  for (const [attributes, first] of [
    [{ "data-ts-model": "" }, false],
    [{ value: "b", "data-ts-a.0": `T b value [[1,"t","b"]]` }, true],
  ]) {
    const [start, end] = [comment("start"), comment("end")];
    const [a, b] = [option("a"), option("b", { selected: "" })];
    const select = h("select", attributes, start, a, b, end);
    makeDocument(select);
    morph(select, start, end, [option("a"), option("b")]);
    assert.deepEqual([a.selected, b.selected, b.getAttribute("selected")], [false, true, null]);
    morph(select, start, end, [option("a")]);
    assert.deepEqual([select.options.length, a.selected], [1, first]);
  }
});

test("a value attribute without its binding leaves the select unbound: it follows the answer's marks", () => {
  const option = (v, props = {}) => h("option", { value: v, "data-templstack-key": v, ...props }, v);
  const [start, end] = [comment("start"), comment("end")];
  const b = option("b", { selected: "" });
  const select = h("select", { value: "b", "data-ts-a.0": `T b title [[1,"t","b"]]` }, start, option("a"), b, end);
  makeDocument(select);
  morph(select, start, end, [option("a"), option("b")]);
  assert.equal(b.selected, false);
});

// The browser then shows the first enabled option; the fake shows none.
test("the unmarked option a select shows is deselected unless it was chosen, and carries no mark after", () => {
  const options = () => ["a", "b"].map((v) => h("option", { value: v }, v));
  const [untouched, chosen] = [h("select", {}, options()), h("select", {}, options())];
  const { update } = page(untouched, chosen);
  untouched.options[1].parserSelects();
  chosen.options[1].selected = true;
  update(h("select", {}, options()), h("select", {}, options()));
  assert.deepEqual([untouched, chosen].map((s) => s.options.map((o) => o.selected)), [[false, false], [false, true]]);
  assert.deepEqual([...untouched.options, ...chosen.options].map((o) => o.getAttribute("selected")), [null, null, null, null]);
});

test("the chosen option removed: the marked one is selected, also when it was chosen before", () => {
  const option = (v, props = {}) => h("option", { value: v, "data-templstack-key": v, ...props }, v);
  const select = h("select", {}, option("a"), option("b", { selected: "" }), option("dory"));
  const { update } = page(select);
  const [, marked, dory] = select.options;
  marked.selected = false; // chosen before: dirty
  dory.selected = true;
  update(h("select", {}, option("a"), option("b", { selected: "" })));
  assert.deepEqual(select.options.map((o) => o.selected), [false, true]);
  assert.equal(marked.getAttribute("selected"), "");
});

test("a select the answer adds keeps what the parser selected", () => {
  const first = h("option", { value: "a" }, "a");
  first.parserSelects();
  const { update } = page();
  update(h("select", {}, first, h("option", { value: "b" }, "b")));
  assert.equal(first.selected, true);
});

test("a radio group keeps the visitor's choice when the answer keeps its defaults", () => {
  const radios = () => [h("input", { type: "radio", name: "size", value: "s", checked: "" }), h("input", { type: "radio", name: "size", value: "m" })];
  const old = radios();
  const { update, content } = page(...old);
  old[1].checked = true; // the visitor picks m; the browser unchecks s
  old[0].checked = false;
  update(...radios());
  same(content(), old);
  assert.deepEqual(old.map((r) => r.checked), [false, true]);
  assert.equal(old[0].getAttribute("checked"), "");
});

test("a textarea the visitor edited keeps the text; its new default is written", () => {
  const area = h("textarea", {}, "old");
  const { update } = page(area);
  area.typeInto("mine", 4);
  const writes = area.valueWrites;
  update(h("textarea", {}, "new"));
  assert.equal(area.value, "mine");
  assert.equal(area.textContent, "new");
  assert.equal(area.valueWrites, writes);
});

test("text and comments between the markers of nested shards are kept and their data written", () => {
  const old = [comment("ts# inner 1.1 []"), new Text(" before "), comment(" note "), h("i", {}, "x"), new Text(" "), comment("/ts#")];
  const { update, content } = page(...old);
  update(comment("ts# inner 1.1 [1]"), new Text(" after "), comment(" note 2 "), h("i", {}, "y"), new Text(" "), comment("/ts#"));
  same(content(), old);
  assert.deepEqual(
    content().map((n) => n.data ?? n.textContent),
    ["ts# inner 1.1 [1]", " after ", " note 2 ", "y", " ", "/ts#"],
  );
});

test("nodes after the end and before the start stay", () => {
  const { root, update } = page(h("p", {}));
  root.appendChild(h("footer", {}));
  update(h("p", {}), h("b", {}));
  assert.deepEqual(
    root.childNodes.map((n) => n.localName ?? n.data),
    ["start", "p", "b", "end", "footer"],
  );
});
