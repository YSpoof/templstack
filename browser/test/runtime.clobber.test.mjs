// Markup that shadows DOM members: a form's controls named like them, and
// named elements of the document. The runtime reaches the DOM through the
// prototypes (dom.js), so none of this changes what it binds.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { boot } from "../runtime.js";
import { start } from "./testStart.mjs";
import { runtimeUrl } from "../bind.js";
import { Document, testToken, withToken, clobber, comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";

// Each counter button raises its own signal once per click; its title
// shows the signal. Bound twice, a click would raise it twice.
const table = { a: [[(n) => () => n.set(n.get() + 1n), "s"], [(n) => n.get(), "s"]] };
const counter = (id) =>
  h("button", {
    "data-ts-a.0": `e click ${JSON.stringify([[id, "i", "0"]])}`,
    "data-ts-a.1": `b title ${JSON.stringify([[id, "i", "0"]])}`,
  });
const clickAll = async (buttons) => {
  for (const button of buttons) button.dispatch("click");
  await settle();
  return buttons.map((b) => b.getAttribute("title"));
};

// form builds a form whose controls are named after DOM members; each
// control is a counter too.
const form = (startId, names) => {
  const controls = names.map((name, i) => {
    const control = counter(startId + i);
    control.setAttribute("name", name);
    return control;
  });
  // The form has markers of its own: a title showing the first control's
  // signal.
  const el = h("form", { id: "f", "data-ts-a.1": `b title ${JSON.stringify([[startId, "i", "0"]])}` }, ...controls);
  names.forEach((name, i) => clobber(el, name, controls[i]));
  return { el, controls };
};

test("a form's controls named like DOM members derail nothing", async () => {
  const { el, controls } = form(1, ["nextSibling", "nodeType", "firstChild", "attributes", "parentNode"]);
  const before = counter(10);
  const after = counter(11);
  const doc = makeDocument(before, el, after);
  start(doc, table);
  assert.deepEqual(await clickAll([before, ...controls, after]), ["1", "1", "1", "1", "1", "1", "1"], "each marker bound exactly once");
  assert.equal(el.getAttribute("title"), "1", "the form's own marker is bound");
});

test("a control elsewhere that belongs to the form by form= derails nothing", async () => {
  const remote = counter(2);
  remote.setAttribute("form", "f");
  remote.setAttribute("name", "nextSibling");
  const f = h("form", { id: "f" }, counter(1));
  clobber(f, "nextSibling", remote); // the browser makes the remote control a property of the form
  const after = counter(3);
  const doc = makeDocument(f, after, h("div", {}, remote));
  start(doc, table);
  assert.deepEqual(await clickAll([f.childNodes[0], after, remote]), ["1", "1", "1"]);
});

test("the document's named elements do not stop the start", async (t) => {
  const errors = [];
  const original = console.error;
  console.error = (...args) => errors.push(args);
  t.after(() => (console.error = original));
  const button = counter(1);
  const head = h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": testToken, "data-templstack-build": "b" }));
  const doc = withToken(makeDocument(h("html", {}, head, h("body", {}, h("img", { name: "querySelector" }), h("img", { name: "addEventListener" }), button))));
  doc.defaultView = {
    location: { href: "https://site.test/", origin: "https://site.test" },
    history: { state: null, replaceState() {}, scrollRestoration: "auto" },
    addEventListener() {},
    scrollTo() {},
    navigator: {},
  };
  for (const name of ["querySelector", "querySelectorAll", "addEventListener", "documentElement", "defaultView", "baseURI"]) {
    clobber(doc, name, h("img", { name }));
  }
  // The real navigation module installs too: it listens on the document.
  const generated = { "exprs.js": { default: table }, "pages.js": { default: null } };
  const page = await boot(doc, (name) => generated[name] ?? import(`../${name}`));
  await settle();
  assert.notEqual(page, null);
  const root = Object.getOwnPropertyDescriptor(Document.prototype, "documentElement").get.call(doc);
  assert.equal(root.getAttribute("data-templstack"), "ready");
  assert.deepEqual(await clickAll([button]), ["1"]);
  assert.deepEqual(errors, [], "navigation installed too");
});

test("inside a shard the end is found and a replace works", async () => {
  const { fetch, requests } = fakeFetch(() => [200, "text/html", "again"]);
  const outside = counter(20);
  const { el, controls } = form(1, ["nextSibling", "nodeType"]);
  clobber(el, "nextSibling", outside); // as a remote control after the shard would
  const doc = makeDocument(comment('ts# part 1 [[5,"t","a"]]'), el, comment("/ts#"), outside);
  let fresh;
  doc.fragments.set("again", () => [(fresh = counter(30))]);
  const { signals } = start(doc, table, { fetch });
  assert.deepEqual(await clickAll([...controls, outside]), ["1", "1", "1"]);
  signals.get("5").set("b");
  await settle();
  assert.equal(requests.length, 1);
  assert.deepEqual(await clickAll([fresh, outside]), ["1", "2"], "the new content is bound, the sibling after the shard kept");
  assert.equal(doc.childNodes.at(-1), outside);
});
