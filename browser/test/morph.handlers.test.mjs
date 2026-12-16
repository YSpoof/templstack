// Inline event handler attributes (onclick="...") in morph.js. Writing one
// is a Trusted Types sink (TrustedScript), so a kept element never gets a
// handler written: one whose handler the answer adds or changes is replaced
// by the answer's element; one that loses its handler is kept and the
// attribute removed, which is no sink. The same everywhere, with or without
// Trusted Types.
import { test } from "node:test";
import assert from "node:assert/strict";
import { morph } from "../morph.js";
import { Element, comment, h, makeDocument, svg } from "./fakeDom.mjs";

// written collects the handler attributes (no namespace, on...) written on
// any element. dom.js looks a method up once per prototype, so the methods
// are wrapped once, before any test.
const written = [];
const { setAttribute, setAttributeNS } = Element.prototype;
Element.prototype.setAttribute = function (name, value) {
  if (name.startsWith("on")) written.push(name);
  return setAttribute.call(this, name, value);
};
Element.prototype.setAttributeNS = function (namespaceURI, name, value) {
  if (namespaceURI === null && name.startsWith("on")) written.push(name);
  return setAttributeNS.call(this, namespaceURI, name, value);
};

// page puts old children between two comments and returns update(nodes)
// and content().
const page = (...old) => {
  const start = comment("start");
  const end = comment("end");
  const root = h("main", {}, start, ...old, end);
  makeDocument(root);
  const update = (...nodes) => {
    written.length = 0; // h() wrote the answer's own
    morph(root, start, end, nodes);
  };
  return { update, content: () => root.childNodes.slice(1, -1), written };
};

test("an element whose handler changes is replaced, and no handler is written", () => {
  const button = h("button", { onclick: "del(1)" }, "delete");
  const { update, content, written } = page(button);
  const next = h("button", { onclick: "del(2)" }, "delete");
  update(next);
  assert.equal(content()[0], next);
  assert.equal(button.getAttribute("onclick"), "del(1)", "the old element was not written");
  assert.deepEqual(written, []);
});

test("an element that gains a handler is replaced, in HTML and in SVG", () => {
  const button = h("button", {}, "go");
  const circle = svg("circle", { r: "1" });
  const { update, content, written } = page(button, circle);
  const nextButton = h("button", { onfocus: "x()" }, "go");
  const nextCircle = svg("circle", { r: "1", onclick: "y()" });
  update(nextButton, nextCircle);
  assert.equal(content()[0], nextButton);
  assert.equal(content()[1], nextCircle);
  assert.deepEqual(written, []);
});

test("an element that loses its handler, or keeps it unchanged, is kept", () => {
  const loses = h("button", { onclick: "del(1)", class: "a" });
  const same = h("button", { onclick: "del(2)", class: "a" });
  const { update, content, written } = page(loses, same);
  update(h("button", { class: "b" }), h("button", { onclick: "del(2)", class: "b" }));
  assert.equal(content()[0], loses);
  assert.equal(content()[1], same);
  assert.equal(loses.getAttribute("onclick"), null);
  assert.equal(loses.getAttribute("class"), "b");
  assert.equal(same.getAttribute("onclick"), "del(2)");
  assert.deepEqual(written, []);
});

test("rows whose handlers shift after a delete keep the rows and a typed field", () => {
  const field = h("input", {});
  const rows = [1, 2, 3].map((i) => h("li", {}, h("button", { onclick: `del(${i})` }, "x")));
  const list = h("ul", {}, rows);
  const { update, content, written } = page(field, list);
  field.typeInto("milk", 4);
  update(h("input", {}), h("ul", {}, [2, 3].map((i) => h("li", {}, h("button", { onclick: `del(${i})` }, "x")))));
  assert.equal(content()[0], field);
  assert.equal(field.value, "milk");
  assert.equal(content()[1], list);
  assert.deepEqual(list.childNodes, rows.slice(0, 2), "the first two rows are kept");
  assert.deepEqual(
    list.childNodes.map((li) => li.childNodes[0].getAttribute("onclick")),
    ["del(2)", "del(3)"],
  );
  assert.deepEqual(written, []);
});

test("an attribute that only starts like a handler in another namespace is synced", () => {
  const use = svg("use", {});
  const { update, content } = page(use);
  const next = svg("use", {});
  next.setAttributeNS("urn:x", "x:onx", "1");
  update(next);
  assert.equal(content()[0], use);
  assert.equal(use.getAttributeNS("urn:x", "onx"), "1");
});
