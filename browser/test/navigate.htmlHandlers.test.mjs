// The html element's attributes across a navigation in place. Writing an
// inline event handler (onkeydown="...") is a Trusted Types sink
// (TrustedScript), so the swap writes only what differs and never a
// handler: a destination whose html element has other handlers loads as a
// document, decided before anything of the shown page changes.
import { test } from "node:test";
import assert from "node:assert/strict";
import { copiesAttribute, swapPage } from "../navigateSwap.js";
import { Element, h, makeDocument } from "./fakeDom.mjs";
import { link, origin, setup } from "./navigateApiFake.mjs";

// written collects the attributes written on elements, as [element, name];
// writtenOn(el) the names written on el. dom.js looks a method up once per
// prototype, so it is wrapped once, before any test.
const written = [];
const { setAttribute } = Element.prototype;
Element.prototype.setAttribute = function (name, value) {
  written.push([this, name]);
  return setAttribute.call(this, name, value);
};
const writtenOn = (el) => written.filter(([target]) => target === el).map(([, name]) => name);

const quiet = (t) => {
  const { warn, error } = console;
  console.warn = () => {};
  console.error = () => {};
  t.after(() => Object.assign(console, { warn, error }));
};

test("a handler attribute of the html element is not copied", () => {
  for (const name of ["onkeydown", "onclick", "onload"]) assert.equal(copiesAttribute(name), false, name);
});

test("the swap writes only the html element's attributes that differ, and no handler", () => {
  const doc = makeDocument(h("html", { lang: "en", class: "dark", onkeydown: "k()" }, h("head", {}), h("body", {})));
  const next = makeDocument(h("html", { lang: "de", class: "dark", onkeydown: "k()" }, h("head", {}), h("body", {})));
  written.length = 0;
  swapPage(doc, next);
  assert.deepEqual(writtenOn(doc.documentElement), ["lang"]);
  assert.equal(doc.documentElement.getAttribute("onkeydown"), "k()");
});

// withHtml makes the fake parser give the destination /b the html
// attributes of attributes, and records whether the page was parsed.
const withHtml = (t, attributes) => {
  const Parser = globalThis.DOMParser; // setup's, restored after the test
  globalThis.DOMParser = class extends Parser {
    parseFromString(text, type) {
      const next = super.parseFromString(text, type);
      if (text === "/b") for (const [name, value] of Object.entries(attributes)) next.documentElement.setAttribute(name, value);
      return next;
    }
  };
  t.after(() => {
    globalThis.DOMParser = Parser;
  });
};

for (const [what, shown, destination] of [
  ["another value", { onkeydown: "k(1)" }, { onkeydown: "k(2)" }],
  ["a new handler", {}, { onkeydown: "k()" }],
  ["a handler less", { onkeydown: "k()" }, {}],
]) {
  test(`a destination whose html element has ${what} loads as a document, the shown page untouched`, async (t) => {
    quiet(t);
    const { window, doc } = await setup(t);
    for (const [name, value] of Object.entries(shown)) doc.documentElement.setAttribute(name, value);
    withHtml(t, destination);
    const html = doc.documentElement.attributes.map((a) => `${a.name}=${a.value}`);
    written.length = 0;
    await window.go({ url: "/b", sourceElement: link(doc, "toB") });
    assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
    assert.equal(doc.body.getAttribute("class"), "/a");
    assert.deepEqual(
      doc.documentElement.attributes.map((a) => `${a.name}=${a.value}`),
      html,
    );
    assert.deepEqual(writtenOn(doc.documentElement), []);
  });
}

test("a destination whose html element has the same handler is shown in place", async (t) => {
  quiet(t);
  const { window, doc, path } = await setup(t);
  doc.documentElement.setAttribute("onkeydown", "k()");
  withHtml(t, { onkeydown: "k()" });
  written.length = 0;
  await window.go({ url: "/b", sourceElement: link(doc, "toB") });
  assert.deepEqual(window.loads, []);
  assert.equal(path(), "/b");
  assert.equal(doc.body.getAttribute("class"), "/b");
  assert.deepEqual(writtenOn(doc.documentElement), ["data-templstack-navigation", "lang"]); // the navigation's mark, then what differs
  assert.equal(doc.documentElement.getAttribute("onkeydown"), "k()");
});
